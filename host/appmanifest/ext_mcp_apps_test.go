package appmanifest

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sunholo-data/ailang-world/host/connector"
)

func TestExternalMCPAppManifestsValid(t *testing.T) {
	cases := []struct {
		slug      string
		wantTitle string
		wantViews []string
	}{
		{
			slug:      "analytics",
			wantTitle: "Google Analytics (GA4)",
			wantViews: []string{"card", "table", "list", "output-link"},
		},
		{
			slug:      "bigquery",
			wantTitle: "BigQuery Analytics",
			wantViews: []string{"card", "table", "list", "output-link"},
		},
		{
			slug:      "blender",
			wantTitle: "Blender Studio",
			wantViews: []string{"card", "media", "table", "list", "output-link"},
		},
		{
			slug:      "sentry",
			wantTitle: "Sentry Error Triage",
			wantViews: []string{"card", "table", "list", "checklist", "output-link"},
		},
		{
			slug:      "email",
			wantTitle: "Email Archive",
			wantViews: []string{"card", "table", "list", "output-link"},
		},
		{
			slug:      "gcs",
			wantTitle: "Cloud Storage",
			wantViews: []string{"card", "table", "list", "output-link"},
		},
		{
			slug:      "docs",
			wantTitle: "Gemini & Dev Docs",
			wantViews: []string{"card", "list", "output-link"},
		},
		{
			slug:      "github",
			wantTitle: "GitHub Triage",
			wantViews: []string{"card", "list", "output-link"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.slug, func(t *testing.T) {
			path := filepath.Join("..", "..", "apps", tc.slug, "app.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			m, err := Parse(raw)
			if err != nil {
				t.Fatalf("Parse(%s): %v", path, err)
			}
			if problems := Validate(m); len(problems) > 0 {
				t.Fatalf("Validate(%s) returned problems: %v", path, problems)
			}
			if m.Schema != Schema {
				t.Errorf("schema = %q, want %q", m.Schema, Schema)
			}
			if m.Name != tc.slug {
				t.Errorf("name = %q, want %q", m.Name, tc.slug)
			}
			if m.Title != tc.wantTitle {
				t.Errorf("title = %q, want %q", m.Title, tc.wantTitle)
			}
			if !reflect.DeepEqual(m.Views, tc.wantViews) {
				t.Errorf("views = %v, want %v", m.Views, tc.wantViews)
			}
		})
	}
}

func TestExternalMCPConnectorConfigsValidAndReadOnly(t *testing.T) {
	cases := []struct {
		slug          string
		file          string
		wantTransport string
		wantSecretEnv string
		wantProvider  string
		wantTools     []string
	}{
		{
			slug:          "analytics",
			file:          "analytics.connector.json",
			wantTransport: connector.TransportStdio,
			wantSecretEnv: "GOOGLE_APPLICATION_CREDENTIALS",
			wantProvider:  connector.SecretProviderFile0600Path,
			wantTools:     []string{"get_account_summaries", "get_property_details", "get_custom_dimensions_and_metrics", "run_report", "run_realtime_report"},
		},
		{
			slug:          "bigquery",
			file:          "bigquery.connector.json",
			wantTransport: connector.TransportStdio,
			wantSecretEnv: "GOOGLE_APPLICATION_CREDENTIALS",
			wantProvider:  connector.SecretProviderFile0600Path,
			wantTools:     []string{"list_dataset_ids", "list_table_ids", "get_dataset_info", "get_table_info", "execute_sql"},
		},
		{
			slug:          "blender",
			file:          "blender.connector.json",
			wantTransport: connector.TransportStdio,
			wantTools:     []string{"get_scene_info", "get_object_info", "get_viewport_screenshot", "render_scene", "export_glb"},
		},
		{
			slug:          "sentry",
			file:          "sentry.connector.json",
			wantTransport: connector.TransportHTTP,
			wantSecretEnv: "SENTRY_AUTH_TOKEN",
			wantProvider:  connector.SecretProviderFile0600,
			wantTools:     []string{"whoami", "find_organizations", "find_projects", "search_issues", "get_issue_details"},
		},
		{
			slug:          "email",
			file:          "email.connector.json",
			wantTransport: connector.TransportStdio,
			wantTools:     []string{"email_query", "email_search", "email_search_attachments", "email_show", "email_thread", "email_new", "email_attachments", "email_github", "email_stats", "email_triage_summary"},
		},
		{
			slug:          "gcs",
			file:          "gcs.connector.json",
			wantTransport: connector.TransportStdio,
			wantSecretEnv: "GOOGLE_APPLICATION_CREDENTIALS",
			wantProvider:  connector.SecretProviderFile0600Path,
			wantTools:     []string{"list_buckets", "get_bucket_metadata", "list_objects", "get_object_metadata", "read_object"},
		},
		{
			slug:          "docs",
			file:          "docs.connector.json",
			wantTransport: connector.TransportHTTP,
			wantTools:     []string{"gemini_search_docs", "gemini_get_doc"},
		},
		{
			slug:          "github",
			file:          "github.connector.json",
			wantTransport: connector.TransportHTTP,
			wantSecretEnv: "GITHUB_TOKEN",
			wantProvider:  connector.SecretProviderFile0600,
			wantTools:     []string{"list_issues", "get_issue", "list_pull_requests", "get_pull_request", "search_issues", "search_code"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.slug, func(t *testing.T) {
			path := filepath.Join("..", "..", "apps", tc.slug, tc.file)
			cfg, err := connector.LoadConfig(path, "")
			if err != nil {
				t.Fatalf("connector.LoadConfig(%s): %v", path, err)
			}
			if cfg.Schema != connector.SchemaV1 {
				t.Errorf("schema = %q, want %q", cfg.Schema, connector.SchemaV1)
			}
			if cfg.Name != tc.slug {
				t.Errorf("name = %q, want %q", cfg.Name, tc.slug)
			}
			if cfg.Transport != tc.wantTransport {
				t.Errorf("transport = %q, want %q", cfg.Transport, tc.wantTransport)
			}
			if tc.wantSecretEnv != "" {
				sec, ok := cfg.Secrets[tc.wantSecretEnv]
				if !ok {
					t.Fatalf("missing secret %q in %s", tc.wantSecretEnv, path)
				}
				if sec.Provider != tc.wantProvider {
					t.Errorf("secret %q provider = %q, want %q", tc.wantSecretEnv, sec.Provider, tc.wantProvider)
				}
				if !filepath.IsAbs(sec.Path) {
					t.Errorf("secret %q path = %q, want absolute path", tc.wantSecretEnv, sec.Path)
				}
			}
			if len(cfg.Tools) != len(tc.wantTools) {
				t.Fatalf("tools count = %d, want %d (%v)", len(cfg.Tools), len(tc.wantTools), tc.wantTools)
			}
			for _, toolName := range tc.wantTools {
				spec, exists := cfg.Tools[toolName]
				if !exists {
					t.Errorf("missing expected tool %q", toolName)
					continue
				}
				if spec.Mode != connector.ModeRead {
					t.Errorf("tool %q mode = %q, want %q (strictly read-only)", toolName, spec.Mode, connector.ModeRead)
				}
			}
		})
	}
}
