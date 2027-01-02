package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/apps"
	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

var supportedSetupConnectors = []string{"analytics", "bigquery", "blender", "browser", "docs", "email", "gcs", "github", "sentry"}

const connectorHelp = `usage: ailang-worldd connector <setup|status|verify> [name] [flags]

Manage host-side MCP connector apps (analytics, bigquery, blender, sentry, browser, email, gcs, docs, github).

  setup <name>   Interactively configure one connector in ~/.ailang-world/connectors:
                 - Offers matching 1Password items (op://) first when op CLI is installed
                   (lists item titles only; never reads or writes secret values to disk)
                 - Falls back to a mode-0600 file read via hidden prompt (never in shell history)
                 - Detects gcloud default project for BigQuery and warns about billing
                 - Refuses to leave placeholders behind or overwrite working configs unasked
  status         Show readiness, exact fields to fix, secret source, and live verification
                 status for all connectors (read-only; never invokes 1Password)
  verify <name>  Run a read-only live tools/list contract check on one ready connector and
                 record its live verification timestamp

Flags:
  --connectors-dir <dir>   connector configs directory (default ~/.ailang-world/connectors)
  --secrets-dir <dir>      fallback mode-0600 secrets directory (default ~/.ailang-world/secrets)
  --account <account>      optional 1Password account shorthand/URL (setup only)
  --force                  overwrite an existing connector/secret without prompting (setup only)
  --json                   JSON output (status / verify)
`

// Test seams for deterministic offline unit tests (production never assigns them).
var (
	connectorSetupIn             io.Reader
	connectorReadSecretFn        func(prompt string, out io.Writer) (string, error)
	connectorDetectGCloudProjFn  = detectGCloudDefaultProject
	connectorLookPathFn          = lookupConnectorBinary
	connectorHomeDirFn           = os.UserHomeDir
	connectorVerifyHTTPTransport http.RoundTripper
	connectorNowFn               = func() time.Time { return time.Now().UTC() }
)

func runConnector(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		fmt.Fprint(stdout, connectorHelp)
		return exitOK
	}
	verb := strings.ToLower(strings.TrimSpace(args[0]))
	fs := flag.NewFlagSet("connector "+verb, flag.ContinueOnError)
	fs.SetOutput(stderr)
	connectorsDir := fs.String("connectors-dir", defaultConnectorsDir(), "connector configs directory")
	secretsDir := fs.String("secrets-dir", defaultSecretsDir(), "fallback mode-0600 secrets directory")
	account := fs.String("account", "", "optional 1Password account shorthand/URL")
	force := fs.Bool("force", false, "overwrite existing connector/secret without prompting")
	asJSON := fs.Bool("json", false, "JSON output")
	pos, err := verbs.ParseInterleaved(fs, args[1:])
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, connectorHelp)
		return exitOK
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}

	switch verb {
	case "status":
		if len(pos) > 1 {
			fmt.Fprintln(stderr, "ailang-worldd connector status: expected at most one connector name")
			return exitUsage
		}
		filter := ""
		if len(pos) == 1 {
			filter = strings.ToLower(strings.TrimSpace(pos[0]))
		}
		return runConnectorStatus(*connectorsDir, filter, *asJSON, stdout, stderr)
	case "setup":
		if len(pos) != 1 {
			fmt.Fprintf(stderr, "ailang-worldd connector setup: name required (one of: %s)\n", strings.Join(supportedSetupConnectors, ", "))
			return exitUsage
		}
		name := strings.ToLower(strings.TrimSpace(pos[0]))
		return runConnectorSetup(name, *connectorsDir, *secretsDir, strings.TrimSpace(*account), *force, stdout, stderr)
	case "verify":
		if len(pos) != 1 {
			fmt.Fprintln(stderr, "ailang-worldd connector verify: connector name required")
			return exitUsage
		}
		name := strings.ToLower(strings.TrimSpace(pos[0]))
		return runConnectorVerify(name, *connectorsDir, *asJSON, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown connector verb %q (want setup, status, or verify)\n", verb)
		return exitUsage
	}
}

func defaultSecretsDir() string {
	home, err := connectorHomeDirFn()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".ailang-world", "secrets")
}

func isSupportedSetupConnector(name string) bool {
	for _, s := range supportedSetupConnectors {
		if s == name {
			return true
		}
	}
	return false
}

func findInstalledConnectorPath(dir, name string) (string, bool) {
	for _, cand := range []string{name + ".connector.json", name + ".json"} {
		full := filepath.Join(dir, cand)
		if info, err := os.Lstat(full); err == nil && info.Mode().IsRegular() {
			return full, true
		}
	}
	return filepath.Join(dir, name+".connector.json"), false
}

func runConnectorStatus(connectorsDir, filter string, asJSON bool, stdout, stderr io.Writer) int {
	names := append([]string(nil), supportedSetupConnectors...)
	if filter != "" {
		names = []string{filter}
	} else if ents, err := os.ReadDir(connectorsDir); err == nil {
		seen := map[string]bool{}
		for _, n := range names {
			seen[n] = true
		}
		for _, e := range ents {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") || !strings.HasSuffix(e.Name(), ".json") || strings.HasSuffix(e.Name(), ".proposed.json") {
				continue
			}
			stem := strings.TrimSuffix(strings.TrimSuffix(e.Name(), ".json"), ".connector")
			if stem != "" && !seen[stem] {
				seen[stem] = true
				names = append(names, stem)
			}
		}
		sort.Strings(names)
	}

	var reports []connector.ReadinessReport
	anyNotReady := false
	for _, name := range names {
		path, exists := findInstalledConnectorPath(connectorsDir, name)
		if !exists {
			rep := connector.ReadinessReport{
				Connector:    name,
				Installed:    false,
				Ready:        false,
				Status:       connector.ReadinessNotInstalled,
				SecretStatus: "not_installed",
				SecretSource: "none",
				Issues:       []connector.ReadinessIssue{},
			}
			reports = append(reports, rep)
			continue
		}
		cfg, err := connector.LoadConfig(path, "")
		if err != nil {
			anyNotReady = true
			reports = append(reports, connector.ReadinessReport{
				Connector:   name,
				Installed:   true,
				Ready:       false,
				Status:      connector.ReadinessConfigError,
				ConfigError: err.Error(),
				Issues:      []connector.ReadinessIssue{},
			})
			continue
		}
		rep, err := connector.EvaluateReadiness(cfg, connector.ReadinessOptions{ConnectorsDir: connectorsDir})
		if err != nil {
			anyNotReady = true
			reports = append(reports, connector.ReadinessReport{
				Connector:   name,
				Installed:   true,
				Ready:       false,
				Status:      connector.ReadinessConfigError,
				ConfigError: err.Error(),
				Issues:      []connector.ReadinessIssue{},
			})
			continue
		}
		if !rep.Ready {
			anyNotReady = true
		}
		reports = append(reports, rep)
	}

	if asJSON {
		_ = json.NewEncoder(stdout).Encode(map[string]any{
			"connectors_dir": connectorsDir,
			"connectors":     reports,
		})
	} else {
		for _, rep := range reports {
			switch {
			case !rep.Installed:
				fmt.Fprintf(stdout, "- %-10s not installed  (run: ailang-worldd connector setup %s)\n", rep.Connector, rep.Connector)
			case rep.Ready:
				ver := "not yet verified live"
				if rep.VerifiedLive {
					ver = "verified live " + rep.VerifiedAt
				}
				fmt.Fprintf(stdout, "✓ %-10s ready          source=%s  (%s)\n", rep.Connector, rep.SecretSource, ver)
			default:
				fmt.Fprintf(stdout, "✗ %-10s %-14s source=%s  %v\n", rep.Connector, rep.Status, rep.SecretSource, rep.NotReadyError())
				fmt.Fprintf(stdout, "             fix: ailang-worldd connector setup %s\n", rep.Connector)
			}
		}
	}
	if anyNotReady {
		return exitUsage
	}
	return exitOK
}

func runConnectorVerify(name, connectorsDir string, asJSON bool, stdout, stderr io.Writer) int {
	path, exists := findInstalledConnectorPath(connectorsDir, name)
	if !exists {
		fmt.Fprintf(stderr, "connector %q is not installed in %s (run: ailang-worldd connector setup %s)\n", name, connectorsDir, name)
		return exitUsage
	}
	cfg, err := connector.LoadConfig(path, "")
	if err != nil {
		fmt.Fprintf(stderr, "connector %q config invalid: %v\n", name, err)
		return exitUsage
	}
	readiness, err := connector.EvaluateReadiness(cfg, connector.ReadinessOptions{ConnectorsDir: connectorsDir})
	if err != nil {
		fmt.Fprintf(stderr, "connector %q readiness check failed: %v\n", name, err)
		return exitFatal
	}
	if !readiness.Ready {
		fmt.Fprintf(stderr, "%v\n  fix: ailang-worldd connector setup %s\n", readiness.NotReadyError(), name)
		return exitUsage
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	rep, err := connector.CheckLiveToolContract(ctx, cfg, connector.ReadinessOptions{ConnectorsDir: connectorsDir}, connectorVerifyHTTPTransport)
	if err != nil {
		fmt.Fprintf(stderr, "connector %q live verification error: %v\n", name, err)
		return exitFatal
	}
	_ = connector.RecordLiveVerification(
		connectorsDir,
		cfg.Name,
		cfg.Digest,
		rep.OK,
		rep.Status,
		rep.Summary(),
		"connector-verify",
		connectorNowFn(),
	)

	if asJSON {
		_ = json.NewEncoder(stdout).Encode(rep)
	} else if rep.OK {
		fmt.Fprintf(stdout, "✓ %s: verified live (%s)\n", cfg.Name, rep.Summary())
	} else {
		fmt.Fprintf(stdout, "✗ %s: %s (%s)\n", cfg.Name, rep.Status, rep.Summary())
	}
	if !rep.OK {
		return exitUsage
	}
	return exitOK
}

func runConnectorSetup(name, connectorsDir, secretsDir, account string, force bool, stdout, stderr io.Writer) int {
	if !isSupportedSetupConnector(name) {
		fmt.Fprintf(stderr, "unknown connector %q (supported: %s)\n", name, strings.Join(supportedSetupConnectors, ", "))
		return exitUsage
	}
	rawTpl, ok := apps.BuiltinConnectorManifest(name)
	if !ok {
		fmt.Fprintf(stderr, "connector template for %q not embedded\n", name)
		return exitFatal
	}
	var cfg connector.Config
	if err := json.Unmarshal(rawTpl, &cfg); err != nil {
		fmt.Fprintf(stderr, "parse embedded template %q: %v\n", name, err)
		return exitFatal
	}

	inReader := connectorSetupIn
	if inReader == nil {
		inReader = os.Stdin
	}
	reader := bufio.NewReader(inReader)

	home, err := connectorHomeDirFn()
	if err != nil || strings.TrimSpace(home) == "" {
		fmt.Fprintf(stderr, "resolve home directory: %v\n", err)
		return exitFatal
	}

	// Never overwrite an existing connector config without asking (unless --force).
	destPath, alreadyExists := findInstalledConnectorPath(connectorsDir, name)
	if alreadyExists && !force {
		statusNote := "exists"
		if existingCfg, lerr := connector.LoadConfig(destPath, ""); lerr == nil {
			if rep, rerr := connector.EvaluateReadiness(existingCfg, connector.ReadinessOptions{ConnectorsDir: connectorsDir}); rerr == nil && rep.Ready {
				statusNote = fmt.Sprintf("is already configured and ready (source=%s)", rep.SecretSource)
			}
		}
		fmt.Fprintf(stdout, "Connector %q at %s %s.\n", name, destPath, statusNote)
		if !promptConfirm(reader, stdout, fmt.Sprintf("Overwrite %s? [y/N]: ", destPath)) {
			fmt.Fprintln(stdout, "Kept existing connector unchanged.")
			return exitOK
		}
	}

	// Expand template /Users/operator paths to the operator's real HOME.
	for i := range cfg.Command {
		cfg.Command[i] = strings.ReplaceAll(cfg.Command[i], "/Users/operator", home)
	}
	for k, spec := range cfg.Secrets {
		if spec.Path != "" {
			spec.Path = strings.ReplaceAll(spec.Path, "/Users/operator", home)
			cfg.Secrets[k] = spec
		}
	}

	// Per-connector interactive detection & configuration.
	switch name {
	case "analytics":
		if err := setupAnalyticsConnector(&cfg, reader, home, stdout); err != nil {
			fmt.Fprintf(stderr, "analytics setup failed: %v\n", err)
			return exitUsage
		}
	case "bigquery":
		if err := setupBigQueryConnector(&cfg, reader, home, stdout); err != nil {
			fmt.Fprintf(stderr, "bigquery setup failed: %v\n", err)
			return exitUsage
		}
	case "blender":
		if err := setupBlenderConnector(&cfg, reader, stdout); err != nil {
			fmt.Fprintf(stderr, "blender setup failed: %v\n", err)
			return exitUsage
		}
	case "sentry":
		if err := setupSecretBearingConnector(&cfg, "sentry", "SENTRY_AUTH_TOKEN", "sentry.token", secretsDir, account, force, reader, stdout); err != nil {
			fmt.Fprintf(stderr, "sentry setup failed: %v\n", err)
			return exitUsage
		}
	case "github":
		if err := setupSecretBearingConnector(&cfg, "github", "GITHUB_TOKEN", "github.token", secretsDir, account, force, reader, stdout); err != nil {
			fmt.Fprintf(stderr, "github setup failed: %v\n", err)
			return exitUsage
		}
	case "browser":
		if err := setupBrowserConnector(&cfg, reader, stdout); err != nil {
			fmt.Fprintf(stderr, "browser setup failed: %v\n", err)
			return exitUsage
		}
	case "gcs":
		if err := setupGCSConnector(&cfg, reader, home, stdout); err != nil {
			fmt.Fprintf(stderr, "gcs setup failed: %v\n", err)
			return exitUsage
		}
	case "email":
		if err := setupEmailConnector(&cfg, reader, stdout); err != nil {
			fmt.Fprintf(stderr, "email setup failed: %v\n", err)
			return exitUsage
		}
	case "docs":
		// Hosted docs MCP requires no credentials or local paths.
	}

	// Validate config JSON & run shared readiness check BEFORE writing/finishing
	// so setup can NEVER leave a placeholder behind.
	outBytes, err := json.MarshalIndent(&cfg, "", "  ")
	if err != nil {
		fmt.Fprintf(stderr, "marshal connector config: %v\n", err)
		return exitFatal
	}
	outBytes = append(outBytes, '\n')

	parsedCfg, err := connector.ParseConfig(outBytes)
	if err != nil {
		fmt.Fprintf(stderr, "generated connector config is invalid: %v\n", err)
		return exitUsage
	}
	rep, err := connector.EvaluateReadiness(parsedCfg, connector.ReadinessOptions{ConnectorsDir: connectorsDir})
	if err != nil {
		fmt.Fprintf(stderr, "readiness check failed: %v\n", err)
		return exitFatal
	}
	if !rep.Ready {
		fmt.Fprintf(stderr, "refusing to finish setup because configuration is incomplete: %v\n", rep.NotReadyError())
		return exitUsage
	}

	if err := os.MkdirAll(connectorsDir, 0o700); err != nil {
		fmt.Fprintf(stderr, "create connectors dir %s: %v\n", connectorsDir, err)
		return exitFatal
	}
	tmpPath := destPath + ".tmp"
	if err := os.WriteFile(tmpPath, outBytes, 0o600); err != nil {
		fmt.Fprintf(stderr, "write %s: %v\n", destPath, err)
		return exitFatal
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		_ = os.Remove(tmpPath)
		fmt.Fprintf(stderr, "chmod 0600 %s: %v\n", destPath, err)
		return exitFatal
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		fmt.Fprintf(stderr, "install %s: %v\n", destPath, err)
		return exitFatal
	}

	fmt.Fprintf(stdout, "✓ Installed %s connector at %s (ready, source=%s, not yet verified live)\n", name, destPath, rep.SecretSource)
	fmt.Fprintf(stdout, "  Verify live against upstream tools/list: ailang-worldd connector verify %s (or ailang-worldd doctor --online)\n", name)
	return exitOK
}

func setupAnalyticsConnector(cfg *connector.Config, reader *bufio.Reader, home string, stdout io.Writer) error {
	if bin, err := connectorLookPathFn("analytics-mcp"); err == nil && bin != "" {
		cfg.Command = []string{bin}
	} else if uvx, err := connectorLookPathFn("uvx"); err == nil && uvx != "" {
		cfg.Command = []string{uvx, "analytics-mcp"}
	} else {
		fmt.Fprintln(stdout, "Neither `analytics-mcp` nor `uvx` was found on PATH or /opt/homebrew/bin.")
		fmt.Fprintln(stdout, "Install uv with: brew install uv  (runs official googleanalytics/google-analytics-mcp via `uvx analytics-mcp`).")
		defBin := "/opt/homebrew/bin/uvx"
		if len(cfg.Command) > 0 && cfg.Command[0] != "" {
			defBin = cfg.Command[0]
		}
		custom, err := promptLine(reader, stdout, fmt.Sprintf("Path to uvx or analytics-mcp binary [%s]: ", defBin))
		if err != nil {
			return err
		}
		chosen := defBin
		if custom != "" {
			chosen = custom
		}
		if filepath.Base(chosen) == "analytics-mcp" {
			cfg.Command = []string{chosen}
		} else {
			cfg.Command = []string{chosen, "analytics-mcp"}
		}
	}

	fmt.Fprintln(stdout, "Note: Google Analytics (GA4) queries require credentials with the analytics.readonly scope and Viewer access on your GA4 property.")
	return ensureADCFile0600(cfg, "GOOGLE_APPLICATION_CREDENTIALS", home, reader, stdout)
}

func setupBlenderConnector(cfg *connector.Config, reader *bufio.Reader, stdout io.Writer) error {
	if bin, err := connectorLookPathFn("blender-mcp"); err == nil && bin != "" {
		cfg.Command = []string{bin}
	} else if uvx, err := connectorLookPathFn("uvx"); err == nil && uvx != "" {
		cfg.Command = []string{uvx, "blender-mcp"}
	} else {
		fmt.Fprintln(stdout, "Neither `blender-mcp` nor `uvx` was found on PATH or /opt/homebrew/bin.")
		fmt.Fprintln(stdout, "Install uv with: brew install uv  (runs local blender-mcp via `uvx blender-mcp`).")
		defBin := "/opt/homebrew/bin/uvx"
		if len(cfg.Command) > 0 && cfg.Command[0] != "" {
			defBin = cfg.Command[0]
		}
		custom, err := promptLine(reader, stdout, fmt.Sprintf("Path to uvx or blender-mcp binary [%s]: ", defBin))
		if err != nil {
			return err
		}
		chosen := defBin
		if custom != "" {
			chosen = custom
		}
		if filepath.Base(chosen) == "blender-mcp" {
			cfg.Command = []string{chosen}
		} else {
			cfg.Command = []string{chosen, "blender-mcp"}
		}
	}
	if cfg.Env == nil {
		cfg.Env = map[string]string{}
	}
	defHost := strings.TrimSpace(cfg.Env["BLENDER_HOST"])
	if defHost == "" {
		defHost = "127.0.0.1"
	}
	defPort := strings.TrimSpace(cfg.Env["BLENDER_PORT"])
	if defPort == "" {
		defPort = "9876"
	}
	cfg.Env["BLENDER_HOST"] = defHost
	cfg.Env["BLENDER_PORT"] = defPort
	fmt.Fprintf(stdout, "Note: Blender Studio connects over local loopback (%s:%s) with zero arbitrary Python execution and zero external credentials.\n", defHost, defPort)
	return nil
}

func setupBigQueryConnector(cfg *connector.Config, reader *bufio.Reader, home string, stdout io.Writer) error {
	if bin, err := connectorLookPathFn("toolbox"); err == nil && bin != "" {
		cfg.Command[0] = bin
	} else {
		fmt.Fprintln(stdout, "Google MCP Toolbox (`toolbox`) was not found on PATH or /opt/homebrew/bin.")
		fmt.Fprintln(stdout, "Install it with: brew install mcp-toolbox")
		custom, err := promptLine(reader, stdout, fmt.Sprintf("Path to toolbox binary [%s]: ", cfg.Command[0]))
		if err != nil {
			return err
		}
		if custom != "" {
			cfg.Command[0] = custom
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	detected := strings.TrimSpace(connectorDetectGCloudProjFn(ctx))
	if detected != "" {
		if ph, _ := connector.IsPlaceholder(detected); ph {
			detected = ""
		}
	}

	fmt.Fprintln(stdout, "Note: BigQuery queries executed by this connector will be billed to the configured GCP project.")
	var prompt string
	if detected != "" {
		prompt = fmt.Sprintf("GCP project ID to bill for BigQuery queries [%s]: ", detected)
	} else {
		prompt = "GCP project ID to bill for BigQuery queries: "
	}
	project, err := promptLine(reader, stdout, prompt)
	if err != nil {
		return err
	}
	if project == "" {
		project = detected
	}
	if project == "" {
		return errors.New("BIGQUERY_PROJECT is required (cannot be empty)")
	}
	if ph, err := connector.IsPlaceholder(project); err == nil && ph {
		return fmt.Errorf("BIGQUERY_PROJECT %q looks like a placeholder; enter a real GCP project ID", project)
	}
	if cfg.Env == nil {
		cfg.Env = map[string]string{}
	}
	cfg.Env["BIGQUERY_PROJECT"] = project

	return ensureADCFile0600(cfg, "GOOGLE_APPLICATION_CREDENTIALS", home, reader, stdout)
}

func setupGCSConnector(cfg *connector.Config, reader *bufio.Reader, home string, stdout io.Writer) error {
	if bin, err := connectorLookPathFn("node"); err == nil && bin != "" {
		cfg.Command[0] = bin
	}
	if len(cfg.Command) >= 2 {
		if _, err := os.Stat(cfg.Command[1]); err != nil {
			custom, err := promptLine(reader, stdout, fmt.Sprintf("Path to mcp_proxy_bundle.cjs [%s]: ", cfg.Command[1]))
			if err != nil {
				return err
			}
			if custom != "" {
				cfg.Command[1] = custom
			}
		}
	}
	return ensureADCFile0600(cfg, "GOOGLE_APPLICATION_CREDENTIALS", home, reader, stdout)
}

func ensureADCFile0600(cfg *connector.Config, envName, home string, reader *bufio.Reader, stdout io.Writer) error {
	spec := cfg.Secrets[envName]
	adcPath := spec.Path
	if adcPath == "" {
		adcPath = filepath.Join(home, ".config", "gcloud", "application_default_credentials.json")
	}
	info, err := os.Lstat(adcPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(stdout, "ADC credential file not found at %s.\n", adcPath)
			fmt.Fprintln(stdout, "Run `gcloud auth application-default login` or enter the path to a mode-0600 service account JSON.")
			custom, perr := promptLine(reader, stdout, fmt.Sprintf("Credential file path [%s]: ", adcPath))
			if perr != nil {
				return perr
			}
			if custom != "" {
				adcPath = custom
			}
			info, err = os.Lstat(adcPath)
		}
		if err != nil {
			return fmt.Errorf("credential file %s: %w", adcPath, err)
		}
	}
	if info.Mode().Perm() != 0o600 {
		if promptConfirm(reader, stdout, fmt.Sprintf("%s has mode %#o (want 0600). Fix permissions with chmod 600? [Y/n]: ", adcPath, info.Mode().Perm())) || false {
			if cerr := os.Chmod(adcPath, 0o600); cerr != nil {
				return fmt.Errorf("chmod 600 %s: %w", adcPath, cerr)
			}
		}
	}
	spec.Provider = connector.SecretProviderFile0600Path
	spec.Path = adcPath
	cfg.Secrets[envName] = spec
	return nil
}

func setupBrowserConnector(cfg *connector.Config, reader *bufio.Reader, stdout io.Writer) error {
	if bin, err := connectorLookPathFn("npx"); err == nil && bin != "" {
		cfg.Command = []string{bin, "-y", "@playwright/mcp@latest", "--headless", "--isolated"}
	}
	defDomains := strings.Join(cfg.AllowedDomains, ", ")
	if defDomains == "" {
		defDomains = "localhost, 127.0.0.1"
	}
	line, err := promptLine(reader, stdout, fmt.Sprintf("Allowed domains (comma-separated) [%s]: ", defDomains))
	if err != nil {
		return err
	}
	if line != "" {
		parts := strings.Split(line, ",")
		var domains []string
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				domains = append(domains, t)
			}
		}
		if len(domains) > 0 {
			cfg.AllowedDomains = domains
		}
	}
	return nil
}

func setupEmailConnector(cfg *connector.Config, reader *bufio.Reader, stdout io.Writer) error {
	if len(cfg.Command) == 0 {
		return errors.New("email template missing command")
	}
	if _, err := os.Stat(cfg.Command[0]); err != nil {
		custom, perr := promptLine(reader, stdout, fmt.Sprintf("Path to eparse_mcp_serve.sh [%s]: ", cfg.Command[0]))
		if perr != nil {
			return perr
		}
		if custom != "" {
			cfg.Command[0] = custom
		}
	}
	return nil
}

// setupSecretBearingConnector configures Sentry or GitHub credentials with
// 1Password FIRST (title-only discovery via `op item list --format=json`,
// never reading any secret value during discovery and never writing resolved
// values to disk) and mode-0600 secret file as fallback (read via hidden
// prompt, never passed on the command line or shell history).
func setupSecretBearingConnector(
	cfg *connector.Config,
	connName, envName, defaultTokenFile, secretsDir, account string,
	force bool,
	reader *bufio.Reader,
	stdout io.Writer,
) error {
	if cfg.Secrets == nil {
		cfg.Secrets = map[string]connector.SecretSpec{}
	}

	_, opErr := connector.ResolveOnePasswordBinary()
	if opErr == nil {
		fmt.Fprintf(stdout, "1Password CLI (op) detected — listing item titles for %q (zero secret values read)...\n", connName)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		matches, discErr := connector.DiscoverMatchingOnePasswordItems(ctx, connName, account)
		cancel()

		if discErr != nil {
			var oe *connector.OnePasswordError
			if errors.As(discErr, &oe) {
				switch oe.Kind {
				case connector.OpErrLockedOrTimeout:
					fmt.Fprintf(stdout, "! 1Password is locked or approval timed out (%s).\n", oe.Detail)
				case connector.OpErrItemNotFound:
					fmt.Fprintf(stdout, "! No matching 1Password item found (%s).\n", oe.Detail)
				default:
					fmt.Fprintf(stdout, "! 1Password discovery failed (%s).\n", oe.Detail)
				}
			} else {
				fmt.Fprintf(stdout, "! 1Password discovery failed: %v\n", discErr)
			}
			fmt.Fprintln(stdout, "You can enter an op:// reference manually or fall back to a mode-0600 file.")
		}

		if len(matches) > 0 {
			fmt.Fprintf(stdout, "Matching 1Password items for %s (titles only):\n", connName)
			for i, m := range matches {
				fmt.Fprintf(stdout, "  [%d] %s  (vault: %s, field: %s)\n", i+1, m.Title, m.Vault, m.SuggestedField)
			}
			fmt.Fprintln(stdout, "  [m] Enter custom op://<vault>/<item>/<field> reference")
			fmt.Fprintln(stdout, "  [f] Fallback: store token in a mode-0600 file")
			choice, err := promptLine(reader, stdout, "Choose credential source [1]: ")
			if err != nil {
				return err
			}
			if choice == "" {
				choice = "1"
			}
			if idx, err := strconv.Atoi(choice); err == nil && idx >= 1 && idx <= len(matches) {
				picked := matches[idx-1]
				field, err := promptLine(reader, stdout, fmt.Sprintf("1Password field name [%s]: ", picked.SuggestedField))
				if err != nil {
					return err
				}
				if field == "" {
					field = picked.SuggestedField
				}
				ref := fmt.Sprintf("op://%s/%s/%s", picked.Vault, picked.Title, field)
				if err := connector.ValidateOnePasswordRef(ref); err != nil {
					return err
				}
				cfg.Secrets[envName] = connector.SecretSpec{
					Provider: connector.SecretProviderOnePassword,
					Ref:      ref,
					Account:  account,
				}
				fmt.Fprintf(stdout, "Configured %s via 1Password reference %s (zero plaintext token on disk).\n", envName, ref)
				return nil
			}
			switch strings.ToLower(choice) {
			case "m":
				return promptManualOnePasswordRef(cfg, envName, account, reader, stdout)
			case "f":
				return setupFile0600SecretFallback(cfg, connName, envName, defaultTokenFile, secretsDir, force, reader, stdout)
			default:
				return fmt.Errorf("invalid choice %q", choice)
			}
		}

		// op is installed, but 0 matching titles found or discovery errored.
		fmt.Fprintln(stdout, "  [m] Enter custom op://<vault>/<item>/<field> reference (Recommended)")
		fmt.Fprintln(stdout, "  [f] Fallback: store token in a mode-0600 file")
		choice, err := promptLine(reader, stdout, "Choose credential source [m]: ")
		if err != nil {
			return err
		}
		if choice == "" || strings.ToLower(choice) == "m" {
			return promptManualOnePasswordRef(cfg, envName, account, reader, stdout)
		}
		if strings.ToLower(choice) == "f" {
			return setupFile0600SecretFallback(cfg, connName, envName, defaultTokenFile, secretsDir, force, reader, stdout)
		}
		return fmt.Errorf("invalid choice %q", choice)
	}

	fmt.Fprintln(stdout, "1Password CLI (op) is not installed (install it to keep secrets in 1Password op:// with zero plaintext files on disk).")
	fmt.Fprintln(stdout, "Falling back to mode-0600 secret file.")
	return setupFile0600SecretFallback(cfg, connName, envName, defaultTokenFile, secretsDir, force, reader, stdout)
}

func promptManualOnePasswordRef(cfg *connector.Config, envName, account string, reader *bufio.Reader, stdout io.Writer) error {
	ref, err := promptLine(reader, stdout, "1Password reference (op://<vault>/<item>/<field>): ")
	if err != nil {
		return err
	}
	if err := connector.ValidateOnePasswordRef(ref); err != nil {
		return err
	}
	cfg.Secrets[envName] = connector.SecretSpec{
		Provider: connector.SecretProviderOnePassword,
		Ref:      ref,
		Account:  account,
	}
	fmt.Fprintf(stdout, "Configured %s via 1Password reference %s (zero plaintext token on disk).\n", envName, ref)
	return nil
}

func setupFile0600SecretFallback(
	cfg *connector.Config,
	connName, envName, defaultTokenFile, secretsDir string,
	force bool,
	reader *bufio.Reader,
	stdout io.Writer,
) error {
	if secretsDir == "" {
		return errors.New("secrets directory is empty")
	}
	secretPath := filepath.Join(secretsDir, defaultTokenFile)
	writeSecret := true
	if info, err := os.Lstat(secretPath); err == nil && info.Mode().IsRegular() {
		// Check if existing file already holds a non-empty, non-placeholder token
		// without ever echoing or printing its contents.
		existingWorking := false
		if raw, rerr := os.ReadFile(secretPath); rerr == nil {
			trimmed := strings.TrimSpace(string(raw))
			for i := range raw {
				raw[i] = 0
			}
			if trimmed != "" {
				if ph, perr := connector.IsPlaceholder(trimmed); perr == nil && !ph {
					existingWorking = true
				}
			}
		}
		if existingWorking && !force {
			if !promptConfirm(reader, stdout, fmt.Sprintf("Secret file %s already exists. Overwrite it? [y/N]: ", secretPath)) {
				writeSecret = false
				if info.Mode().Perm() != 0o600 {
					if err := os.Chmod(secretPath, 0o600); err != nil {
						return fmt.Errorf("chmod 600 %s: %w", secretPath, err)
					}
				}
			}
		}
	}

	if writeSecret {
		token, err := readSecretNoHistory(fmt.Sprintf("Enter read-only %s token (hidden input, never stored in shell history): ", connName), reader, stdout)
		if err != nil {
			return err
		}
		token = strings.TrimSpace(token)
		if token == "" {
			return fmt.Errorf("%s token cannot be empty", envName)
		}
		if ph, err := connector.IsPlaceholder(token); err == nil && ph {
			return fmt.Errorf("%s token looks like a placeholder value; enter a real token", envName)
		}
		if err := os.MkdirAll(secretsDir, 0o700); err != nil {
			return fmt.Errorf("create secrets dir %s: %w", secretsDir, err)
		}
		buf := []byte(token + "\n")
		defer func() {
			for i := range buf {
				buf[i] = 0
			}
		}()
		tmp := secretPath + ".tmp"
		if err := os.WriteFile(tmp, buf, 0o600); err != nil {
			return fmt.Errorf("write secret file %s: %w", secretPath, err)
		}
		if err := os.Chmod(tmp, 0o600); err != nil {
			_ = os.Remove(tmp)
			return fmt.Errorf("chmod 600 %s: %w", secretPath, err)
		}
		if err := os.Rename(tmp, secretPath); err != nil {
			_ = os.Remove(tmp)
			return fmt.Errorf("install secret file %s: %w", secretPath, err)
		}
		fmt.Fprintf(stdout, "Saved mode-0600 secret file at %s.\n", secretPath)
	}

	cfg.Secrets[envName] = connector.SecretSpec{
		Provider: connector.SecretProviderFile0600,
		Path:     secretPath,
	}
	return nil
}

func promptLine(reader *bufio.Reader, out io.Writer, prompt string) (string, error) {
	fmt.Fprint(out, prompt)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func promptConfirm(reader *bufio.Reader, out io.Writer, prompt string) bool {
	ans, err := promptLine(reader, out, prompt)
	if err != nil {
		return false
	}
	low := strings.ToLower(strings.TrimSpace(ans))
	return low == "y" || low == "yes"
}

func readSecretNoHistory(prompt string, fallbackReader *bufio.Reader, out io.Writer) (string, error) {
	if connectorReadSecretFn != nil {
		return connectorReadSecretFn(prompt, out)
	}
	// When running interactively on a terminal, read directly from /dev/tty with
	// echo disabled so the secret never enters shell history or process args.
	if connectorSetupIn == nil {
		if tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err == nil {
			defer func() { _ = tty.Close() }()
			restoreEcho, err := disableTerminalEcho(tty)
			if err != nil {
				return "", fmt.Errorf("cannot hide terminal input, refusing to prompt for a secret: %w", err)
			}
			defer func() {
				_ = restoreEcho()
				fmt.Fprintln(out)
			}()
			fmt.Fprint(out, prompt)
			r := bufio.NewReader(tty)
			line, rerr := r.ReadString('\n')
			if rerr != nil && !errors.Is(rerr, io.EOF) {
				return "", rerr
			}
			return strings.TrimRight(line, "\r\n"), nil
		}
	}
	return promptLine(fallbackReader, out, prompt)
}

func detectGCloudDefaultProject(ctx context.Context) string {
	bin, err := lookupConnectorBinary("gcloud")
	if err != nil || bin == "" {
		return ""
	}
	out, err := toolprobe.OutputEnv(ctx, bin, "", []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
	}, "config", "get-value", "project")
	if err != nil {
		return ""
	}
	proj := strings.TrimSpace(string(out))
	if proj == "" || strings.EqualFold(proj, "(unset)") {
		return ""
	}
	return proj
}

func lookupConnectorBinary(name string) (string, error) {
	if p, err := exec.LookPath(name); err == nil && p != "" {
		return p, nil
	}
	for _, dir := range []string{"/opt/homebrew/bin", "/usr/local/bin"} {
		cand := filepath.Join(dir, name)
		if info, err := os.Stat(cand); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return cand, nil
		}
	}
	return "", fmt.Errorf("%s not found on PATH, /opt/homebrew/bin, or /usr/local/bin", name)
}
