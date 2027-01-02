// Unified Calm MCP & Confined Browser Workbench UI for BigQuery (#apps/bigquery),
// Sentry (#apps/sentry), and Confined Browser (#apps/browser).
// 100% DOM-only construction (createElement / textContent only),
// Tailscale Cookie Rule compliant (every fetch passes credentials: 'omit', cache: 'no-store'),
// and safe #apps-space mounting (appendChild only, never reordering siblings).
(() => {
  'use strict';

  const RUN_AIL_URL = '/surface/apps/run-ail';
  const CONNECTORS_URL = '/surface/apps/connectors.json';
  const CONNECTOR_CALL_URL = '/surface/apps/connectors/call';
  const CONNECTOR_ALLOW_DOMAIN_URL = '/surface/apps/connectors/allow-domain';
  const APP_RUNS_BASE_URL = '/surface/app-runs.json';

  const SUPPORTED_APPS = Object.freeze(['analytics', 'bigquery', 'blender', 'sentry', 'browser', 'email', 'gcs', 'docs', 'github']);

  const APP_SPECS = Object.freeze({
    analytics: Object.freeze({
      slug: 'analytics',
      title: 'Google Analytics (GA4)',
      subtitle: 'Read-only GA4 reports · official analytics-mcp · AILANG-validated · blind ADC',
      ailAction: 'report_plan',
      defaultTool: 'run_report',
      runLabel: 'Run report',
      busyRunLabel: 'Running…',
      fallbackHint:
        'brew install uv\n' +
        'ailang-worldd connector setup analytics\n' +
        '# Resolves analytics-mcp (or uvx analytics-mcp) and verifies mode-0600 ADC with analytics.readonly scope.',
    }),
    bigquery: Object.freeze({
      slug: 'bigquery',
      title: 'BigQuery',
      subtitle: 'Read-only SQL · Google MCP Toolbox · AILANG-validated',
      ailAction: 'query_plan',
      defaultTool: 'execute_sql',
      runLabel: 'Run query',
      busyRunLabel: 'Running…',
      fallbackHint:
        'brew install mcp-toolbox\n' +
        'ailang-worldd connector setup bigquery\n' +
        '# Detects your gcloud default project (billed for queries) and verifies mode-0600 ADC.',
    }),
    blender: Object.freeze({
      slug: 'blender',
      title: 'Blender Studio',
      subtitle: 'On-prem Blender scene inspection · confined .png renders & .glb exports · zero Python exec',
      ailAction: 'scene_plan',
      defaultTool: 'get_scene_info',
      runLabel: 'Run Blender',
      busyRunLabel: 'Rendering…',
      fallbackHint:
        'brew install uv\n' +
        'ailang-worldd connector setup blender\n' +
        '# Connects over local loopback (127.0.0.1:9876) to BlenderMCP with zero arbitrary code execution.',
    }),
    sentry: Object.freeze({
      slug: 'sentry',
      title: 'Sentry',
      subtitle: 'Issue triage · AILANG-validated · blind credentials',
      ailAction: 'triage_plan',
      defaultTool: 'search_issues',
      runLabel: 'Fetch issues',
      busyRunLabel: 'Fetching…',
      fallbackHint:
        'ailang-worldd connector setup sentry\n' +
        '# Uses 1Password (op://) first when op CLI is installed, or a mode-0600 file fallback (Sentry-Bearer).',
    }),
    browser: Object.freeze({
      slug: 'browser',
      title: 'Confined Browser',
      subtitle: 'Single address bar · screenshot + interactive accessibility snapshot · Passkey-gated domain allowlist',
      ailAction: 'browse_plan',
      defaultTool: 'browser_snapshot',
      runLabel: 'Open',
      busyRunLabel: 'Browsing…',
      fallbackHint:
        'ailang-worldd connector setup browser',
    }),
    email: Object.freeze({
      slug: 'email',
      title: 'Email Archive',
      subtitle: 'Read-only MailMate archive · local AILANG eparse MCP · chains to Document Studio',
      ailAction: 'search_plan',
      defaultTool: 'email_search',
      runLabel: 'Search mail',
      busyRunLabel: 'Searching…',
      fallbackHint:
        'ailang-worldd connector setup email',
    }),
    gcs: Object.freeze({
      slug: 'gcs',
      title: 'Cloud Storage',
      subtitle: 'Read-only GCS explorer · Google Cloud MCP · blind ADC · chains to Document Studio',
      ailAction: 'browse_plan',
      defaultTool: 'list_objects',
      runLabel: 'Browse GCS',
      busyRunLabel: 'Fetching…',
      fallbackHint:
        'ailang-worldd connector setup gcs',
    }),
    docs: Object.freeze({
      slug: 'docs',
      title: 'Gemini & Dev Docs',
      subtitle: 'Grounded official Gemini API & SDK docs · hosted MCP · zero credentials',
      ailAction: 'search_plan',
      defaultTool: 'gemini_search_docs',
      runLabel: 'Search docs',
      busyRunLabel: 'Searching…',
      fallbackHint:
        'ailang-worldd connector setup docs',
    }),
    github: Object.freeze({
      slug: 'github',
      title: 'GitHub Triage',
      subtitle: 'Read-only issues & PRs · official GitHub MCP · blind PAT',
      ailAction: 'triage_plan',
      defaultTool: 'list_issues',
      runLabel: 'Fetch GitHub',
      busyRunLabel: 'Fetching…',
      fallbackHint:
        'ailang-worldd connector setup github\n' +
        '# Uses 1Password (op://) first when op CLI is installed, or a mode-0600 file fallback.',
    }),
  });

  const BQ_LIMIT_OPTIONS = Object.freeze([50, 100, 500]);
  const BLENDER_TOOL_OPTIONS = Object.freeze([
    Object.freeze({ value: 'get_scene_info', label: 'Inspect active scene' }),
    Object.freeze({ value: 'get_object_info', label: 'Inspect object' }),
    Object.freeze({ value: 'get_viewport_screenshot', label: 'Capture viewport (.png)' }),
    Object.freeze({ value: 'render_scene', label: 'Render scene (.png)' }),
    Object.freeze({ value: 'export_glb', label: 'Export 3D model (.glb)' }),
  ]);
  const BLENDER_ENGINE_OPTIONS = Object.freeze(['BLENDER_EEVEE_NEXT', 'BLENDER_EEVEE', 'CYCLES', 'WORKBENCH']);
  const GA_TOOL_OPTIONS = Object.freeze([
    Object.freeze({ value: 'run_report', label: 'Run GA4 report' }),
    Object.freeze({ value: 'run_realtime_report', label: 'Realtime report (30m)' }),
    Object.freeze({ value: 'get_account_summaries', label: 'List accounts & properties' }),
    Object.freeze({ value: 'get_property_details', label: 'Property details' }),
    Object.freeze({ value: 'get_custom_dimensions_and_metrics', label: 'Custom dimensions & metrics' }),
  ]);
  const GA_DATE_PRESETS = Object.freeze(['7daysAgo', '14daysAgo', '30daysAgo', '90daysAgo', 'yesterday', 'today']);
  const SENTRY_LEVEL_OPTIONS = Object.freeze(['error', 'fatal', 'warning', 'all']);
  const EMAIL_TOOL_OPTIONS = Object.freeze([
    Object.freeze({ value: 'email_search', label: 'Semantic + keyword search' }),
    Object.freeze({ value: 'email_query', label: 'Header filter query' }),
    Object.freeze({ value: 'email_search_attachments', label: 'Search PDF attachments' }),
    Object.freeze({ value: 'email_new', label: 'Recent mail (window)' }),
    Object.freeze({ value: 'email_github', label: 'GitHub triage (7d)' }),
    Object.freeze({ value: 'email_stats', label: 'Archive stats & freshness' }),
  ]);
  const GCS_TOOL_OPTIONS = Object.freeze([
    Object.freeze({ value: 'list_buckets', label: 'List buckets' }),
    Object.freeze({ value: 'list_objects', label: 'List objects' }),
    Object.freeze({ value: 'read_object', label: 'Read object' }),
    Object.freeze({ value: 'get_object_metadata', label: 'Object metadata' }),
  ]);
  const DOCS_LANG_OPTIONS = Object.freeze([
    Object.freeze({ value: '', label: 'All languages' }),
    Object.freeze({ value: 'python', label: 'Python' }),
    Object.freeze({ value: 'javascript', label: 'JavaScript / TS' }),
    Object.freeze({ value: 'go', label: 'Go' }),
    Object.freeze({ value: 'java', label: 'Java' }),
    Object.freeze({ value: 'dotnet', label: '.NET' }),
  ]);
  const GITHUB_TOOL_OPTIONS = Object.freeze([
    Object.freeze({ value: 'list_issues', label: 'List issues' }),
    Object.freeze({ value: 'list_pull_requests', label: 'List PRs' }),
    Object.freeze({ value: 'search_issues', label: 'Search issues' }),
    Object.freeze({ value: 'search_code', label: 'Search code' }),
  ]);
  const GITHUB_STATE_OPTIONS = Object.freeze(['open', 'closed', 'all']);

  function isSupportedMCPApp(slug) {
    return SUPPORTED_APPS.includes(String(slug || '').trim().toLowerCase());
  }

  function safeBlobHref(raw) {
    const u = String(raw || '').trim();
    if (!u || !u.startsWith('/surface/app-runs/blob')) return '';
    if (u.includes('download=1')) return u;
    return u + (u.includes('?') ? '&download=1' : '?download=1');
  }

  function safeInlineBlobHref(raw) {
    const u = String(raw || '').trim();
    if (!u || !u.startsWith('/surface/app-runs/blob')) return '';
    return u.replace(/([?&])download=1(&|$)/, (_, p, s) => (s === '&' ? p : ''));
  }

  function normalizeBrowserAddressInput(raw) {
    const s = String(raw || '').trim();
    if (!s) return '';
    if (/^(localhost|127\.0\.0\.1)([:/?#]|$)/i.test(s)) return 'http://' + s;
    // "example.com:8443" is a host and port; any other "word:" is a scheme, left for the policy to judge.
    if (/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(s) && !/^[a-zA-Z0-9.-]+:\d+([/?#]|$)/.test(s)) return s;
    return 'https://' + s;
  }

  // A pasted address names its host; anything else goes to the server as typed.
  function domainFromInput(raw) {
    const s = String(raw || '').trim();
    if (!/^https?:\/\//i.test(s)) return s;
    try { return new URL(s).hostname; } catch (_) { return s; }
  }

  // World.app is an unsigned web view, and macOS gives those no Passkey prompt.
  function inWorldApp(win) {
    return /WorldApp\//.test(String((win && win.navigator && win.navigator.userAgent) || ''));
  }

  function extractBlockedBrowserHost(callData, fallbackUrl) {
    if (callData && typeof callData === 'object') {
      const direct = String(callData.blocked_host || '').trim().toLowerCase();
      if (direct) return direct;
    }
    const errText = String(
      (callData && typeof callData === 'object')
        ? (callData.error || (callData.run && callData.run.error) || '')
        : (callData || '')
    );
    const m = errText.match(/browser url host "([^"]+)" is not in allowed_domains/i);
    if (m && m[1]) return m[1].trim().toLowerCase();
    if (/allowed_domains is empty/i.test(errText) && fallbackUrl) {
      try {
        const u = new URL(normalizeBrowserAddressInput(fallbackUrl));
        if (u.hostname) return u.hostname.toLowerCase();
      } catch (_) {}
    }
    return '';
  }

  function formatAppRunRef(app, runId, fileName) {
    const a = String(app || '').trim();
    const r = String(runId || '').trim();
    const f = String(fileName || 'output.json').trim();
    if (!a || !r || !f) return '';
    return `app-run:${a}/${r}/${f}`;
  }

  function formatRunTime(iso) {
    const s = String(iso || '').trim();
    const m = s.match(/^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})/);
    return m ? `${m[1]} ${m[2]}Z` : s;
  }

  function formatDuration(ms) {
    const n = Number(ms);
    if (!Number.isFinite(n) || n < 0) return '';
    if (n < 1000) return `${Math.round(n)} ms`;
    return `${(n / 1000).toFixed(1)} s`;
  }

  function connectorStatusInfo(entry) {
    if (!entry || !entry.installed) {
      return {
        ready: false,
        tone: 'setup',
        label: 'Setup required',
        detail: 'Connector config is not installed yet. Run ailang-worldd connector setup (uses 1Password op:// first when installed).',
      };
    }
    if (entry.error) {
      return {
        ready: false,
        tone: 'error',
        label: 'Config error',
        detail: String(entry.error),
      };
    }
    const issues = Array.isArray(entry.issues) ? entry.issues : [];
    const issueSummary = issues.map((it) => (it && it.message) ? it.message : (it && it.field ? `${it.field} (${it.kind || 'invalid'})` : '')).filter(Boolean).join('; ');
    if (entry.ready === false || entry.readiness_status === 'not_set_up' || issues.length > 0) {
      if (entry.secret_status === 'op_not_installed') {
        return {
          ready: false,
          tone: 'setup',
          label: 'Not set up',
          detail: issueSummary || '1Password CLI (op) is not installed; install op or switch to a mode-0600 file.',
        };
      }
      if (entry.secret_status === 'invalid_perms') {
        return {
          ready: false,
          tone: 'warn',
          label: 'Fix permissions',
          detail: issueSummary || 'Secret file must be a regular file with chmod 600 permissions.',
        };
      }
      return {
        ready: false,
        tone: 'setup',
        label: 'Not set up',
        detail: issueSummary || 'Connector has missing or placeholder fields. Run ailang-worldd connector setup (1Password op:// recommended).',
      };
    }
    if (entry.secret_status === 'missing_secret') {
      return {
        ready: false,
        tone: 'setup',
        label: 'Secret missing',
        detail: 'Secret is missing. Run ailang-worldd connector setup (uses 1Password op:// first, or mode-0600 file fallback).',
      };
    }
    if (entry.secret_status === 'invalid_perms') {
      return {
        ready: false,
        tone: 'warn',
        label: 'Fix permissions',
        detail: 'Secret file must be a regular file with chmod 600 permissions.',
      };
    }
    if (entry.secret_status === 'op_not_installed') {
      return {
        ready: false,
        tone: 'setup',
        label: 'Not set up',
        detail: '1Password CLI (op) is not installed; install op or configure a mode-0600 secret file.',
      };
    }
    const srcLabel = entry.secret_source && entry.secret_source !== 'none'
      ? `Source: ${entry.secret_source}`
      : 'No secrets required';
    const verifiedLive = entry.verified_live === true && Boolean(entry.verified_at);
    const verifyText = verifiedLive
      ? `Verified live ${formatRunTime(entry.verified_at)}`
      : 'Not yet verified live';
    const lastErrNote = entry.last_status === 'error' && entry.last_error
      ? ` · Last call failed: ${entry.last_error}`
      : '';
    return {
      ready: true,
      verifiedLive,
      tone: entry.last_status === 'error' ? 'warn' : 'ready',
      label: verifiedLive ? 'Ready · Verified' : 'Ready · Unverified',
      detail: `${srcLabel} · ${verifyText}${lastErrNote}`,
    };
  }

  function buildAILRequest(slug, formValues) {
    const key = String(slug || '').trim().toLowerCase();
    const fv = formValues || {};
    if (key === 'analytics') {
      const tool = String(fv.tool || 'run_report').trim();
      const metrics = String(fv.metrics || '').split(',').map(s => s.trim()).filter(Boolean);
      const dimensions = String(fv.dimensions || '').split(',').map(s => s.trim()).filter(Boolean);
      return {
        app: 'analytics',
        action: 'report_plan',
        params: {
          tool,
          property_id: String(fv.propertyId || '').trim(),
          start_date: String(fv.startDate || '7daysAgo').trim(),
          end_date: String(fv.endDate || 'today').trim(),
          metrics,
          dimensions,
          limit: Number(fv.limit) || 100,
        },
      };
    }
    if (key === 'bigquery') {
      const limit = Number(fv.limit) || 100;
      return {
        app: 'bigquery',
        action: 'query_plan',
        params: {
          sql: String(fv.sql || '').trim(),
          limit,
        },
      };
    }
    if (key === 'blender') {
      const tool = String(fv.tool || 'get_scene_info').trim();
      const defaultOut = tool === 'export_glb' ? 'scene.glb' : 'render.png';
      return {
        app: 'blender',
        action: 'scene_plan',
        params: {
          tool,
          object_name: String(fv.objectName || '').trim(),
          max_size: Number(fv.maxSize) || 800,
          engine: String(fv.engine || 'BLENDER_EEVEE_NEXT').trim(),
          width: Number(fv.width) || 1024,
          height: Number(fv.height) || 768,
          samples: Number(fv.samples) || 32,
          output_name: String(fv.outputName || defaultOut).trim() || defaultOut,
        },
      };
    }
    if (key === 'sentry') {
      return {
        app: 'sentry',
        action: 'triage_plan',
        params: {
          organizationSlug: String(fv.org || '').trim(),
          projectSlugOrId: String(fv.project || '').trim(),
          level: String(fv.level || 'error').trim(),
          query: String(fv.query || '').trim(),
        },
      };
    }
    if (key === 'browser') {
      const normalizedUrl = normalizeBrowserAddressInput(fv.url);
      return {
        app: 'browser',
        action: 'browse_plan',
        params: {
          url: normalizedUrl,
          tool: String(fv.tool || 'browser_snapshot').trim(),
          viewport_w: 1280,
          viewport_h: 800,
        },
      };
    }
    if (key === 'email') {
      return {
        app: 'email',
        action: 'search_plan',
        params: {
          tool: String(fv.tool || 'email_search').trim(),
          query: String(fv.query || '').trim(),
          since: String(fv.since || '7d').trim(),
          top: Number(fv.top) || 15,
        },
      };
    }
    if (key === 'gcs') {
      return {
        app: 'gcs',
        action: 'browse_plan',
        params: {
          tool: String(fv.tool || 'list_objects').trim(),
          project_id: String(fv.projectId || '').trim(),
          bucket: String(fv.bucket || '').trim(),
          object: String(fv.object || '').trim(),
          page_size: Number(fv.pageSize) || 50,
        },
      };
    }
    if (key === 'docs') {
      return {
        app: 'docs',
        action: 'search_plan',
        params: {
          tool: String(fv.tool || 'gemini_search_docs').trim(),
          query: String(fv.query || '').trim(),
          language: String(fv.language || '').trim(),
          limit: Number(fv.limit) || 8,
        },
      };
    }
    if (key === 'github') {
      return {
        app: 'github',
        action: 'triage_plan',
        params: {
          tool: String(fv.tool || 'list_issues').trim(),
          owner: String(fv.owner || '').trim(),
          repo: String(fv.repo || '').trim(),
          state: String(fv.state || 'open').trim(),
          query: String(fv.query || '').trim(),
          limit: Number(fv.limit) || 20,
        },
      };
    }
    return null;
  }

  function buildConnectorCallRequest(slug, formValues, ailResult) {
    const key = String(slug || '').trim().toLowerCase();
    const spec = APP_SPECS[key];
    if (!spec) return null;
    const fv = formValues || {};
    const plan = (ailResult && ailResult.plan && typeof ailResult.plan === 'object') ? ailResult.plan : {};

    if (key === 'analytics') {
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : String(fv.tool || spec.defaultTool).trim();
      if (tool === 'get_account_summaries') {
        return { connector: 'analytics', tool, args: {} };
      }
      const rawProp = String(plan.property_id || fv.propertyId || '').trim();
      const propertyId = rawProp.startsWith('properties/') ? rawProp.slice('properties/'.length) : rawProp;
      if (tool === 'get_property_details' || tool === 'get_custom_dimensions_and_metrics') {
        return { connector: 'analytics', tool, args: { property_id: propertyId } };
      }
      const metrics = Array.isArray(plan.metrics)
        ? plan.metrics.filter(Boolean)
        : String(fv.metrics || '').split(',').map(s => s.trim()).filter(Boolean);
      const dimensions = Array.isArray(plan.dimensions)
        ? plan.dimensions.filter(Boolean)
        : String(fv.dimensions || '').split(',').map(s => s.trim()).filter(Boolean);
      const limit = Number(plan.limit) || Number(fv.limit) || 100;
      if (tool === 'run_realtime_report') {
        return {
          connector: 'analytics',
          tool,
          args: {
            property_id: propertyId,
            dimensions,
            metrics,
            limit,
          },
        };
      }
      const startDate = String(plan.start_date || fv.startDate || '7daysAgo').trim();
      const endDate = String(plan.end_date || fv.endDate || 'today').trim();
      return {
        connector: 'analytics',
        tool,
        args: {
          property_id: propertyId,
          date_ranges: [{ start_date: startDate, end_date: endDate }],
          dimensions,
          metrics,
          limit,
        },
      };
    }
    if (key === 'bigquery') {
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : spec.defaultTool;
      const sql = String(fv.sql || '').trim();
      if (tool === 'execute_sql') {
        return {
          connector: 'bigquery',
          tool,
          args: { sql },
        };
      }
      const limit = Number(plan.row_limit) || Number(plan.limit) || Number(fv.limit) || 100;
      return {
        connector: 'bigquery',
        tool,
        args: { sql, limit },
      };
    }
    if (key === 'blender') {
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : String(fv.tool || spec.defaultTool).trim();
      if (tool === 'get_scene_info') {
        return { connector: 'blender', tool, args: {} };
      }
      if (tool === 'get_object_info') {
        return {
          connector: 'blender',
          tool,
          args: { object_name: String(plan.object_name || fv.objectName || '').trim() },
        };
      }
      if (tool === 'get_viewport_screenshot') {
        return {
          connector: 'blender',
          tool,
          args: { max_size: Number(plan.max_size) || Number(fv.maxSize) || 800 },
        };
      }
      if (tool === 'export_glb') {
        const objName = String(plan.object_name || fv.objectName || '').trim();
        const outputName = String(plan.output_name || fv.outputName || 'scene.glb').trim() || 'scene.glb';
        const args = { output_name: outputName };
        if (objName) args.object_name = objName;
        return { connector: 'blender', tool, args };
      }
      return {
        connector: 'blender',
        tool,
        args: {
          engine: String(plan.engine || fv.engine || 'BLENDER_EEVEE_NEXT').trim(),
          width: Number(plan.width) || Number(fv.width) || 1024,
          height: Number(plan.height) || Number(fv.height) || 768,
          samples: Number(plan.samples) || Number(fv.samples) || 32,
          output_name: String(plan.output_name || fv.outputName || 'render.png').trim() || 'render.png',
        },
      };
    }
    if (key === 'sentry') {
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : spec.defaultTool;
      const baseQuery = typeof plan.query === 'string' && plan.query.trim() ? plan.query.trim() : String(fv.query || '').trim();
      const level = String(plan.level || fv.level || 'error').trim().toLowerCase();
      let query = baseQuery || 'is:unresolved';
      if (level && level !== 'all' && !query.toLowerCase().includes('level:')) {
        query = `level:${level} ${query}`;
      }
      const limit = Number(plan.limit) || 20;
      const org = String(plan.organizationSlug || plan.org || fv.org || '').trim();
      const proj = String(plan.projectSlugOrId || plan.project || fv.project || '').trim();
      const args = { query, limit };
      if (org) args.organizationSlug = org;
      if (proj) args.projectSlugOrId = proj;
      return {
        connector: 'sentry',
        tool,
        args,
      };
    }
    if (key === 'browser') {
      const chosen = String(fv.tool || spec.defaultTool).trim() || spec.defaultTool;
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : chosen;
      const normalizedUrl = normalizeBrowserAddressInput(fv.url);
      const args = { url: normalizedUrl };
      if (tool === 'browser_snapshot') {
        args.include_screenshot = true;
      }
      return {
        connector: 'browser',
        tool,
        args,
      };
    }
    if (key === 'email') {
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : String(fv.tool || spec.defaultTool).trim();
      const query = String(fv.query || '').trim();
      const since = String(fv.since || '7d').trim() || '7d';
      const top = Number(plan.top) || Number(fv.top) || 15;
      if (tool === 'email_stats' || tool === 'email_triage_summary') {
        return { connector: 'email', tool, args: {} };
      }
      if (tool === 'email_github') {
        return { connector: 'email', tool, args: { since } };
      }
      if (tool === 'email_new') {
        return { connector: 'email', tool, args: { since, filter: query, limit: top } };
      }
      if (tool === 'email_query') {
        return { connector: 'email', tool, args: { expr: query } };
      }
      if (tool === 'email_show') {
        return { connector: 'email', tool, args: { term: query, full: 1 } };
      }
      return { connector: 'email', tool, args: { query, top } };
    }
    if (key === 'gcs') {
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : String(fv.tool || spec.defaultTool).trim();
      const projectId = String(fv.projectId || '').trim();
      const bucketName = String(fv.bucket || '').trim();
      const obj = String(fv.object || '').trim();
      const pageSize = Number(plan.page_size) || Number(fv.pageSize) || 50;
      if (tool === 'list_buckets') {
        return { connector: 'gcs', tool, args: { projectId, pageSize } };
      }
      if (tool === 'list_objects') {
        const args = { bucketName, pageSize };
        if (obj) args.prefix = obj;
        return { connector: 'gcs', tool, args };
      }
      return { connector: 'gcs', tool, args: { bucketName, objectName: obj } };
    }
    if (key === 'docs') {
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : String(fv.tool || spec.defaultTool).trim();
      const query = String(fv.query || '').trim();
      if (tool === 'gemini_get_doc') {
        return { connector: 'docs', tool, args: { chunk_id: query } };
      }
      const args = { query, limit: Number(plan.limit) || Number(fv.limit) || 8 };
      const lang = String(fv.language || '').trim();
      if (lang) args.language = lang;
      return { connector: 'docs', tool, args };
    }
    if (key === 'github') {
      const tool = typeof plan.tool === 'string' && plan.tool.trim() ? plan.tool.trim() : String(fv.tool || spec.defaultTool).trim();
      const owner = String(fv.owner || '').trim();
      const repo = String(fv.repo || '').trim();
      const state = String(fv.state || 'open').trim();
      const query = String(fv.query || '').trim();
      const perPage = Number(plan.limit) || Number(fv.limit) || 20;
      if (tool === 'search_issues' || tool === 'search_code') {
        return { connector: 'github', tool, args: { q: query, perPage } };
      }
      return { connector: 'github', tool, args: { owner, repo, state, perPage } };
    }
    return null;
  }

  function unwrapConnectorEnvelope(raw) {
    let parsed = raw;
    if (typeof raw === 'string') {
      const trimmed = raw.trim();
      if (!trimmed) return { envelope: null, payload: null, text: '' };
      if (trimmed[0] === '{' || trimmed[0] === '[') {
        try {
          parsed = JSON.parse(trimmed);
        } catch (_) {
          return { envelope: null, payload: null, text: trimmed };
        }
      } else {
        return { envelope: null, payload: null, text: trimmed };
      }
    }
    if (!parsed || typeof parsed !== 'object') {
      return { envelope: null, payload: parsed, text: parsed == null ? '' : String(parsed) };
    }
    if (parsed.schema === 'world/connector-output/v1') {
      if (parsed.result !== undefined) {
        return { envelope: parsed, payload: parsed.result, text: typeof parsed.result === 'string' ? parsed.result : '' };
      }
      if (typeof parsed.result_text === 'string') {
        const innerText = parsed.result_text.trim();
        if (innerText && (innerText[0] === '{' || innerText[0] === '[')) {
          try {
            return { envelope: parsed, payload: JSON.parse(innerText), text: innerText };
          } catch (_) {}
        }
        return { envelope: parsed, payload: null, text: parsed.result_text };
      }
      return { envelope: parsed, payload: null, text: '' };
    }
    return { envelope: null, payload: parsed, text: '' };
  }

  function normalizeDigestString(raw) {
    const s = String(raw || '').trim();
    if (!s) return '';
    if (s.startsWith('sha256:')) return s;
    if (/^[a-fA-F0-9]{64}$/.test(s)) return 'sha256:' + s.toLowerCase();
    return s;
  }

  function shortDigestLabel(digest) {
    const s = String(digest || '').trim();
    if (!s) return '';
    if (s.startsWith('sha256:') && s.length > 19) return s.slice(0, 19) + '…';
    return s.length > 16 ? s.slice(0, 15) + '…' : s;
  }

  function extractConnectorProvenance(rawOrEnvelope, fallbackMeta) {
    const fb = (fallbackMeta && typeof fallbackMeta === 'object') ? fallbackMeta : {};
    let env = null;
    if (rawOrEnvelope && typeof rawOrEnvelope === 'object' && rawOrEnvelope.schema === 'world/connector-output/v1') {
      env = rawOrEnvelope;
    } else if (typeof rawOrEnvelope === 'string') {
      const trimmed = rawOrEnvelope.trim();
      if (trimmed.startsWith('{')) {
        try {
          const parsed = JSON.parse(trimmed);
          if (parsed && typeof parsed === 'object' && parsed.schema === 'world/connector-output/v1') {
            env = parsed;
          }
        } catch (_) {
          // Preview JSON may be truncated past maxAppRunPreviewBytes; recover top-level envelope metadata safely.
          if (trimmed.includes('"world/connector-output/v1"')) {
            const pickStr = (key) => {
              const re = new RegExp(`"${key}"\\s*:\\s*"([^"\\\\]*(?:\\\\.[^"\\\\]*)*)"`);
              const m = trimmed.match(re);
              return m ? m[1] : '';
            };
            const durMatch = trimmed.match(/"duration_ms"\s*:\s*(\d+)/);
            env = {
              schema: pickStr('schema') || 'world/connector-output/v1',
              connector: pickStr('connector'),
              connector_sha256: pickStr('connector_sha256'),
              tool: pickStr('tool'),
              mode: pickStr('mode'),
              truth: pickStr('truth'),
              request_sha256: pickStr('request_sha256'),
              response_sha256: pickStr('response_sha256'),
              duration_ms: durMatch ? Number(durMatch[1]) : undefined,
            };
          }
        }
      }
    }

    const schema = String((env && env.schema) || fb.schema || '').trim();
    const connector = String((env && env.connector) || fb.connector || '').trim();
    const tool = String((env && env.tool) || fb.tool || '').trim();
    const mode = String((env && env.mode) || fb.mode || '').trim();
    const truth = String((env && env.truth) || fb.truth || '').trim();
    const connectorSHA = normalizeDigestString((env && env.connector_sha256) || fb.connector_sha256 || '');
    const requestSHA = normalizeDigestString((env && env.request_sha256) || fb.request_sha256 || '');
    const responseSHA = normalizeDigestString((env && env.response_sha256) || fb.response_sha256 || '');
    const outputSHA = normalizeDigestString(fb.outputSHA256 || fb.output_sha256 || '');
    const durVal = (env && Number.isFinite(Number(env.duration_ms)))
      ? Number(env.duration_ms)
      : (Number.isFinite(Number(fb.durationMS)) ? Number(fb.durationMS) : null);

    const hasProvenance = Boolean(schema || connectorSHA || requestSHA || responseSHA || outputSHA);
    if (!hasProvenance) return null;

    return {
      schema: schema || 'world/connector-output/v1',
      connector,
      tool,
      mode,
      truth: truth || 'CLAIMED',
      duration_ms: durVal,
      connector_sha256: connectorSHA,
      request_sha256: requestSHA,
      response_sha256: responseSHA,
      output_sha256: outputSHA,
    };
  }

  function formatEmailDate(raw) {
    const s = String(raw || '').trim();
    if (!s) return '';
    const iso = s.match(/^(\d{4}-\d{2}-\d{2})[T ](\d{2}:\d{2})/);
    if (iso) return `${iso[1]} ${iso[2]}`;
    const ymd = s.match(/^(\d{4}-\d{2}-\d{2})$/);
    if (ymd) return ymd[1];
    if (/[a-zA-Z]{3}/.test(s) && /\d{4}/.test(s)) {
      const parsedMs = Date.parse(s);
      if (Number.isFinite(parsedMs)) {
        const d = new Date(parsedMs);
        const pad = (n) => String(n).padStart(2, '0');
        return `${d.getUTCFullYear()}-${pad(d.getUTCMonth() + 1)}-${pad(d.getUTCDate())} ${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())}`;
      }
    }
    return s.length > 24 ? s.slice(0, 23) + '…' : s;
  }

  function formatEmailSender(raw) {
    if (raw === null || raw === undefined) return '';
    if (Array.isArray(raw)) {
      return raw.map(formatEmailSender).filter(Boolean).join(', ');
    }
    if (typeof raw === 'object') {
      const name = String(raw.name || raw.display_name || raw.displayName || '').trim();
      const addr = String(raw.email || raw.address || raw.addr || '').trim();
      if (name && addr && name.toLowerCase() !== addr.toLowerCase()) return `${name} <${addr}>`;
      return name || addr || '';
    }
    return String(raw).replace(/\s+/g, ' ').trim();
  }

  function cleanEmailSnippet(raw, maxLen) {
    const limit = Number(maxLen) > 0 ? Number(maxLen) : 220;
    const cleaned = String(raw || '').replace(/\s+/g, ' ').trim();
    if (!cleaned) return { display: '', full: '' };
    return {
      display: cleaned.length > limit ? cleaned.slice(0, limit - 1) + '…' : cleaned,
      full: cleaned,
    };
  }

  function pickFirstField(obj, keys) {
    if (!obj || typeof obj !== 'object') return undefined;
    for (const k of keys) {
      if (obj[k] !== undefined && obj[k] !== null && String(obj[k]).trim() !== '') {
        return obj[k];
      }
    }
    return undefined;
  }

  function normalizeEmailRecord(rec) {
    if (!rec || typeof rec !== 'object' || Array.isArray(rec)) return null;
    const rawDateVal = pickFirstField(rec, [
      'date', 'sent_at', 'received_at', 'date_iso', 'timestamp', 'created_at', 'date_str', 'internal_date', 'Date',
    ]);
    let senderVal = pickFirstField(rec, [
      'sender', 'from', 'from_addr', 'from_address', 'author', 'sender_email', 'From', 'Sender',
    ]);
    if (senderVal === undefined) {
      const fname = String(rec.from_name || rec.sender_name || '').trim();
      const faddr = String(rec.from_email || rec.email || '').trim();
      if (fname && faddr) senderVal = `${fname} <${faddr}>`;
      else if (fname || faddr) senderVal = fname || faddr;
    }
    const subjectVal = pickFirstField(rec, ['subject', 'title', 'thread_subject', 'Subject']);
    const snippetVal = pickFirstField(rec, [
      'snippet', 'excerpt', 'preview', 'body_snippet', 'match_snippet', 'matched_text', 'summary', 'text', 'body', 'Snippet', 'Excerpt',
    ]);
    const idVal = pickFirstField(rec, [
      'id', 'message_id', 'msg_id', 'uid', 'eml_id', 'mail_id', 'thread_id', 'doc_id', 'ID', 'Message-ID',
    ]);
    const rawDate = rawDateVal === undefined ? '' : String(rawDateVal).trim();
    const date = formatEmailDate(rawDate);
    const sender = formatEmailSender(senderVal);
    const subject = subjectVal === undefined ? '' : String(subjectVal).replace(/\s+/g, ' ').trim();
    const snip = cleanEmailSnippet(snippetVal, 220);
    const id = idVal === undefined ? '' : String(idVal).trim();
    const mailbox = String(pickFirstField(rec, ['mailbox', 'folder', 'account']) || '').trim();
    const rawScore = pickFirstField(rec, ['score', 'similarity', 'rank']);
    const scoreNum = rawScore !== undefined && Number.isFinite(Number(rawScore)) ? Number(rawScore) : null;

    let fieldCount = 0;
    if (date) fieldCount++;
    if (sender) fieldCount++;
    if (subject) fieldCount++;
    if (snip.display) fieldCount++;
    if (id) fieldCount++;

    const hasEmailKey = Boolean(
      rec.subject !== undefined || rec.Subject !== undefined
      || rec.from !== undefined || rec.From !== undefined
      || rec.sender !== undefined || rec.Sender !== undefined
      || rec.from_addr !== undefined || rec.from_address !== undefined
      || rec.message_id !== undefined || rec.msg_id !== undefined || rec.eml_id !== undefined
      || rec.snippet !== undefined || rec.excerpt !== undefined || rec.body_snippet !== undefined
      || rec.mailbox !== undefined
    );

    return {
      date,
      rawDate,
      sender,
      subject,
      snippet: snip.display,
      fullSnippet: snip.full,
      id,
      mailbox,
      score: scoreNum,
      fieldCount,
      hasEmailKey,
    };
  }

  function parseEmailResultsFromText(text) {
    const src = String(text || '').replace(/\r\n/g, '\n').trim();
    if (!src) return null;

    let query = '';
    let declaredTotal = null;
    const headerMatch = src.match(/^(?:found|showing)\s+(\d+)\s+(?:matches|results|messages|emails)(?:\s+for\s+["'`]([^"'`\n]+)["'`])?/i);
    if (headerMatch) {
      declaredTotal = Number(headerMatch[1]);
      if (headerMatch[2]) query = headerMatch[2].trim();
    }

    const lines = src.split('\n');

    // Strategy 1: JSONL / NDJSON lines
    const nonEmptyLines = lines.map(l => l.trim()).filter(Boolean);
    if (nonEmptyLines.length > 0 && nonEmptyLines.every(l => l.startsWith('{') && l.endsWith('}'))) {
      const jsonItems = [];
      let allJson = true;
      for (const l of nonEmptyLines.slice(0, 100)) {
        try {
          const obj = JSON.parse(l);
          const norm = normalizeEmailRecord(obj);
          if (norm && (norm.fieldCount >= 2 || norm.hasEmailKey)) jsonItems.push(norm);
        } catch (_) {
          allJson = false;
          break;
        }
      }
      if (allJson && jsonItems.length > 0) {
        return {
          items: jsonItems,
          total: declaredTotal !== null ? declaredTotal : jsonItems.length,
          query,
          sourceFormat: 'json',
        };
      }
    }

    // Strategy 2: Markdown table (| Date | From | Subject | Snippet | ID |)
    for (let i = 0; i < lines.length - 1; i++) {
      const hLine = lines[i].trim();
      const sepLine = lines[i + 1].trim();
      if (!hLine.includes('|') || !/^\|?[\s:-]+\|[\s|:-]*$/.test(sepLine)) continue;
      const splitPipe = (ln) => ln.replace(/^\|/, '').replace(/\|$/, '').split('|').map(c => c.trim());
      const headers = splitPipe(hLine).map(h => h.toLowerCase().replace(/[^a-z0-9]+/g, '_'));
      const looksEmailHeader = headers.some(h => ['from', 'sender', 'subject', 'snippet', 'message_id'].includes(h));
      if (!looksEmailHeader) continue;
      const tableItems = [];
      for (let j = i + 2; j < lines.length && tableItems.length < 100; j++) {
        const rowLine = lines[j].trim();
        if (!rowLine || !rowLine.includes('|')) break;
        const cells = splitPipe(rowLine);
        const obj = {};
        for (let c = 0; c < headers.length; c++) {
          if (headers[c]) obj[headers[c]] = cells[c] || '';
        }
        const norm = normalizeEmailRecord(obj);
        if (norm && norm.fieldCount >= 2) tableItems.push(norm);
      }
      if (tableItems.length > 0) {
        return {
          items: tableItems,
          total: declaredTotal !== null ? declaredTotal : tableItems.length,
          query,
          sourceFormat: 'text',
        };
      }
    }

    // Strategy 2b: eparse box-drawing pipe rows ("│", U+2502):
    //   5-col email_search: "0.16667  │  meaning  │  2026-12-05  │  sender  │  subject"
    //   4-col email_new:    "2026-12-27  │  INBOX  │  sender  │  subject"
    // followed by indented continuation lines ("      message://...", "      links: ...").
    const eparseItems = [];
    const topHdr = src.match(/^Top\s+(\d+)\s+for:\s*(.+)$/im);
    if (topHdr) {
      if (declaredTotal === null) declaredTotal = Number(topHdr[1]);
      if (!query) query = topHdr[2].trim();
    }
    let curEparse = null;
    for (const rawLine of lines) {
      const trimmed = rawLine.trim();
      if (!trimmed || /^[─-]{4,}$/.test(trimmed)) continue;
      if (rawLine.includes('│')) {
        const parts = rawLine.split('│').map(p => p.trim());
        if (parts.length >= 5 && /^\d+(?:\.\d+)?$/.test(parts[0]) && /^\d{4}-\d{2}-\d{2}/.test(parts[2])) {
          if (curEparse) eparseItems.push(curEparse);
          curEparse = {
            score: Number(parts[0]),
            mailbox: parts[1],
            date: parts[2],
            sender: parts[3],
            subject: parts.slice(4).join(' │ '),
            snippetParts: [],
            id: '',
          };
          continue;
        }
        if (parts.length >= 4 && /^\d{4}-\d{2}-\d{2}/.test(parts[0])) {
          if (curEparse) eparseItems.push(curEparse);
          curEparse = {
            date: parts[0],
            mailbox: parts[1],
            sender: parts[2],
            subject: parts.slice(3).join(' │ '),
            snippetParts: [],
            id: '',
          };
          continue;
        }
      }
      if (curEparse && /^\s{2,}/.test(rawLine)) {
        if (/^message:\/\//i.test(trimmed)) {
          let decoded = trimmed;
          try { decoded = decodeURIComponent(trimmed); } catch (_) {}
          curEparse.id = decoded.replace(/^message:\/\/<?/i, '').replace(/>$/, '');
        } else {
          curEparse.snippetParts.push(trimmed);
        }
      }
    }
    if (curEparse) eparseItems.push(curEparse);
    if (eparseItems.length > 0) {
      const normalized = [];
      for (const item of eparseItems.slice(0, 100)) {
        const norm = normalizeEmailRecord({
          date: item.date,
          sender: item.sender,
          subject: item.subject,
          snippet: item.snippetParts.join(' · '),
          id: item.id,
          mailbox: item.mailbox,
          score: item.score,
        });
        if (norm) normalized.push(norm);
      }
      if (normalized.length > 0) {
        return {
          items: normalized,
          total: declaredTotal !== null ? Math.max(declaredTotal, normalized.length) : normalized.length,
          query,
          sourceFormat: 'text',
        };
      }
    }

    // Strategy 3: Key-value blocks (From: / Date: / Subject: / Snippet: / ID:)
    const blocks = [];
    let currentBlock = [];
    for (const rawLine of lines) {
      const trimmed = rawLine.trim();
      if (!trimmed || /^-{3,}$/.test(trimmed)) {
        if (currentBlock.length > 0) {
          blocks.push(currentBlock);
          currentBlock = [];
        }
        continue;
      }
      if (/^(?:\d+[.)]|\[#?\d+\])\s+/.test(trimmed) && currentBlock.length > 0) {
        blocks.push(currentBlock);
        currentBlock = [rawLine];
        continue;
      }
      currentBlock.push(rawLine);
    }
    if (currentBlock.length > 0) blocks.push(currentBlock);

    const parsedBlocks = [];
    for (const blk of blocks) {
      const rec = {};
      const snippetParts = [];
      let lastKey = '';
      for (let li = 0; li < blk.length; li++) {
        const rawLine = blk[li];
        const trimmed = rawLine.trim();
        if (li === 0 && /^(?:found|showing)\s+\d+/i.test(trimmed)) continue;

        const kvMatch = trimmed.match(/^(?:[-*•]\s*)?(date|sent|received|from|sender|subject|snippet|excerpt|preview|summary|id|message[-_ ]?id|uid|mailbox|score)\s*:\s*(.*)$/i);
        if (kvMatch) {
          const k = kvMatch[1].toLowerCase().replace(/[\s-]+/g, '_');
          const v = kvMatch[2].trim();
          lastKey = k;
          if (k === 'sent' || k === 'received') rec.date = rec.date || v;
          else if (k === 'from' || k === 'sender') rec.sender = rec.sender || v;
          else if (k === 'snippet' || k === 'excerpt' || k === 'preview' || k === 'summary') {
            if (v) snippetParts.push(v);
          } else if (k === 'id' || k === 'message_id' || k === 'uid') rec.id = rec.id || v;
          else rec[k] = rec[k] || v;
          continue;
        }

        // Numbered / bracketed compact header line:
        // e.g. "1. [2026-12-20] Alice <a@b.com> — Subject text (id: msg-123)"
        // or   "[1] 2026-12-20 | Alice <a@b.com> | Subject text | id=msg-123"
        const numStrip = trimmed.replace(/^(?:\d+[.)]|\[#?\d+\])\s+/, '');
        if (li === 0 && numStrip !== trimmed) {
          let rest = numStrip;
          const idTail = rest.match(/(?:\(|\[|\|\s*)(?:id|msg_id|message_id)\s*[:=]\s*([^)\]|]+)[)\]]?\s*$/i);
          if (idTail) {
            rec.id = rec.id || idTail[1].trim();
            rest = rest.slice(0, idTail.index).trim().replace(/[|·—–-]+$/, '').trim();
          }
          const pipeParts = rest.split(/\s*\|\s*/).filter(Boolean);
          if (pipeParts.length >= 3) {
            rec.date = rec.date || pipeParts[0];
            rec.sender = rec.sender || pipeParts[1];
            rec.subject = rec.subject || pipeParts[2];
            if (pipeParts[3]) snippetParts.push(pipeParts.slice(3).join(' | '));
            continue;
          }
          const bracketDate = rest.match(/^\[(\d{4}-\d{2}-\d{2}(?:[T ]\d{2}:\d{2}(?::\d{2})?Z?)?)\]\s*(.*)$/);
          const bareDate = !bracketDate ? rest.match(/^(\d{4}-\d{2}-\d{2}(?:[T ]\d{2}:\d{2}(?::\d{2})?Z?)?)\s+(.*)$/) : null;
          if (bracketDate || bareDate) {
            const m = bracketDate || bareDate;
            rec.date = rec.date || m[1];
            const afterDate = m[2].trim();
            const dashParts = afterDate.split(/\s+[—–-]\s+/);
            if (dashParts.length >= 2) {
              rec.sender = rec.sender || dashParts[0].trim();
              rec.subject = rec.subject || dashParts.slice(1).join(' — ').trim();
            } else {
              rec.subject = rec.subject || afterDate;
            }
            continue;
          }
          if (!rec.subject) {
            rec.subject = rest;
            continue;
          }
        }

        if (lastKey === 'snippet' || lastKey === 'excerpt' || lastKey === 'preview' || /^\s{2,}/.test(rawLine) || trimmed.startsWith('>')) {
          snippetParts.push(trimmed.replace(/^>\s*/, ''));
        }
      }
      if (snippetParts.length > 0 && !rec.snippet) {
        rec.snippet = snippetParts.join(' ');
      }
      const norm = normalizeEmailRecord(rec);
      if (norm && norm.fieldCount >= 2 && (norm.subject || norm.sender || norm.id)) {
        parsedBlocks.push(norm);
      }
    }

    if (parsedBlocks.length > 0) {
      return {
        items: parsedBlocks.slice(0, 100),
        total: declaredTotal !== null ? declaredTotal : parsedBlocks.length,
        query,
        sourceFormat: 'text',
      };
    }
    return null;
  }

  function extractEmailSearchResults(raw, options) {
    const opts = (options && typeof options === 'object') ? options : {};
    const unwrapped = unwrapConnectorEnvelope(raw);
    let payload = unwrapped.payload;
    let fallbackText = unwrapped.text;
    const tool = String((unwrapped.envelope && unwrapped.envelope.tool) || opts.tool || '').trim();

    // Unwrap MCP tools/call result shape (structuredContent or content: [{type: "text", text}])
    if (payload && typeof payload === 'object' && !Array.isArray(payload)) {
      if (payload.structuredContent && typeof payload.structuredContent === 'object') {
        payload = payload.structuredContent;
      } else if (Array.isArray(payload.content) && payload.content.length > 0) {
        const texts = payload.content
          .filter(c => c && c.type === 'text' && typeof c.text === 'string')
          .map(c => c.text);
        if (texts.length > 0) {
          const joined = texts.join('\n\n').trim();
          fallbackText = joined;
          if (joined && (joined[0] === '{' || joined[0] === '[' || joined[0] === '"')) {
            try {
              let inner = JSON.parse(joined);
              if (typeof inner === 'string') {
                fallbackText = inner;
                const s2 = inner.trim();
                if (s2 && (s2[0] === '{' || s2[0] === '[')) {
                  try { inner = JSON.parse(s2); } catch (_) {}
                }
              }
              if (inner && typeof inner === 'object') {
                payload = inner;
              } else {
                payload = null;
              }
            } catch (_) {
              payload = null;
            }
          } else {
            payload = null;
          }
        }
      }
    }

    if (payload && typeof payload === 'object') {
      let arr = null;
      let containerKey = '';
      if (Array.isArray(payload)) {
        arr = payload;
      } else {
        for (const k of ['results', 'messages', 'emails', 'matches', 'hits', 'items', 'rows', 'records', 'threads']) {
          if (Array.isArray(payload[k])) {
            arr = payload[k];
            containerKey = k;
            break;
          }
        }
      }

      if (arr !== null) {
        const query = !Array.isArray(payload) ? String(payload.query || payload.expr || payload.filter || '').trim() : '';
        const rawTotal = !Array.isArray(payload) ? pickFirstField(payload, ['total', 'total_count', 'total_matches', 'count']) : undefined;
        const totalNum = rawTotal !== undefined && Number.isFinite(Number(rawTotal)) ? Number(rawTotal) : arr.length;

        if (arr.length === 0) {
          const isEmailListTool = tool === 'email_search' || tool === 'email_query' || tool === 'email_new' || tool === 'email_search_attachments' || tool === 'email_github';
          const isEmailContainer = containerKey === 'messages' || containerKey === 'emails' || containerKey === 'results' || containerKey === 'matches' || containerKey === 'hits';
          if (isEmailListTool || isEmailContainer) {
            return { items: [], total: 0, query, tool, sourceFormat: 'json' };
          }
          return null;
        }

        const normalized = [];
        for (const item of arr.slice(0, 100)) {
          const norm = normalizeEmailRecord(item);
          if (norm) normalized.push(norm);
        }
        if (normalized.length > 0 && normalized.some(r => r.fieldCount >= 2 || r.hasEmailKey)) {
          return {
            items: normalized,
            total: Math.max(totalNum, normalized.length),
            query,
            tool,
            sourceFormat: 'json',
          };
        }
      }
    }

    if (fallbackText) {
      const fromText = parseEmailResultsFromText(fallbackText);
      if (fromText) {
        fromText.tool = tool;
        return fromText;
      }
    }
    return null;
  }

  function extractTabularRows(raw) {
    const unwrapped = unwrapConnectorEnvelope(raw);
    let parsed = unwrapped.payload;
    if (!parsed || typeof parsed !== 'object') return null;

    // Unwrap MCP content: [{type: "text", text: "..."}] when text is JSON
    if (parsed && typeof parsed === 'object' && Array.isArray(parsed.content) && parsed.content.length > 0) {
      const firstText = parsed.content.find(c => c && c.type === 'text' && typeof c.text === 'string');
      if (firstText) {
        const inner = firstText.text.trim();
        if (inner && (inner[0] === '{' || inner[0] === '[')) {
          try {
            parsed = JSON.parse(inner);
          } catch (_) {}
        }
      }
    }

    let arr = null;
    if (Array.isArray(parsed)) {
      arr = parsed;
    } else if (parsed && typeof parsed === 'object') {
      for (const k of ['rows', 'issues', 'hits', 'buckets', 'objects', 'items', 'results', 'messages', 'emails', 'matches', 'records', 'events']) {
        if (Array.isArray(parsed[k])) {
          arr = parsed[k];
          break;
        }
      }
    }
    if (!arr || arr.length === 0) return null;
    if (!arr.every(item => item && typeof item === 'object' && !Array.isArray(item))) {
      return null;
    }
    const cols = [];
    const seen = new Set();
    for (const row of arr.slice(0, 50)) {
      for (const k of Object.keys(row)) {
        if (!seen.has(k)) {
          seen.add(k);
          cols.push(k);
        }
      }
    }
    if (cols.length === 0) return null;
    return { columns: cols.slice(0, 12), rows: arr.slice(0, 100) };
  }

  function formatCell(val) {
    if (val === null || val === undefined) return '';
    if (typeof val === 'object') {
      try {
        const s = JSON.stringify(val);
        return s.length > 80 ? s.slice(0, 79) + '…' : s;
      } catch (_) {
        return String(val);
      }
    }
    return String(val);
  }

  const SAFE_IMAGE_MIMES = Object.freeze(['image/png', 'image/jpeg', 'image/webp']);
  const BASE64_DATA_RE = /^[A-Za-z0-9+/=\s]+$/;

  function extractMCPImages(raw) {
    const unwrapped = unwrapConnectorEnvelope(raw);
    const parsed = unwrapped.payload;
    if (!parsed || typeof parsed !== 'object' || !Array.isArray(parsed.content)) return [];
    const out = [];
    for (const item of parsed.content) {
      if (!item || typeof item !== 'object' || item.type !== 'image') continue;
      const mime = String(item.mimeType || item.mime_type || '').trim().toLowerCase();
      const data = String(item.data || '').trim();
      if (!SAFE_IMAGE_MIMES.includes(mime)) continue;
      if (!data || data.length > 8 * 1024 * 1024 || !BASE64_DATA_RE.test(data)) continue;
      out.push({ mimeType: mime, data: data.replace(/\s+/g, '') });
    }
    return out;
  }

  function mcpwUnhex(s) {
    const clean = String(s || '').trim();
    if (!clean || clean.length % 2 !== 0) return new Uint8Array(0);
    const out = new Uint8Array(clean.length / 2);
    for (let i = 0; i < out.length; i++) {
      out[i] = parseInt(clean.slice(i * 2, i * 2 + 2), 16);
    }
    return out;
  }

  function mcpwUnb64u(s) {
    const str = String(s || '').replace(/-/g, '+').replace(/_/g, '/');
    const pad = str.length % 4 === 0 ? '' : '='.repeat(4 - (str.length % 4));
    const bin = typeof atob === 'function'
      ? atob(str + pad)
      : Buffer.from(str + pad, 'base64').toString('binary');
    const out = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
    return out;
  }

  function mcpwB64u(buf) {
    const bytes = buf instanceof Uint8Array ? buf : new Uint8Array(buf);
    if (typeof btoa === 'function') {
      let bin = '';
      for (let i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i]);
      return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
    }
    return Buffer.from(bytes).toString('base64').replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
  }

  async function signApprovalAssertionWithPasskey(prep, win) {
    const w = win || globalThis;
    const groups = Array.isArray(prep && prep.passkeys) ? prep.passkeys : [];
    const curOrigin = (w.location && w.location.origin) ? w.location.origin : '';
    const group = groups.find(g => g && g.origin === curOrigin) || null;
    if (!group && groups.length > 0) {
      throw new Error('Your Passkey is enrolled for ' + groups[0].origin + '. Open World there to approve.');
    }
    if (!group || !Array.isArray(group.allow) || group.allow.length === 0) {
      throw new Error('No Passkey enrolled for ' + (curOrigin || 'this origin'));
    }
    if (!w.navigator || !w.navigator.credentials || typeof w.navigator.credentials.get !== 'function') {
      throw new Error('WebAuthn Passkey API is unavailable in this browser');
    }
    const subtle = (w.crypto && w.crypto.subtle) ? w.crypto.subtle : (globalThis.crypto && globalThis.crypto.subtle);
    if (!subtle || typeof subtle.digest !== 'function') {
      throw new Error('WebCrypto SHA-256 is unavailable in this browser');
    }
    const digestBytes = mcpwUnhex(prep.digest);
    const challengeBytes = mcpwUnhex(prep.challenge);
    if (digestBytes.length !== 32 || challengeBytes.length !== 32) {
      throw new Error('Invalid Passkey challenge payload from daemon');
    }
    const msg = new Uint8Array(90);
    msg.set(new TextEncoder().encode('world-approval/v1'), 0);
    msg.set(digestBytes, 18);
    msg.set(challengeBytes, 50);
    new DataView(msg.buffer).setBigUint64(82, BigInt(prep.expires_at));
    const hash = new Uint8Array(await subtle.digest('SHA-256', msg));
    const rpId = group.rp || (w.location && w.location.hostname) || 'localhost';
    const cred = await w.navigator.credentials.get({
      publicKey: {
        challenge: hash,
        rpId,
        allowCredentials: group.allow.map(a => ({ type: 'public-key', id: mcpwUnb64u(a) })),
        userVerification: 'required',
        timeout: 120000,
      },
    });
    if (!cred || !cred.response) {
      throw new Error('Passkey approval cancelled');
    }
    return {
      id: cred.id,
      rawId: mcpwB64u(cred.rawId),
      type: cred.type || 'public-key',
      response: {
        clientDataJSON: mcpwB64u(cred.response.clientDataJSON),
        authenticatorData: mcpwB64u(cred.response.authenticatorData),
        signature: mcpwB64u(cred.response.signature),
        userHandle: cred.response.userHandle ? mcpwB64u(cred.response.userHandle) : null,
      },
    };
  }

  function safeBrowserNavigationHref(rawHref, baseUrl) {
    const raw = String(rawHref || '').trim();
    if (!raw || raw.startsWith('#')) return '';
    try {
      const resolved = baseUrl ? new URL(raw, baseUrl) : new URL(raw);
      const scheme = resolved.protocol.toLowerCase();
      const host = resolved.hostname.toLowerCase();
      if (scheme === 'https:') return resolved.toString();
      if (scheme === 'http:' && (host === 'localhost' || host === '127.0.0.1')) {
        return resolved.toString();
      }
      return '';
    } catch (_) {
      return '';
    }
  }

  const A11Y_CONTROL_ROLES = Object.freeze([
    'button', 'textbox', 'searchbox', 'combobox', 'checkbox', 'radio', 'switch', 'slider', 'menuitem', 'tab', 'option',
  ]);

  function a11yRoleCategory(role) {
    const r = String(role || '').trim().toLowerCase();
    if (r === 'link') return 'link';
    if (r === 'heading') return 'heading';
    if (A11Y_CONTROL_ROLES.includes(r)) return 'control';
    return 'other';
  }

  function parseAccessibilitySnapshot(text, fallbackUrl) {
    const rawText = String(text || '').replace(/\r\n/g, '\n');
    let pageUrl = String(fallbackUrl || '').trim();
    let pageTitle = '';

    const urlMatch = rawText.match(/^-?\s*Page URL:\s*(.+)$/im);
    if (urlMatch && urlMatch[1]) {
      const u = urlMatch[1].trim();
      if (u) pageUrl = u;
    }
    const titleMatch = rawText.match(/^-?\s*Page Title:\s*(.+)$/im);
    if (titleMatch && titleMatch[1]) {
      pageTitle = titleMatch[1].trim();
    }

    let yamlBody = rawText;
    const fenceMatch = rawText.match(/```(?:yaml|yml)?\n([\s\S]*?)```/i);
    if (fenceMatch && fenceMatch[1]) {
      yamlBody = fenceMatch[1];
    }

    const roots = [];
    const stack = [];
    let seq = 0;
    const stats = { nodes: 0, links: 0, headings: 0, controls: 0 };

    const lines = yamlBody.split('\n');
    for (const line of lines) {
      const m = line.match(/^(\s*)-\s+(.*)$/);
      if (!m) continue;
      const indent = m[1].length;
      const body = m[2].trim();
      if (!body) continue;

      if (/^Page (URL|Title):/i.test(body)) continue;

      // Attach /url metadata to parent node in stack
      const hrefMeta = body.match(/^\/url:\s*(.+)$/);
      if (hrefMeta) {
        while (stack.length > 0 && stack[stack.length - 1].indent >= indent) {
          stack.pop();
        }
        const parent = stack.length > 0 ? stack[stack.length - 1].node : null;
        if (parent) {
          const cleanHref = hrefMeta[1].trim().replace(/^["']|["']$/g, '');
          parent.rawHref = cleanHref;
          parent.href = safeBrowserNavigationHref(cleanHref, pageUrl);
        }
        continue;
      }

      if (/^\/[a-zA-Z0-9_-]+:/.test(body)) {
        continue;
      }

      let rest = body.endsWith(':') ? body.slice(0, -1).trim() : body;
      let ref = '';
      const refMatch = rest.match(/\[ref=([^\]]+)\]/);
      if (refMatch) {
        ref = refMatch[1].trim();
        rest = rest.replace(refMatch[0], '').trim();
      }

      const attrs = [];
      rest = rest.replace(/\[([^\]]+)\]/g, (_, a) => {
        const clean = String(a || '').trim();
        if (clean) attrs.push(clean);
        return '';
      }).trim();

      let role = '';
      let name = '';
      const roleQuoted = rest.match(/^([a-zA-Z][a-zA-Z0-9_-]*)\s+"((?:\\.|[^"\\])*)"(.*)$/);
      if (roleQuoted) {
        role = roleQuoted[1].toLowerCase();
        name = roleQuoted[2].replace(/\\"/g, '"').trim();
        const trailing = roleQuoted[3].replace(/^:\s*/, '').trim();
        if (trailing && !name) name = trailing;
      } else {
        const roleColon = rest.match(/^([a-zA-Z][a-zA-Z0-9_-]*)\s*:\s*(.*)$/);
        if (roleColon) {
          role = roleColon[1].toLowerCase();
          name = roleColon[2].replace(/^["']|["']$/g, '').trim();
        } else {
          const roleOnly = rest.match(/^([a-zA-Z][a-zA-Z0-9_-]*)(?:\s+(.*))?$/);
          if (roleOnly) {
            role = roleOnly[1].toLowerCase();
            name = String(roleOnly[2] || '').replace(/^["']|["']$/g, '').trim();
          } else {
            role = 'text';
            name = rest;
          }
        }
      }

      const node = {
        id: 'a11y-' + (++seq),
        role,
        name,
        ref,
        attrs,
        href: '',
        rawHref: '',
        children: [],
      };
      stats.nodes++;
      const cat = a11yRoleCategory(role);
      if (cat === 'link') stats.links++;
      else if (cat === 'heading') stats.headings++;
      else if (cat === 'control') stats.controls++;

      while (stack.length > 0 && stack[stack.length - 1].indent >= indent) {
        stack.pop();
      }
      if (stack.length > 0) {
        stack[stack.length - 1].node.children.push(node);
      } else {
        roots.push(node);
      }
      stack.push({ indent, node });
    }

    return {
      url: pageUrl,
      title: pageTitle,
      rawText: yamlBody.trim() || rawText.trim(),
      roots,
      stats,
    };
  }

  function extractBrowserCaptureData(raw, meta) {
    const m = (meta && typeof meta === 'object') ? meta : {};
    const unwrapped = unwrapConnectorEnvelope(raw);
    const parsed = unwrapped.payload;
    const images = extractMCPImages(raw);
    const inlineBlobShot = safeInlineBlobHref(m.screenshotUrl || '');
    const visualSources = images.map(img => ({
      src: `data:${img.mimeType};base64,${img.data}`,
      mimeType: img.mimeType,
    }));
    if (visualSources.length === 0 && inlineBlobShot) {
      visualSources.push({ src: inlineBlobShot, mimeType: 'image/png' });
    }

    let payloadUrl = String(m.url || '').trim();
    let snapshotText = '';
    let screenshotError = '';

    if (parsed && typeof parsed === 'object') {
      if (typeof parsed.url === 'string' && parsed.url.trim()) {
        payloadUrl = parsed.url.trim();
      }
      if (typeof parsed.screenshot_error === 'string' && parsed.screenshot_error.trim()) {
        screenshotError = parsed.screenshot_error.trim();
      }
      if (Array.isArray(parsed.content)) {
        const texts = parsed.content
          .filter(c => c && c.type === 'text' && typeof c.text === 'string')
          .map(c => c.text.trim())
          .filter(Boolean);
        if (texts.length > 0) {
          snapshotText = texts.join('\n\n');
        }
      }
      if (!snapshotText && parsed.snapshot) {
        if (typeof parsed.snapshot === 'string') {
          snapshotText = parsed.snapshot;
        } else if (typeof parsed.snapshot === 'object' && Array.isArray(parsed.snapshot.content)) {
          snapshotText = parsed.snapshot.content
            .filter(c => c && c.type === 'text' && typeof c.text === 'string')
            .map(c => c.text.trim())
            .filter(Boolean)
            .join('\n\n');
        } else {
          try { snapshotText = JSON.stringify(parsed.snapshot, null, 2); } catch (_) {}
        }
      }
    }
    if (!snapshotText) {
      snapshotText = formatPrettyOutput(raw);
    }

    const a11y = parseAccessibilitySnapshot(snapshotText, payloadUrl);
    return {
      url: a11y.url || payloadUrl,
      title: a11y.title || '',
      images: visualSources,
      screenshotError,
      snapshotText: a11y.rawText || snapshotText,
      roots: a11y.roots,
      stats: a11y.stats,
    };
  }

  function filterA11yTree(nodes, query, roleFilter) {
    const q = String(query || '').trim().toLowerCase();
    const rf = String(roleFilter || 'all').trim().toLowerCase();
    const out = [];
    for (const node of (nodes || [])) {
      const filteredChildren = filterA11yTree(node.children, q, rf);
      const hay = `${node.role} ${node.name} ${node.ref} ${node.href} ${(node.attrs || []).join(' ')}`.toLowerCase();
      const queryMatch = !q || hay.includes(q);
      const roleMatch = rf === 'all' || a11yRoleCategory(node.role) === rf;
      const selfMatch = queryMatch && roleMatch;
      if (selfMatch || filteredChildren.length > 0) {
        out.push({
          ...node,
          _matched: selfMatch,
          children: filteredChildren,
        });
      }
    }
    return out;
  }

  function renderBrowserCaptureToDOM(container, data, doc, opts) {
    if (!container || !data || !doc) return;
    const options = (opts && typeof opts === 'object') ? opts : {};
    const el = (tag, cls, text) => {
      const n = doc.createElement(tag);
      if (cls) n.className = cls;
      if (text !== undefined && text !== null) n.textContent = String(text);
      return n;
    };

    const stage = el('div', 'mcpw-browser-stage');

    // Page header bar
    const pageBar = el('div', 'mcpw-browser-pagebar');
    const ident = el('div', 'mcpw-browser-page-ident');
    ident.appendChild(el('strong', 'mcpw-browser-page-title', data.title || data.url || 'Captured Page'));
    if (data.url) {
      ident.appendChild(el('span', 'mcpw-browser-page-url', data.url));
    }
    const statsBar = el('div', 'mcpw-browser-page-stats');
    if (data.images && data.images.length > 0) {
      statsBar.appendChild(el('span', 'mcpw-docs-meta-pill', `${data.images.length} screenshot`));
    }
    if (data.stats && data.stats.nodes > 0) {
      statsBar.appendChild(el('span', 'mcpw-docs-meta-pill', `${data.stats.nodes} nodes`));
      if (data.stats.links > 0) statsBar.appendChild(el('span', 'mcpw-docs-meta-pill', `${data.stats.links} links`));
      if (data.stats.headings > 0) statsBar.appendChild(el('span', 'mcpw-docs-meta-pill', `${data.stats.headings} headings`));
    }
    const capturedOutputs = Array.isArray(opts && opts.capturedOutputs) ? opts.capturedOutputs : [];
    for (const art of capturedOutputs) {
      if (!art || !art.name) continue;
      const href = safeBlobHref(art.download_url || '');
      if (!href) continue;
      const link = doc.createElement('a');
      link.className = 'mcpw-docs-meta-pill';
      link.setAttribute('href', href);
      link.setAttribute('download', String(art.name));
      link.setAttribute('data-browser-artifact', String(art.name));
      link.textContent = `↓ ${art.name}`;
      if (art.sha256) {
        const bytesNum = Number(art.bytes) || 0;
        const sizeLabel = bytesNum >= 1048576
          ? `${(bytesNum / 1048576).toFixed(1)} MiB`
          : bytesNum >= 1024
            ? `${(bytesNum / 1024).toFixed(1)} KiB`
            : `${bytesNum} B`;
        link.title = `${art.name} (${sizeLabel} · sha256:${String(art.sha256).slice(0, 12)})`;
      }
      statsBar.appendChild(link);
    }
    pageBar.appendChild(ident);
    pageBar.appendChild(statsBar);
    stage.appendChild(pageBar);

    const hasImages = Array.isArray(data.images) && data.images.length > 0;
    const split = el('div', 'mcpw-browser-split' + (hasImages ? '' : ' is-single'));

    // Left pane: Viewport Screenshot
    if (hasImages) {
      const vp = el('section', 'mcpw-browser-viewport');
      const vpHead = el('div', 'mcpw-browser-pane-head');
      vpHead.appendChild(el('span', 'mcpw-browser-pane-label', 'Viewport Screenshot'));
      const zoomBtn = el('button', 'mcpw-ghost-btn', 'Actual size');
      zoomBtn.type = 'button';
      const shotWrap = el('div', 'mcpw-browser-shot-wrap');
      let zoomed = false;
      zoomBtn.addEventListener('click', () => {
        zoomed = !zoomed;
        shotWrap.className = 'mcpw-browser-shot-wrap' + (zoomed ? ' is-zoomed' : '');
        zoomBtn.textContent = zoomed ? 'Fit width' : 'Actual size';
      });
      vpHead.appendChild(zoomBtn);
      vp.appendChild(vpHead);

      for (const imgObj of data.images) {
        const img = doc.createElement('img');
        img.className = 'mcpw-browser-shot';
        img.setAttribute('src', imgObj.src);
        img.setAttribute('alt', data.title ? `Screenshot of ${data.title}` : 'Confined browser screenshot');
        shotWrap.appendChild(img);
      }
      vp.appendChild(shotWrap);
      split.appendChild(vp);
    }

    // Right pane: Interactive Accessibility Snapshot
    const a11yPane = el('section', 'mcpw-browser-a11y');
    const a11yHead = el('div', 'mcpw-browser-pane-head');
    a11yHead.appendChild(el('span', 'mcpw-browser-pane-label', 'Interactive Accessibility Snapshot'));
    const rawToggleBtn = el('button', 'mcpw-ghost-btn', 'Raw YAML');
    rawToggleBtn.type = 'button';
    a11yHead.appendChild(rawToggleBtn);
    a11yPane.appendChild(a11yHead);

    if (data.screenshotError && !hasImages) {
      const warn = el('p', 'mcpw-browser-allow-status is-error', 'Screenshot unavailable: ' + data.screenshotError);
      warn.className = 'mcpw-browser-allow-status is-error';
      a11yPane.appendChild(warn);
    }

    const hasTree = Array.isArray(data.roots) && data.roots.length > 0;
    let showRaw = !hasTree;
    let queryText = '';
    let activeRole = 'all';

    const toolbar = el('div', 'mcpw-a11y-toolbar');
    toolbar.hidden = !hasTree;
    const filterInput = el('input', 'mcpw-a11y-filter');
    filterInput.type = 'search';
    filterInput.id = 'mcpw-a11y-filter';
    filterInput.placeholder = 'Filter accessibility tree (role, label, ref, url)…';
    toolbar.appendChild(filterInput);

    const pillsWrap = el('div', 'mcpw-a11y-pills');
    const roleButtons = [];
    const roleSpecs = [
      { id: 'all', label: 'All' },
      { id: 'link', label: 'Links' },
      { id: 'heading', label: 'Headings' },
      { id: 'control', label: 'Controls' },
    ];
    for (const rs of roleSpecs) {
      const btn = el('button', 'mcpw-a11y-pill' + (rs.id === 'all' ? ' is-active' : ''), rs.label);
      btn.type = 'button';
      btn.setAttribute('data-role-filter', rs.id);
      btn.addEventListener('click', () => {
        activeRole = rs.id;
        for (const rb of roleButtons) {
          rb.className = 'mcpw-a11y-pill' + (rb.getAttribute('data-role-filter') === activeRole ? ' is-active' : '');
        }
        renderTreeBody();
      });
      roleButtons.push(btn);
      pillsWrap.appendChild(btn);
    }
    toolbar.appendChild(pillsWrap);
    a11yPane.appendChild(toolbar);

    const bodySlot = el('div', 'mcpw-a11y-tree');
    bodySlot.id = 'mcpw-a11y-tree';
    a11yPane.appendChild(bodySlot);

    const buildRowContent = (rowEl, node) => {
      const cat = a11yRoleCategory(node.role);
      const roleCls = cat === 'other' ? 'mcpw-a11y-role' : `mcpw-a11y-role is-${cat}`;
      rowEl.appendChild(el('span', roleCls, node.role || 'node'));
      if (node.name) {
        rowEl.appendChild(el('span', 'mcpw-a11y-name', node.name));
      } else if (node.attrs && node.attrs.length > 0) {
        rowEl.appendChild(el('span', 'mcpw-a11y-name', node.attrs.join(', ')));
      }
      if (node.ref) {
        const refBtn = el('button', 'mcpw-a11y-ref', node.ref);
        refBtn.type = 'button';
        refBtn.title = 'Copy accessibility ref ' + node.ref;
        refBtn.addEventListener('click', (ev) => {
          if (ev && typeof ev.stopPropagation === 'function') ev.stopPropagation();
          if (ev && typeof ev.preventDefault === 'function') ev.preventDefault();
          if (options.onCopyRef) options.onCopyRef(node.ref);
        });
        rowEl.appendChild(refBtn);
      }
      if (node.href) {
        const navBtn = el('button', 'mcpw-a11y-nav-btn', 'Open →');
        navBtn.type = 'button';
        navBtn.title = 'Navigate Confined Browser to ' + node.href;
        navBtn.setAttribute('data-nav-href', node.href);
        navBtn.addEventListener('click', (ev) => {
          if (ev && typeof ev.stopPropagation === 'function') ev.stopPropagation();
          if (ev && typeof ev.preventDefault === 'function') ev.preventDefault();
          if (options.onNavigate) options.onNavigate(node.href);
        });
        rowEl.appendChild(navBtn);
      }
    };

    const renderNodeList = (parent, list, depth) => {
      for (const node of list) {
        if (node.children && node.children.length > 0) {
          const det = el('details', 'mcpw-a11y-branch');
          if (depth < 2 || queryText !== '' || activeRole !== 'all') {
            det.setAttribute('open', 'open');
          }
          const sum = el('summary', 'mcpw-a11y-row');
          buildRowContent(sum, node);
          det.appendChild(sum);
          const childWrap = el('div', 'mcpw-a11y-children');
          renderNodeList(childWrap, node.children, depth + 1);
          det.appendChild(childWrap);
          parent.appendChild(det);
        } else {
          const leaf = el('div', 'mcpw-a11y-leaf mcpw-a11y-row');
          buildRowContent(leaf, node);
          parent.appendChild(leaf);
        }
      }
    };

    const renderTreeBody = () => {
      bodySlot.replaceChildren();
      if (showRaw || !hasTree) {
        rawToggleBtn.textContent = hasTree ? 'Tree view' : 'Raw YAML';
        rawToggleBtn.hidden = !hasTree;
        toolbar.hidden = true;
        bodySlot.appendChild(el('pre', 'mcpw-a11y-raw', data.snapshotText || '(empty snapshot)'));
        return;
      }
      rawToggleBtn.hidden = false;
      rawToggleBtn.textContent = 'Raw YAML';
      toolbar.hidden = false;
      const filtered = filterA11yTree(data.roots, queryText, activeRole);
      if (filtered.length === 0) {
        bodySlot.appendChild(el('p', 'mcpw-domain-empty', 'No accessibility nodes match the current filter.'));
        return;
      }
      renderNodeList(bodySlot, filtered, 0);
    };

    filterInput.addEventListener('input', () => {
      queryText = filterInput.value || '';
      renderTreeBody();
    });

    rawToggleBtn.addEventListener('click', () => {
      showRaw = !showRaw;
      renderTreeBody();
    });

    renderTreeBody();
    split.appendChild(a11yPane);
    stage.appendChild(split);
    container.appendChild(stage);
  }

  function appendInlineMarkdownDOM(parent, text, doc) {
    const src = String(text || '');
    const re = /(\*\*([^*]+)\*\*|`([^`]+)`)/g;
    let last = 0;
    let m;
    while ((m = re.exec(src)) !== null) {
      if (m.index > last) {
        parent.appendChild(doc.createTextNode(src.slice(last, m.index)));
      }
      if (m[2] !== undefined) {
        const strong = doc.createElement('strong');
        strong.textContent = m[2];
        parent.appendChild(strong);
      } else if (m[3] !== undefined) {
        const code = doc.createElement('code');
        code.className = 'mcpw-inline-code';
        code.textContent = m[3];
        parent.appendChild(code);
      }
      last = m.index + m[0].length;
    }
    if (last < src.length) {
      parent.appendChild(doc.createTextNode(src.slice(last)));
    }
  }

  function renderMarkdownOutputToDOM(container, text, doc) {
    const wrap = doc.createElement('div');
    wrap.className = 'mcpw-md-body';
    const lines = String(text || '').replace(/\r\n/g, '\n').split('\n');
    let inFence = false;
    let fenceBuf = [];
    let listEl = null;

    const flushList = () => { listEl = null; };

    for (const line of lines) {
      if (line.trim().startsWith('```')) {
        flushList();
        if (inFence) {
          const pre = doc.createElement('pre');
          pre.className = 'mcpw-md-code';
          pre.textContent = fenceBuf.join('\n');
          wrap.appendChild(pre);
          fenceBuf = [];
          inFence = false;
        } else {
          inFence = true;
        }
        continue;
      }
      if (inFence) {
        fenceBuf.push(line);
        continue;
      }
      const trimmed = line.trim();
      if (!trimmed) {
        flushList();
        continue;
      }
      const hMatch = trimmed.match(/^(#{1,3})\s+(.*)$/);
      if (hMatch) {
        flushList();
        const tag = hMatch[1].length === 1 ? 'h3' : 'h4';
        const h = doc.createElement(tag);
        h.className = 'mcpw-md-h';
        appendInlineMarkdownDOM(h, hMatch[2], doc);
        wrap.appendChild(h);
        continue;
      }
      const bqMatch = trimmed.match(/^>\s?(.*)$/);
      if (bqMatch) {
        flushList();
        const bq = doc.createElement('blockquote');
        bq.className = 'mcpw-md-quote';
        appendInlineMarkdownDOM(bq, bqMatch[1], doc);
        wrap.appendChild(bq);
        continue;
      }
      const liMatch = trimmed.match(/^[-*+]\s+(.*)$/) || trimmed.match(/^\d+\.\s+(.*)$/);
      if (liMatch) {
        if (!listEl) {
          listEl = doc.createElement('ul');
          listEl.className = 'mcpw-md-list';
          wrap.appendChild(listEl);
        }
        const li = doc.createElement('li');
        appendInlineMarkdownDOM(li, liMatch[1], doc);
        listEl.appendChild(li);
        continue;
      }
      flushList();
      const p = doc.createElement('p');
      p.className = 'mcpw-md-p';
      appendInlineMarkdownDOM(p, trimmed, doc);
      wrap.appendChild(p);
    }
    if (inFence && fenceBuf.length > 0) {
      const pre = doc.createElement('pre');
      pre.className = 'mcpw-md-code';
      pre.textContent = fenceBuf.join('\n');
      wrap.appendChild(pre);
    }
    container.appendChild(wrap);
  }

  function formatPrettyOutput(raw) {
    if (raw === null || raw === undefined) return '';
    const unwrapped = unwrapConnectorEnvelope(raw);
    const parsed = unwrapped.payload;
    if (parsed && typeof parsed === 'object') {
      if (Array.isArray(parsed.content) && parsed.content.length > 0) {
        const texts = parsed.content
          .filter(c => c && c.type === 'text' && typeof c.text === 'string')
          .map(c => c.text);
        if (texts.length > 0) {
          let joined = texts.join('\n\n').trim();
          if (joined && joined[0] === '"' && joined[joined.length - 1] === '"') {
            try {
              const unquoted = JSON.parse(joined);
              if (typeof unquoted === 'string') joined = unquoted.trim();
            } catch (_) {}
          }
          if (joined && (joined[0] === '{' || joined[0] === '[')) {
            try {
              return JSON.stringify(JSON.parse(joined), null, 2);
            } catch (_) {
              return joined;
            }
          }
          return joined;
        }
      }
      try {
        return JSON.stringify(parsed, null, 2);
      } catch (_) {
        return String(raw);
      }
    }
    if (unwrapped.text) return unwrapped.text;
    return typeof raw === 'string' ? raw : String(raw);
  }

  function formatRawJSONOutput(raw) {
    if (raw === null || raw === undefined) return '';
    if (typeof raw === 'string') {
      const trimmed = raw.trim();
      if (!trimmed) return '';
      if (trimmed[0] === '{' || trimmed[0] === '[') {
        try {
          return JSON.stringify(JSON.parse(trimmed), null, 2);
        } catch (_) {
          return raw;
        }
      }
      return raw;
    }
    try {
      return JSON.stringify(raw, null, 2);
    } catch (_) {
      return String(raw);
    }
  }

  function safeExternalDocHref(raw) {
    const u = String(raw || '').trim();
    if (!u || u.length > 2048) return '';
    if (/[\x00-\x20\x7f<>"'`()[\]\\]/.test(u)) return '';
    if (!/^https?:\/\/[^/\s]+/i.test(u)) return '';
    try {
      const parsed = new URL(u);
      if ((parsed.protocol !== 'https:' && parsed.protocol !== 'http:') || !parsed.hostname) {
        return '';
      }
      return u;
    } catch (_) {
      return '';
    }
  }

  function cleanDocsInline(raw) {
    return String(raw || '').replace(/[\r\n\t]+/g, ' ').replace(/\s+/g, ' ').trim();
  }

  function normalizeDocsItem(rec) {
    if (!rec || typeof rec !== 'object' || Array.isArray(rec)) return null;
    const titleVal = pickFirstField(rec, ['title', 'heading', 'page_title', 'section', 'name', 'Title']);
    const chunkVal = pickFirstField(rec, ['chunk_id', 'chunkId', 'id', 'doc_id', 'path', 'ChunkID']);
    const urlVal = pickFirstField(rec, ['url', 'source_url', 'sourceUrl', 'doc_url', 'docUrl', 'link', 'href', 'URL']);
    const sourceVal = pickFirstField(rec, ['source', 'sdk', 'api', 'product', 'Source']);
    const langVal = pickFirstField(rec, ['language', 'lang', 'Language']);
    const scopeVal = pickFirstField(rec, ['scope', 'category', 'Scope']);
    const scoreVal = pickFirstField(rec, ['score', 'relevance', 'similarity', 'rank']);
    const snippetVal = pickFirstField(rec, ['snippet', 'excerpt', 'summary', 'preview', 'Snippet']);
    const contentVal = pickFirstField(rec, ['content', 'markdown', 'body', 'text', 'Content']);

    const title = titleVal !== undefined ? cleanDocsInline(titleVal) : '';
    const chunkId = chunkVal !== undefined ? cleanDocsInline(chunkVal) : '';
    const rawUrl = urlVal !== undefined ? String(urlVal).trim() : '';
    const url = safeExternalDocHref(rawUrl);
    const source = sourceVal !== undefined ? cleanDocsInline(sourceVal) : '';
    const language = langVal !== undefined ? cleanDocsInline(langVal) : '';
    const scope = scopeVal !== undefined ? cleanDocsInline(scopeVal) : '';
    const score = scoreVal !== undefined && Number.isFinite(Number(scoreVal)) ? Number(scoreVal) : null;
    const snippet = snippetVal !== undefined ? String(snippetVal).replace(/\r\n/g, '\n').trim() : '';
    const content = contentVal !== undefined ? String(contentVal).replace(/\r\n/g, '\n').trim() : '';

    if (!title && !chunkId && !url && !snippet && !content) return null;
    return {
      title,
      chunkId,
      url,
      source,
      language,
      scope,
      score,
      snippet,
      content,
    };
  }

  function parseDocsResultsFromText(text, tool) {
    const clean = String(text || '').replace(/\r\n/g, '\n').replace(/\r/g, '\n').trim();
    if (!clean) return null;

    const metaLineRe = /^(?:[-*•]\s*)?(chunk[-_ ]?id|id|url|source[-_ ]?url|doc[-_ ]?url|link|source|sdk|language|lang|scope|api|title)\s*:\s*(.+)$/i;
    const headingRe = /^#{1,4}\s+(.+?)\s*#*$/;
    const numberedRe = /^(?:\d+[.)]|\[#?\d+\])\s+(.+)$/;
    const mdLinkRe = /\[([^\]]+)\]\(([^)\s]+)\)/;
    const inlineUrlRe = /https?:\/\/[^\s<>)"'`\]]+/;
    const inlineChunkRe = /(?:chunk_id|chunk)\s*[:=]\s*`?([A-Za-z0-9._/#-]+)`?/i;

    if (tool === 'gemini_get_doc') {
      const lines = clean.split('\n');
      const doc = {
        title: '', chunkId: '', url: '', source: '', language: '', scope: '', score: null, snippet: '', content: '',
      };
      let bodyStart = 0;
      for (let i = 0; i < lines.length; i++) {
        const t = lines[i].trim();
        if (!t) {
          if (bodyStart > 0) {
            bodyStart = i + 1;
            break;
          }
          continue;
        }
        const mm = t.match(metaLineRe);
        if (mm) {
          const k = mm[1].toLowerCase().replace(/[\s-]+/g, '_');
          const v = mm[2].trim().replace(/^`|`$/g, '');
          if (k === 'chunk_id' || k === 'id') doc.chunkId = doc.chunkId || cleanDocsInline(v);
          else if (k === 'url' || k === 'source_url' || k === 'doc_url' || k === 'link') doc.url = doc.url || safeExternalDocHref(v);
          else if (k === 'source' || k === 'sdk' || k === 'api') doc.source = doc.source || cleanDocsInline(v);
          else if (k === 'language' || k === 'lang') doc.language = doc.language || cleanDocsInline(v);
          else if (k === 'scope') doc.scope = doc.scope || cleanDocsInline(v);
          else if (k === 'title') doc.title = doc.title || cleanDocsInline(v);
          bodyStart = i + 1;
          continue;
        }
        const hm = t.match(headingRe);
        if (hm && !doc.title) {
          doc.title = cleanDocsInline(hm[1]);
        }
        break;
      }
      doc.content = (bodyStart > 0 && bodyStart < lines.length)
        ? lines.slice(bodyStart).join('\n').trim()
        : clean;
      return { items: [], doc, content: '', sourceFormat: 'text' };
    }

    const lines = clean.split('\n');
    const sections = [];
    let cur = [];
    let inFence = false;
    for (const ln of lines) {
      const t = ln.trim();
      if (t.startsWith('```')) {
        inFence = !inFence;
        cur.push(ln);
        continue;
      }
      if (!inFence && (headingRe.test(t) || numberedRe.test(t))) {
        if (cur.length > 0) sections.push(cur);
        cur = [ln];
        continue;
      }
      cur.push(ln);
    }
    if (cur.length > 0) sections.push(cur);

    const items = [];
    for (const sec of sections) {
      if (items.length >= 20) break;
      const item = {
        title: '', chunkId: '', url: '', source: '', language: '', scope: '', score: null, snippet: '', content: '',
      };
      const bodyLines = [];
      let fence = false;
      for (let i = 0; i < sec.length; i++) {
        const ln = sec[i];
        const t = ln.trim();
        if (t.startsWith('```')) {
          fence = !fence;
          bodyLines.push(ln);
          continue;
        }
        if (fence) {
          bodyLines.push(ln);
          continue;
        }
        if (i === 0) {
          const hm = t.match(headingRe);
          const nm = !hm ? t.match(numberedRe) : null;
          if (hm || nm) {
            const head = (hm || nm)[1];
            const lm = head.match(mdLinkRe);
            if (lm) {
              item.title = cleanDocsInline(lm[1]);
              item.url = safeExternalDocHref(lm[2]);
            } else {
              item.title = cleanDocsInline(head);
            }
            continue;
          }
        }
        const mm = t.match(metaLineRe);
        if (mm) {
          const k = mm[1].toLowerCase().replace(/[\s-]+/g, '_');
          const v = mm[2].trim().replace(/^`|`$/g, '');
          if (k === 'chunk_id' || k === 'id') item.chunkId = item.chunkId || cleanDocsInline(v);
          else if (k === 'url' || k === 'source_url' || k === 'doc_url' || k === 'link') item.url = item.url || safeExternalDocHref(v);
          else if (k === 'source' || k === 'sdk' || k === 'api') item.source = item.source || cleanDocsInline(v);
          else if (k === 'language' || k === 'lang') item.language = item.language || cleanDocsInline(v);
          else if (k === 'scope') item.scope = item.scope || cleanDocsInline(v);
          else if (k === 'title') item.title = item.title || cleanDocsInline(v);
          continue;
        }
        if (!item.chunkId) {
          const cm = t.match(inlineChunkRe);
          if (cm) item.chunkId = cleanDocsInline(cm[1]);
        }
        if (!item.url) {
          const um = t.match(inlineUrlRe);
          if (um) item.url = safeExternalDocHref(um[0]);
        }
        bodyLines.push(ln);
      }
      item.snippet = bodyLines.join('\n').trim();
      if (item.title && (item.chunkId || item.url || item.snippet)) {
        items.push(item);
      }
    }

    if (items.length > 0) {
      return { items, doc: null, content: '', sourceFormat: 'text' };
    }
    if (/^no\s+(?:matching\s+)?(?:docs|documents|results|chunks)\b/i.test(clean)) {
      return { items: [], doc: null, content: '', sourceFormat: 'text' };
    }
    return { items: [], doc: null, content: clean, sourceFormat: 'text' };
  }

  function extractDocsResults(raw, options) {
    const opts = (options && typeof options === 'object') ? options : {};
    const optTool = String(opts.tool || '').trim();
    const optQuery = cleanDocsInline(opts.query || '');
    const optLang = cleanDocsInline(opts.language || '');

    const emptyBase = (extra) => Object.assign({
      tool: optTool || 'gemini_search_docs',
      query: optQuery,
      language: optLang,
      title: '',
      items: [],
      doc: null,
      content: '',
      total: 0,
      truncated: false,
      malformed: false,
      sourceFormat: 'json',
    }, extra || {});

    if (raw === null || raw === undefined) return emptyBase();

    // Detect truncated or malformed JSON before standard unwrapping.
    if (typeof raw === 'string') {
      const trimmed = raw.trim();
      if (!trimmed) return emptyBase();
      if (trimmed[0] === '{' || trimmed[0] === '[') {
        try {
          JSON.parse(trimmed);
        } catch (_) {
          const isEnvelope = trimmed.includes('"world/connector-output/v1"');
          let recoveredTool = optTool || 'gemini_search_docs';
          const toolMatch = trimmed.match(/"tool"\s*:\s*"([^"\\]+)"/);
          if (toolMatch && toolMatch[1]) recoveredTool = toolMatch[1];
          // Attempt best-effort text recovery from truncated MCP text field.
          let recoveredContent = '';
          const textMatch = trimmed.match(/"(?:result_text|text)"\s*:\s*"((?:[^"\\]|\\.)*)/);
          if (textMatch && textMatch[1]) {
            try {
              recoveredContent = JSON.parse('"' + textMatch[1].replace(/\\$/, '') + '"');
            } catch (_) {
              recoveredContent = textMatch[1].replace(/\\n/g, '\n').replace(/\\"/g, '"');
            }
          }
          if (recoveredContent) {
            const parsedPartial = parseDocsResultsFromText(recoveredContent, recoveredTool);
            if (parsedPartial && (parsedPartial.items.length > 0 || parsedPartial.doc || parsedPartial.content)) {
              return emptyBase({
                tool: recoveredTool,
                items: parsedPartial.items,
                doc: parsedPartial.doc,
                content: parsedPartial.content,
                total: parsedPartial.items.length,
                truncated: isEnvelope,
                malformed: true,
                sourceFormat: 'text',
              });
            }
          }
          return emptyBase({
            tool: recoveredTool,
            content: isEnvelope ? '' : trimmed.slice(0, 2000),
            truncated: isEnvelope,
            malformed: true,
            sourceFormat: 'raw',
          });
        }
      }
    }

    const unwrapped = unwrapConnectorEnvelope(raw);
    let payload = unwrapped.payload;
    let fallbackText = (payload && typeof payload === 'object') ? '' : unwrapped.text;
    const tool = String((unwrapped.envelope && unwrapped.envelope.tool) || optTool || 'gemini_search_docs').trim();
    let malformed = false;

    // Unwrap MCP tools/call result shape (structuredContent or content: [{type: "text", text}])
    if (payload && typeof payload === 'object' && !Array.isArray(payload)) {
      if (payload.structuredContent && typeof payload.structuredContent === 'object') {
        payload = payload.structuredContent;
      } else if (Array.isArray(payload.content)) {
        const texts = payload.content
          .filter(c => c && c.type === 'text' && typeof c.text === 'string' && c.text.trim() !== '')
          .map(c => c.text);
        if (texts.length > 0) {
          const joined = texts.join('\n\n').trim();
          if (joined[0] === '{' || joined[0] === '[') {
            try {
              payload = JSON.parse(joined);
              fallbackText = '';
            } catch (_) {
              malformed = true;
              fallbackText = joined;
              payload = null;
            }
          } else {
            fallbackText = joined;
            payload = null;
          }
        } else {
          payload = null;
        }
      }
    }

    let query = optQuery;
    let language = optLang;
    let title = '';
    let total = 0;
    const items = [];
    let doc = null;

    if (Array.isArray(payload)) {
      for (const el of payload.slice(0, 20)) {
        const norm = normalizeDocsItem(el);
        if (norm) items.push(norm);
      }
      total = payload.length;
    } else if (payload && typeof payload === 'object') {
      const pQuery = pickFirstField(payload, ['query', 'chunk_id', 'chunkId']);
      if (!query && pQuery !== undefined) query = cleanDocsInline(pQuery);
      const pLang = pickFirstField(payload, ['language', 'lang']);
      if (!language && pLang !== undefined) language = cleanDocsInline(pLang);
      const pTitle = pickFirstField(payload, ['title', 'heading']);
      if (pTitle !== undefined) title = cleanDocsInline(pTitle);

      for (const dk of ['doc', 'document', 'chunk']) {
        if (payload[dk] && typeof payload[dk] === 'object' && !Array.isArray(payload[dk])) {
          const normDoc = normalizeDocsItem(payload[dk]);
          if (normDoc) {
            doc = normDoc;
            break;
          }
        }
      }

      for (const lk of ['results', 'hits', 'chunks', 'items', 'documents', 'docs', 'matches', 'adjacent_chunks', 'related']) {
        if (Array.isArray(payload[lk])) {
          for (const el of payload[lk].slice(0, 20)) {
            const norm = normalizeDocsItem(el);
            if (norm) items.push(norm);
          }
          const rawTotal = pickFirstField(payload, ['total', 'total_count', 'count']);
          total = rawTotal !== undefined && Number.isFinite(Number(rawTotal))
            ? Math.max(Number(rawTotal), items.length)
            : payload[lk].length;
          break;
        }
      }

      if (!doc && items.length === 0) {
        const directDoc = normalizeDocsItem(payload);
        if (directDoc) {
          if (tool === 'gemini_get_doc' || directDoc.content) {
            doc = directDoc;
            total = 1;
          } else {
            items.push(directDoc);
            total = 1;
          }
        }
      }
    }

    if (!doc && items.length === 0 && fallbackText) {
      if (malformed) {
        return emptyBase({
          tool,
          query,
          language,
          title,
          content: fallbackText.slice(0, 2000),
          malformed: true,
          sourceFormat: 'raw',
        });
      }
      const fromText = parseDocsResultsFromText(fallbackText, tool);
      if (fromText) {
        return emptyBase({
          tool,
          query,
          language,
          title,
          items: fromText.items,
          doc: fromText.doc,
          content: fromText.content,
          total: fromText.doc ? 1 : fromText.items.length,
          sourceFormat: fromText.sourceFormat,
        });
      }
    }

    return emptyBase({
      tool,
      query,
      language,
      title,
      items,
      doc,
      total: doc ? Math.max(1, total) : Math.max(items.length, total),
      malformed,
      sourceFormat: 'json',
    });
  }

  function makeSafeTextNode(doc, text) {
    if (doc && typeof doc.createTextNode === 'function') {
      return doc.createTextNode(String(text));
    }
    const span = doc.createElement('span');
    span.textContent = String(text);
    return span;
  }

  function appendDocsInlineMarkdownDOM(parent, text, doc) {
    const src = String(text || '');
    const re = /`([^`]+)`|\*\*([^*]+)\*\*|\*([^*]+)\*|\[([^\]]+)\]\(([^)\s]+)\)/g;
    let last = 0;
    let m;
    while ((m = re.exec(src)) !== null) {
      if (m.index > last) {
        parent.appendChild(makeSafeTextNode(doc, src.slice(last, m.index)));
      }
      if (m[1] !== undefined) {
        const code = doc.createElement('code');
        code.className = 'mcpw-inline-code';
        code.textContent = m[1];
        parent.appendChild(code);
      } else if (m[2] !== undefined) {
        const strong = doc.createElement('strong');
        strong.textContent = m[2];
        parent.appendChild(strong);
      } else if (m[3] !== undefined) {
        const em = doc.createElement('em');
        em.textContent = m[3];
        parent.appendChild(em);
      } else if (m[4] !== undefined && m[5] !== undefined) {
        const safeHref = safeExternalDocHref(m[5]);
        if (safeHref) {
          const a = doc.createElement('a');
          a.className = 'mcpw-docs-inline-link';
          a.setAttribute('href', safeHref);
          a.setAttribute('target', '_blank');
          a.setAttribute('rel', 'noopener noreferrer');
          a.textContent = m[4];
          parent.appendChild(a);
        } else {
          parent.appendChild(makeSafeTextNode(doc, m[4]));
        }
      }
      last = m.index + m[0].length;
    }
    if (last < src.length) {
      parent.appendChild(makeSafeTextNode(doc, src.slice(last)));
    }
  }

  function wireCopyButton(btn, getText, defaultLabel, win) {
    btn.addEventListener('click', () => {
      const value = String(getText() || '');
      if (!value) return;
      const clip = win && win.navigator && win.navigator.clipboard;
      if (clip && typeof clip.writeText === 'function') {
        Promise.resolve(clip.writeText(value)).then(() => {
          btn.textContent = 'Copied';
          if (win && typeof win.setTimeout === 'function') {
            win.setTimeout(() => { btn.textContent = defaultLabel; }, 1400);
          }
        }).catch(() => {});
      }
    });
  }

  function renderDocsMarkdownBlockToDOM(container, text, doc, win) {
    if (!container || !doc) return;
    const src = String(text || '').replace(/\r\n/g, '\n').replace(/\r/g, '\n');
    if (!src.trim()) return;

    const wrap = doc.createElement('div');
    wrap.className = 'mcpw-docs-md';
    const lines = src.split('\n');
    let i = 0;

    const appendCodeBlock = (lang, codeLines) => {
      const codeText = codeLines.join('\n');
      const block = doc.createElement('div');
      block.className = 'mcpw-code-block';

      const head = doc.createElement('div');
      head.className = 'mcpw-code-head';
      const langBadge = doc.createElement('span');
      langBadge.className = 'mcpw-code-lang';
      langBadge.textContent = lang || 'code';
      const copyBtn = doc.createElement('button');
      copyBtn.type = 'button';
      copyBtn.className = 'mcpw-copy-code-btn';
      copyBtn.textContent = 'Copy';
      copyBtn.title = 'Copy code block';
      wireCopyButton(copyBtn, () => codeText, 'Copy', win);
      head.appendChild(langBadge);
      head.appendChild(copyBtn);

      const pre = doc.createElement('pre');
      pre.className = 'mcpw-md-code mcpw-code-pre';
      const code = doc.createElement('code');
      code.textContent = codeText;
      pre.appendChild(code);

      block.appendChild(head);
      block.appendChild(pre);
      wrap.appendChild(block);
    };

    const splitPipeRow = (ln) => {
      let s = ln.trim();
      if (s.startsWith('|')) s = s.slice(1);
      if (s.endsWith('|')) s = s.slice(0, -1);
      return s.split('|').map(c => c.trim());
    };
    const isDivider = (ln) => /^\s*\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)+\|?\s*$/.test(ln);

    while (i < lines.length) {
      const line = lines[i];
      const trimmed = line.trim();
      if (!trimmed) {
        i++;
        continue;
      }

      // Fenced code block
      const fenceStart = line.match(/^\s*```([A-Za-z0-9_+.-]*)/);
      if (fenceStart) {
        const lang = (fenceStart[1] || '').trim();
        const codeLines = [];
        i++;
        while (i < lines.length && !/^\s*```\s*$/.test(lines[i])) {
          codeLines.push(lines[i]);
          i++;
        }
        if (i < lines.length) i++;
        appendCodeBlock(lang, codeLines);
        continue;
      }

      // Heading
      const hMatch = trimmed.match(/^(#{1,4})\s+(.+?)\s*#*$/);
      if (hMatch) {
        const tag = hMatch[1].length <= 2 ? 'h4' : 'h5';
        const h = doc.createElement(tag);
        h.className = 'mcpw-md-h mcpw-docs-md-h';
        appendDocsInlineMarkdownDOM(h, hMatch[2], doc);
        wrap.appendChild(h);
        i++;
        continue;
      }

      // Horizontal rule
      if (/^([-*_])\s*\1\s*\1[\s\1]*$/.test(trimmed)) {
        const hr = doc.createElement('hr');
        hr.className = 'mcpw-docs-hr';
        wrap.appendChild(hr);
        i++;
        continue;
      }

      // GFM Table
      if (trimmed.includes('|') && i + 1 < lines.length && isDivider(lines[i + 1])) {
        const headers = splitPipeRow(trimmed);
        i += 2;
        const rows = [];
        while (i < lines.length && lines[i].trim() && lines[i].includes('|')) {
          rows.push(splitPipeRow(lines[i]));
          i++;
        }
        const tWrap = doc.createElement('div');
        tWrap.className = 'mcpw-table-wrap';
        const table = doc.createElement('table');
        table.className = 'mcpw-table';
        const thead = doc.createElement('thead');
        const trH = doc.createElement('tr');
        for (const hText of headers) {
          const th = doc.createElement('th');
          appendDocsInlineMarkdownDOM(th, hText, doc);
          trH.appendChild(th);
        }
        thead.appendChild(trH);
        table.appendChild(thead);
        const tbody = doc.createElement('tbody');
        for (const row of rows) {
          const tr = doc.createElement('tr');
          for (let c = 0; c < headers.length; c++) {
            const td = doc.createElement('td');
            appendDocsInlineMarkdownDOM(td, row[c] || '', doc);
            tr.appendChild(td);
          }
          tbody.appendChild(tr);
        }
        table.appendChild(tbody);
        tWrap.appendChild(table);
        wrap.appendChild(tWrap);
        continue;
      }

      // Blockquote
      if (/^>\s?/.test(trimmed)) {
        const bq = doc.createElement('blockquote');
        bq.className = 'mcpw-md-quote';
        const qLines = [];
        while (i < lines.length && /^\s*>\s?/.test(lines[i])) {
          qLines.push(lines[i].replace(/^\s*>\s?/, ''));
          i++;
        }
        appendDocsInlineMarkdownDOM(bq, qLines.join(' '), doc);
        wrap.appendChild(bq);
        continue;
      }

      // List (unordered or ordered)
      const ulMatch = trimmed.match(/^[-*+]\s+(.*)$/);
      const olMatch = !ulMatch ? trimmed.match(/^\d+\.\s+(.*)$/) : null;
      if (ulMatch || olMatch) {
        const ordered = Boolean(olMatch);
        const listEl = doc.createElement(ordered ? 'ol' : 'ul');
        listEl.className = 'mcpw-md-list';
        while (i < lines.length) {
          const lt = lines[i].trim();
          const m = ordered ? lt.match(/^\d+\.\s+(.*)$/) : lt.match(/^[-*+]\s+(.*)$/);
          if (!m) break;
          const li = doc.createElement('li');
          appendDocsInlineMarkdownDOM(li, m[1], doc);
          listEl.appendChild(li);
          i++;
        }
        wrap.appendChild(listEl);
        continue;
      }

      // Paragraph
      const p = doc.createElement('p');
      p.className = 'mcpw-md-p';
      appendDocsInlineMarkdownDOM(p, trimmed, doc);
      wrap.appendChild(p);
      i++;
    }

    container.appendChild(wrap);
  }

  // 100% DOM-only structured Gemini & Dev Docs renderer (headings, snippets,
  // clickable safe source links, copyable chunk IDs, and copyable code blocks).
  function renderDocsResultsToDOM(container, docsData, doc, win) {
    if (!container || !doc || !docsData) return;
    const mk = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const items = Array.isArray(docsData.items) ? docsData.items : [];
    const singleDoc = docsData.doc || null;
    const fallbackContent = String(docsData.content || '').trim();
    const wrap = mk('div', 'mcpw-docs-results');

    // Summary header bar (reusing Email Archive summary pill visual grammar)
    const summaryBar = mk('div', 'mcpw-email-summary mcpw-docs-summary');
    const countLabel = singleDoc
      ? 'Document'
      : `${items.length} ${items.length === 1 ? 'doc' : 'docs'}`;
    summaryBar.appendChild(mk('span', 'mcpw-email-count mcpw-docs-count', countLabel));
    if (docsData.tool) {
      summaryBar.appendChild(mk('span', 'mcpw-email-query-pill mcpw-docs-tool-pill', docsData.tool));
    }
    if (docsData.query) {
      const qPrefix = docsData.tool === 'gemini_get_doc' ? 'chunk: ' : 'query: ';
      summaryBar.appendChild(mk('span', 'mcpw-email-query-pill', qPrefix + docsData.query));
    }
    if (docsData.language) {
      summaryBar.appendChild(mk('span', 'mcpw-email-query-pill', 'lang: ' + docsData.language));
    }
    wrap.appendChild(summaryBar);

    if (docsData.truncated || docsData.malformed) {
      const warnMsg = docsData.truncated
        ? 'Preview payload was truncated; showing recovered documentation content. Use Raw JSON or Download for full bytes.'
        : 'Connector payload was malformed; showing safely recovered content. Toggle Raw JSON to inspect the original output.';
      wrap.appendChild(mk('div', 'mcpw-docs-warn', warnMsg));
    }

    const appendMetaBar = (parent, item, fallbackChunkId) => {
      const meta = mk('div', 'mcpw-docs-meta');
      const cid = item.chunkId || fallbackChunkId || '';
      if (cid) {
        const cidWrap = mk('span', 'mcpw-docs-chunk-wrap');
        const cidCode = mk('code', 'mcpw-docs-chunk-pill', cid);
        cidCode.title = cid;
        const copyBtn = mk('button', 'mcpw-docs-copy-btn', 'Copy ID');
        copyBtn.type = 'button';
        copyBtn.title = 'Copy chunk_id ' + cid;
        wireCopyButton(copyBtn, () => cid, 'Copy ID', win);
        cidWrap.appendChild(cidCode);
        cidWrap.appendChild(copyBtn);
        meta.appendChild(cidWrap);
      }
      if (item.source) meta.appendChild(mk('span', 'mcpw-docs-meta-pill', item.source));
      if (item.language) meta.appendChild(mk('span', 'mcpw-docs-meta-pill', item.language));
      if (item.scope) meta.appendChild(mk('span', 'mcpw-docs-meta-pill', item.scope));
      if (item.score !== null && item.score !== undefined) {
        meta.appendChild(mk('span', 'mcpw-docs-meta-pill', `score ${Number(item.score).toFixed(2)}`));
      }
      const safeHref = safeExternalDocHref(item.url);
      if (safeHref) {
        const a = mk('a', 'mcpw-docs-link', 'Open source ↗');
        a.setAttribute('href', safeHref);
        a.setAttribute('target', '_blank');
        a.setAttribute('rel', 'noopener noreferrer');
        a.title = safeHref;
        meta.appendChild(a);
      }
      if (meta.children.length > 0) parent.appendChild(meta);
    };

    const renderDocCard = (item, idx) => {
      const card = mk('article', 'mcpw-docs-card');
      const head = mk('div', 'mcpw-docs-card-head');
      const titleText = item.title || item.chunkId || `Document ${idx + 1}`;
      const h = mk('h4', 'mcpw-docs-card-title');
      const safeHref = safeExternalDocHref(item.url);
      if (safeHref) {
        const link = mk('a', 'mcpw-docs-title-link', titleText);
        link.setAttribute('href', safeHref);
        link.setAttribute('target', '_blank');
        link.setAttribute('rel', 'noopener noreferrer');
        h.appendChild(link);
      } else {
        h.textContent = titleText;
      }
      head.appendChild(h);
      card.appendChild(head);

      appendMetaBar(card, item, '');

      const bodyText = item.content || item.snippet || '';
      if (bodyText) {
        const body = mk('div', 'mcpw-docs-card-body');
        renderDocsMarkdownBlockToDOM(body, bodyText, doc, win);
        card.appendChild(body);
      }
      return card;
    };

    if (singleDoc) {
      const art = mk('article', 'mcpw-docs-article');
      const titleText = singleDoc.title || docsData.title || singleDoc.chunkId || docsData.query || 'Documentation';
      const h = mk('h3', 'mcpw-docs-article-title');
      const safeHref = safeExternalDocHref(singleDoc.url);
      if (safeHref) {
        const link = mk('a', 'mcpw-docs-title-link', titleText);
        link.setAttribute('href', safeHref);
        link.setAttribute('target', '_blank');
        link.setAttribute('rel', 'noopener noreferrer');
        h.appendChild(link);
      } else {
        h.textContent = titleText;
      }
      art.appendChild(h);
      appendMetaBar(art, singleDoc, docsData.query);

      const bodyText = singleDoc.content || singleDoc.snippet || fallbackContent;
      if (bodyText) {
        const body = mk('div', 'mcpw-docs-article-body');
        renderDocsMarkdownBlockToDOM(body, bodyText, doc, win);
        art.appendChild(body);
      } else {
        art.appendChild(mk('p', 'mcpw-email-empty mcpw-docs-empty', 'No document content returned.'));
      }
      wrap.appendChild(art);

      if (items.length > 0) {
        wrap.appendChild(mk('h4', 'mcpw-docs-subhead', 'Related Chunks'));
        const list = mk('div', 'mcpw-docs-list');
        for (let idx = 0; idx < items.length; idx++) {
          list.appendChild(renderDocCard(items[idx], idx));
        }
        wrap.appendChild(list);
      }
      container.appendChild(wrap);
      return;
    }

    if (items.length > 0) {
      const list = mk('div', 'mcpw-docs-list');
      for (let idx = 0; idx < items.length; idx++) {
        list.appendChild(renderDocCard(items[idx], idx));
      }
      wrap.appendChild(list);
      container.appendChild(wrap);
      return;
    }

    if (fallbackContent) {
      const art = mk('article', 'mcpw-docs-article');
      renderDocsMarkdownBlockToDOM(art, fallbackContent, doc, win);
      wrap.appendChild(art);
      container.appendChild(wrap);
      return;
    }

    wrap.appendChild(mk('p', 'mcpw-email-empty mcpw-docs-empty', 'No matching documentation found.'));
    container.appendChild(wrap);
  }

  // 100% DOM-only structured Email Archive results renderer (Date, Sender, Subject, Snippet, ID).
  function renderEmailResultsToDOM(container, emailData, doc) {
    if (!container || !doc || !emailData) return;
    const mk = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const items = Array.isArray(emailData.items) ? emailData.items : [];
    const total = Number.isFinite(Number(emailData.total)) ? Number(emailData.total) : items.length;
    const wrap = mk('div', 'mcpw-email-results');

    const summaryBar = mk('div', 'mcpw-email-summary');
    const countLabel = total > items.length
      ? `${items.length} of ${total} matches`
      : `${items.length} ${items.length === 1 ? 'match' : 'matches'}`;
    summaryBar.appendChild(mk('span', 'mcpw-email-count', countLabel));
    if (emailData.query) {
      summaryBar.appendChild(mk('span', 'mcpw-email-query-pill', `query: ${emailData.query}`));
    }
    wrap.appendChild(summaryBar);

    if (items.length === 0) {
      wrap.appendChild(mk('p', 'mcpw-email-empty', 'No matching messages found in the Email Archive.'));
      container.appendChild(wrap);
      return;
    }

    const tableWrap = mk('div', 'mcpw-table-wrap mcpw-email-table-wrap');
    const table = mk('table', 'mcpw-table mcpw-email-table');
    const thead = mk('thead');
    const trH = mk('tr');
    const headers = [
      ['Date', 'mcpw-email-col-date'],
      ['Sender', 'mcpw-email-col-sender'],
      ['Subject', 'mcpw-email-col-subject'],
      ['Snippet', 'mcpw-email-col-snippet'],
      ['ID', 'mcpw-email-col-id'],
    ];
    for (const [label, cls] of headers) {
      trH.appendChild(mk('th', cls, label));
    }
    thead.appendChild(trH);
    table.appendChild(thead);

    const tbody = mk('tbody');
    for (const item of items) {
      const tr = mk('tr', 'mcpw-email-row');

      const tdDate = mk('td', 'mcpw-email-col-date', item.date || '—');
      tdDate.setAttribute('data-label', 'Date');
      if (item.rawDate) tdDate.title = item.rawDate;
      tr.appendChild(tdDate);

      const tdSender = mk('td', 'mcpw-email-col-sender');
      tdSender.setAttribute('data-label', 'Sender');
      const senderSpan = mk('span', 'mcpw-email-sender-text', item.sender || '—');
      if (item.sender) senderSpan.title = item.sender;
      tdSender.appendChild(senderSpan);
      tr.appendChild(tdSender);

      const tdSubject = mk('td', 'mcpw-email-col-subject');
      tdSubject.setAttribute('data-label', 'Subject');
      const subjText = mk('div', 'mcpw-email-subject-text', item.subject || '(no subject)');
      if (item.subject) subjText.title = item.subject;
      tdSubject.appendChild(subjText);
      const metaBits = [];
      if (item.mailbox) metaBits.push(item.mailbox);
      if (item.score !== null && item.score !== undefined) {
        metaBits.push(`score ${Number(item.score).toFixed(2)}`);
      }
      if (metaBits.length > 0) {
        tdSubject.appendChild(mk('div', 'mcpw-email-row-meta', metaBits.join(' · ')));
      }
      tr.appendChild(tdSubject);

      const tdSnippet = mk('td', 'mcpw-email-col-snippet');
      tdSnippet.setAttribute('data-label', 'Snippet');
      const snipEl = mk('div', 'mcpw-email-snippet-text', item.snippet || '—');
      if (item.fullSnippet) snipEl.title = item.fullSnippet;
      tdSnippet.appendChild(snipEl);
      tr.appendChild(tdSnippet);

      const tdId = mk('td', 'mcpw-email-col-id');
      tdId.setAttribute('data-label', 'ID');
      if (item.id) {
        const displayId = item.id.length > 26 ? item.id.slice(0, 25) + '…' : item.id;
        const code = mk('code', 'mcpw-email-id-pill', displayId);
        code.title = item.id;
        tdId.appendChild(code);
      } else {
        tdId.appendChild(mk('span', 'mcpw-email-muted', '—'));
      }
      tr.appendChild(tdId);

      tbody.appendChild(tr);
    }

    table.appendChild(tbody);
    tableWrap.appendChild(table);
    wrap.appendChild(tableWrap);
    container.appendChild(wrap);
  }

  // 100% DOM-only collapsible provenance footer for world/connector-output/v1 digests & truth metadata.
  function renderProvenanceFooterToDOM(container, prov, doc) {
    if (!container || !doc || !prov || typeof prov !== 'object') return;
    const mk = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const details = mk('details', 'mcpw-prov-footer');
    const summary = mk('summary', 'mcpw-prov-summary');
    summary.appendChild(mk('span', 'mcpw-prov-title', 'Provenance'));

    const chips = mk('span', 'mcpw-prov-chips');
    if (prov.schema) chips.appendChild(mk('span', 'mcpw-prov-chip', prov.schema));
    if (prov.truth) chips.appendChild(mk('span', 'mcpw-prov-chip is-truth', prov.truth));
    const headlineDigest = prov.response_sha256 || prov.output_sha256 || prov.connector_sha256 || '';
    if (headlineDigest) {
      const dChip = mk('span', 'mcpw-prov-chip is-digest', shortDigestLabel(headlineDigest));
      dChip.title = headlineDigest;
      chips.appendChild(dChip);
    }
    summary.appendChild(chips);
    details.appendChild(summary);

    const dl = mk('dl', 'mcpw-prov-grid');
    const addRow = (label, value, isDigest) => {
      if (value === undefined || value === null || String(value).trim() === '') return;
      const row = mk('div', 'mcpw-prov-item');
      row.appendChild(mk('dt', 'mcpw-prov-key', label));
      const valNode = mk('dd', isDigest ? 'mcpw-prov-val is-digest' : 'mcpw-prov-val', value);
      if (isDigest) valNode.title = String(value);
      row.appendChild(valNode);
      dl.appendChild(row);
    };

    addRow('Schema', prov.schema, false);
    addRow('Truth', prov.truth, false);
    if (prov.connector) {
      addRow('Connector', prov.mode ? `${prov.connector} (${prov.mode})` : prov.connector, false);
    }
    addRow('Tool', prov.tool, false);
    if (prov.duration_ms !== null && prov.duration_ms !== undefined) {
      const dur = formatDuration(prov.duration_ms);
      if (dur) addRow('Duration', dur, false);
    }
    addRow('Connector SHA-256', prov.connector_sha256, true);
    addRow('Request SHA-256', prov.request_sha256, true);
    addRow('Response SHA-256', prov.response_sha256, true);
    if (prov.output_sha256 && prov.output_sha256 !== prov.response_sha256) {
      addRow('Output SHA-256', prov.output_sha256, true);
    }

    details.appendChild(dl);
    container.appendChild(details);
  }

  // 100% DOM-only A2UI card renderer for AILANG World App cards.
  function renderA2UICardsToDOM(container, cards, chain, summaryMarkdown, doc) {
    if (!container || !doc) return;
    const mk = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const wrap = mk('div', 'mcpw-a2ui-stack');
    const cardList = Array.isArray(cards) ? cards : [];

    for (const card of cardList) {
      if (!card || typeof card !== 'object') continue;
      const art = mk('article', 'mcpw-a2ui-card');

      const head = mk('div', 'mcpw-a2ui-card-head');
      const titles = mk('div', 'mcpw-a2ui-card-titles');
      if (card.title) titles.appendChild(mk('h3', 'mcpw-a2ui-card-title', card.title));
      if (card.subtitle) titles.appendChild(mk('p', 'mcpw-a2ui-card-sub', card.subtitle));
      head.appendChild(titles);
      if (card.badge) head.appendChild(mk('span', 'mcpw-a2ui-badge', card.badge));
      if (card.title || card.subtitle || card.badge) art.appendChild(head);

      // KPI grid
      if (Array.isArray(card.kpis) && card.kpis.length > 0) {
        const kpiGrid = mk('div', 'mcpw-kpi-grid');
        for (const kpi of card.kpis) {
          if (!kpi || typeof kpi !== 'object') continue;
          const tone = kpi.tone === 'ok' || kpi.tone === 'warn' || kpi.tone === 'error' ? kpi.tone : 'neutral';
          const tile = mk('div', `mcpw-kpi is-${tone}`);
          tile.appendChild(mk('span', 'mcpw-kpi-label', kpi.label || ''));
          tile.appendChild(mk('strong', 'mcpw-kpi-value', kpi.value ?? ''));
          kpiGrid.appendChild(tile);
        }
        art.appendChild(kpiGrid);
      }

      // Checklist / items
      const checkItems = Array.isArray(card.checklist)
        ? card.checklist
        : (Array.isArray(card.items) ? card.items : null);
      if (checkItems && checkItems.length > 0) {
        const ul = mk('ul', 'mcpw-checklist');
        for (const item of checkItems) {
          const li = mk('li', 'mcpw-check-item');
          if (typeof item === 'string') {
            li.appendChild(mk('span', 'mcpw-check-dot is-done', '✓'));
            li.appendChild(mk('span', 'mcpw-check-text', item));
          } else if (item && typeof item === 'object') {
            const st = String(item.status || item.state || (item.done ? 'done' : 'waiting')).toLowerCase();
            const isOk = st === 'done' || st === 'ok' || st === 'pass' || st === 'ready';
            const isBad = st === 'blocked' || st === 'error' || st === 'fail';
            const dotCls = isOk ? 'is-done' : (isBad ? 'is-blocked' : 'is-wait');
            const sym = isOk ? '✓' : (isBad ? '!' : '·');
            li.appendChild(mk('span', `mcpw-check-dot ${dotCls}`, sym));
            li.appendChild(mk('span', 'mcpw-check-text', item.label || item.text || item.title || ''));
            if (item.detail || item.note) {
              li.appendChild(mk('span', 'mcpw-check-detail', item.detail || item.note));
            }
          }
          ul.appendChild(li);
        }
        art.appendChild(ul);
      }

      // Embedded A2UI table
      if (card.table && typeof card.table === 'object') {
        const cols = Array.isArray(card.table.columns) ? card.table.columns : (Array.isArray(card.table.headers) ? card.table.headers : []);
        const rows = Array.isArray(card.table.rows) ? card.table.rows : [];
        if (cols.length > 0) {
          const tableWrap = mk('div', 'mcpw-table-wrap');
          const table = mk('table', 'mcpw-table');
          const thead = mk('thead');
          const trH = mk('tr');
          for (const c of cols) trH.appendChild(mk('th', '', typeof c === 'object' ? (c.label || c.key || '') : c));
          thead.appendChild(trH);
          table.appendChild(thead);
          const tbody = mk('tbody');
          for (const r of rows.slice(0, 50)) {
            const tr = mk('tr');
            if (Array.isArray(r)) {
              for (let i = 0; i < cols.length; i++) tr.appendChild(mk('td', '', formatCell(r[i])));
            } else if (r && typeof r === 'object') {
              for (const c of cols) {
                const k = typeof c === 'object' ? (c.key || c.label) : c;
                tr.appendChild(mk('td', '', formatCell(r[k])));
              }
            }
            tbody.appendChild(tr);
          }
          table.appendChild(tbody);
          tableWrap.appendChild(table);
          art.appendChild(tableWrap);
        }
      }

      // Generic A2UI closed-catalog children fallback (card/text/list/checklist)
      if (Array.isArray(card.children) && card.children.length > 0) {
        const body = mk('div', 'mcpw-a2ui-children');
        for (const ch of card.children) {
          if (!ch || typeof ch !== 'object') continue;
          if (ch.text || ch.value) {
            body.appendChild(mk('p', 'mcpw-a2ui-text', ch.text || ch.value));
          } else if (Array.isArray(ch.items)) {
            const ul = mk('ul', 'mcpw-checklist');
            for (const it of ch.items) {
              const li = mk('li', 'mcpw-check-item');
              li.appendChild(mk('span', 'mcpw-check-dot is-done', '·'));
              li.appendChild(mk('span', 'mcpw-check-text', typeof it === 'string' ? it : (it.label || it.text || '')));
              ul.appendChild(li);
            }
            body.appendChild(ul);
          }
        }
        art.appendChild(body);
      }

      if (card.text && !card.subtitle) {
        art.appendChild(mk('p', 'mcpw-a2ui-text', card.text));
      }

      wrap.appendChild(art);
    }

    if (chain && typeof chain === 'object' && (chain.next_app || chain.mode)) {
      const chainRow = mk('div', 'mcpw-chain-bar');
      const parts = [];
      if (chain.next_app) parts.push(chain.next_app);
      if (chain.mode) parts.push(chain.mode);
      if (chain.target_ext) parts.push(chain.target_ext);
      chainRow.appendChild(mk('span', 'mcpw-chain-pill', 'Chain → ' + parts.join(' · ')));
      wrap.appendChild(chainRow);
    }

    if (summaryMarkdown) {
      wrap.appendChild(mk('p', 'mcpw-summary-note', String(summaryMarkdown)));
    }

    container.replaceChildren(wrap);
  }

  function initMCPWorkbench(doc, win) {
    if (!doc || !win) return null;

    const el = (tag, cls, text) => {
      const node = doc.createElement(tag);
      if (cls) node.className = cls;
      if (text !== undefined && text !== null) node.textContent = String(text);
      return node;
    };

    const state = {
      activeApp: '',
      connectorsByName: {},
      connectorsLoaded: false,
      forms: {
        analytics: {
          tool: 'run_report',
          propertyId: '',
          startDate: '7daysAgo',
          endDate: 'today',
          metrics: 'activeUsers, sessions',
          dimensions: 'pagePath',
          limit: 100,
        },
        bigquery: {
          sql: 'SELECT current_date() AS today LIMIT 10',
          limit: 100,
        },
        blender: {
          tool: 'get_scene_info',
          objectName: '',
          maxSize: 800,
          engine: 'BLENDER_EEVEE_NEXT',
          width: 1024,
          height: 768,
          samples: 32,
          outputName: 'render.png',
        },
        sentry: {
          org: '',
          project: '',
          level: 'error',
          query: 'is:unresolved',
        },
        browser: {
          url: 'http://127.0.0.1:7644/surface',
          tool: 'browser_snapshot',
        },
        email: {
          tool: 'email_search',
          query: 'ailang world',
          since: '7d',
          top: 15,
        },
        gcs: {
          tool: 'list_buckets',
          projectId: '',
          bucket: '',
          object: '',
          pageSize: 50,
        },
        docs: {
          tool: 'gemini_search_docs',
          query: 'generateContent structured output',
          language: 'python',
          limit: 8,
        },
        github: {
          tool: 'list_issues',
          owner: 'sunholo-data',
          repo: 'ailang-world',
          state: 'open',
          query: '',
          limit: 20,
        },
      },
      busy: false,
      busyKind: '',
      noticeTone: '',
      noticeText: '',
      ailResultByApp: {},
      callResultByApp: {},
      outputMode: 'table',
      runsByApp: {},
      runsLoadedByApp: {},
      selectedRunIdByApp: {},
      // The Allow domain card: domain is what the person asked for, prep is the
      // server's prepared approval naming the exact entries it would add.
      browserAllow: { open: false, blocked: false, domain: '', wildcard: false, prep: null, busy: false, statusText: '', statusTone: '' },
    };

    const shell = el('section', 'mcpw-shell');
    shell.id = 'mcp-workbench';
    shell.setAttribute('aria-label', 'Connector Workbench');

    // ── Header ──
    const header = el('header', 'mcpw-header');
    const headLeft = el('div', 'mcpw-head-left');
    const titleEl = el('h2', 'mcpw-title', 'Connector Workbench');
    titleEl.id = 'mcpw-title';
    const subEl = el('p', 'mcpw-subtitle', '');
    subEl.id = 'mcpw-subtitle';
    headLeft.appendChild(titleEl);
    headLeft.appendChild(subEl);

    const headRight = el('div', 'mcpw-head-right');
    const statusPill = el('span', 'mcpw-status-pill is-setup', 'Checking…');
    statusPill.id = 'mcpw-status-pill';
    headRight.appendChild(statusPill);

    header.appendChild(headLeft);
    header.appendChild(headRight);

    // ── Notice Banner ──
    const notice = el('div', 'mcpw-notice');
    notice.id = 'mcpw-notice';
    notice.hidden = true;
    const noticeMsg = el('span', 'mcpw-notice-msg');
    const noticeClose = el('button', 'mcpw-notice-close', '×');
    noticeClose.type = 'button';
    noticeClose.setAttribute('aria-label', 'Dismiss notice');
    noticeClose.addEventListener('click', () => {
      state.noticeTone = '';
      state.noticeText = '';
      renderNotice();
    });
    notice.appendChild(noticeMsg);
    notice.appendChild(noticeClose);

    // ── Main Two-Column Body ──
    const body = el('div', 'mcpw-body');
    const mainCol = el('div', 'mcpw-main');
    const sideCol = el('aside', 'mcpw-sidebar');
    sideCol.setAttribute('aria-label', 'Recent runs');

    // Setup Guidance Card (shown only when connector not installed or secret not ready)
    const setupCard = el('section', 'mcpw-setup-card');
    setupCard.id = 'mcpw-setup-card';
    setupCard.hidden = true;
    const setupHead = el('div', 'mcpw-setup-head');
    const setupTitle = el('strong', 'mcpw-setup-title', 'Connector setup');
    const setupActions = el('div', 'mcpw-setup-actions');
    const copySetupBtn = el('button', 'mcpw-ghost-btn', 'Copy commands');
    copySetupBtn.type = 'button';
    copySetupBtn.id = 'mcpw-copy-setup-btn';
    const recheckBtn = el('button', 'mcpw-ghost-btn', 'Recheck');
    recheckBtn.type = 'button';
    recheckBtn.id = 'mcpw-recheck-btn';
    setupActions.appendChild(copySetupBtn);
    setupActions.appendChild(recheckBtn);
    setupHead.appendChild(setupTitle);
    setupHead.appendChild(setupActions);

    const setupDesc = el('p', 'mcpw-setup-desc', '');
    const setupPre = el('pre', 'mcpw-setup-pre');
    setupPre.id = 'mcpw-setup-pre';
    const setupOfflineNote = el('p', 'mcpw-setup-note', 'Plan (AILANG) works live offline now — complete the setup above to run live read-only queries.');
    setupCard.appendChild(setupHead);
    setupCard.appendChild(setupDesc);
    setupCard.appendChild(setupPre);
    setupCard.appendChild(setupOfflineNote);

    // Form Card
    const formCard = el('form', 'mcpw-form-card');
    formCard.id = 'mcpw-form';
    formCard.setAttribute('novalidate', 'true');
    const formFieldsSlot = el('div', 'mcpw-form-fields');
    formFieldsSlot.id = 'mcpw-form-fields';
    const formActions = el('div', 'mcpw-form-actions');
    const browserConsoleBtn = el('button', 'mcpw-ghost-btn', 'Console');
    browserConsoleBtn.type = 'button';
    browserConsoleBtn.id = 'mcpw-browser-console-btn';
    browserConsoleBtn.hidden = true;
    const planBtn = el('button', 'mcpw-secondary-btn', 'Plan (AILANG)');
    planBtn.type = 'button';
    planBtn.id = 'mcpw-plan-btn';
    const runBtn = el('button', 'mcpw-primary-btn', 'Run');
    runBtn.type = 'submit';
    runBtn.id = 'mcpw-run-btn';
    formActions.appendChild(browserConsoleBtn);
    formActions.appendChild(planBtn);
    formActions.appendChild(runBtn);
    formCard.appendChild(formFieldsSlot);
    formCard.appendChild(formActions);

    // AILANG Plan & A2UI Output Slot
    const planSection = el('section', 'mcpw-section');
    planSection.id = 'mcpw-plan-section';
    planSection.hidden = true;
    const planSectionHead = el('div', 'mcpw-section-head');
    planSectionHead.appendChild(el('span', 'mcpw-section-kicker', 'AILANG Plan'));
    const planSlot = el('div', 'mcpw-plan-slot');
    planSlot.id = 'mcpw-plan-slot';
    planSection.appendChild(planSectionHead);
    planSection.appendChild(planSlot);

    // Live Connector Output Slot
    const outputSection = el('section', 'mcpw-section');
    outputSection.id = 'mcpw-output-section';
    outputSection.hidden = true;
    const outputHead = el('div', 'mcpw-section-head');
    const outputHeadLeft = el('div', 'mcpw-output-meta');
    outputHeadLeft.appendChild(el('span', 'mcpw-section-kicker', 'Connector Output'));
    const truthBadge = el('span', 'mcpw-claimed-badge', 'CLAIMED');
    const outputMetaText = el('span', 'mcpw-meta-mono', '');
    outputHeadLeft.appendChild(truthBadge);
    outputHeadLeft.appendChild(outputMetaText);

    const outputHeadRight = el('div', 'mcpw-output-tools');
    const viewToggleBtn = el('button', 'mcpw-ghost-btn', 'Raw JSON');
    viewToggleBtn.type = 'button';
    viewToggleBtn.hidden = true;
    const copyRefBtn = el('button', 'mcpw-ref-pill', '');
    copyRefBtn.type = 'button';
    copyRefBtn.id = 'mcpw-copy-ref-btn';
    copyRefBtn.hidden = true;
    const openStudioBtn = el('button', 'mcpw-ghost-btn', 'Open in Studio');
    openStudioBtn.type = 'button';
    openStudioBtn.id = 'mcpw-open-studio-btn';
    openStudioBtn.hidden = true;
    const askAIBtn = el('button', 'mcpw-ghost-btn', 'Ask AI');
    askAIBtn.type = 'button';
    askAIBtn.id = 'mcpw-ask-ai-btn';
    askAIBtn.hidden = true;
    const downloadLink = el('a', 'mcpw-ghost-btn', 'Download');
    downloadLink.hidden = true;
    outputHeadRight.appendChild(viewToggleBtn);
    outputHeadRight.appendChild(askAIBtn);
    outputHeadRight.appendChild(openStudioBtn);
    outputHeadRight.appendChild(copyRefBtn);
    outputHeadRight.appendChild(downloadLink);

    outputHead.appendChild(outputHeadLeft);
    outputHead.appendChild(outputHeadRight);
    const outputSlot = el('div', 'mcpw-output-slot');
    outputSlot.id = 'mcpw-output-slot';
    outputSection.appendChild(outputHead);
    outputSection.appendChild(outputSlot);

    mainCol.appendChild(setupCard);
    mainCol.appendChild(formCard);
    mainCol.appendChild(planSection);
    mainCol.appendChild(outputSection);

    // Sidebar: Recent Runs
    const sideHead = el('div', 'mcpw-side-head');
    sideHead.appendChild(el('span', 'mcpw-section-kicker', 'Recent Runs'));
    const refreshRunsBtn = el('button', 'mcpw-ghost-btn', 'Refresh');
    refreshRunsBtn.type = 'button';
    sideHead.appendChild(refreshRunsBtn);
    const runsSlot = el('div', 'mcpw-runs-slot');
    runsSlot.id = 'mcpw-runs-slot';
    sideCol.appendChild(sideHead);
    sideCol.appendChild(runsSlot);

    body.appendChild(mainCol);
    body.appendChild(sideCol);

    shell.appendChild(header);
    shell.appendChild(notice);
    shell.appendChild(body);

    // ── Rendering Helpers ──
    const currentSpec = () => APP_SPECS[state.activeApp] || null;
    const currentConnector = () => state.connectorsByName[state.activeApp] || null;

    const renderNotice = () => {
      if (!state.noticeText) {
        notice.hidden = true;
        return;
      }
      notice.hidden = false;
      notice.className = 'mcpw-notice ' + (state.noticeTone === 'error' ? 'is-error' : (state.noticeTone === 'warn' ? 'is-warn' : 'is-ok'));
      noticeMsg.textContent = state.noticeText;
    };

    const renderHeaderAndSetup = () => {
      const spec = currentSpec();
      if (!spec) return;
      titleEl.textContent = spec.title;
      subEl.textContent = spec.subtitle;

      const conn = currentConnector();
      const info = state.connectorsLoaded
        ? connectorStatusInfo(conn)
        : { ready: false, tone: 'setup', label: 'Checking…', detail: '' };

      statusPill.textContent = info.label;
      statusPill.className = `mcpw-status-pill is-${info.tone}`;
      statusPill.title = info.detail;
      browserConsoleBtn.hidden = state.activeApp !== 'browser';
      browserConsoleBtn.disabled = state.busy;

      if (state.connectorsLoaded && !info.ready) {
        setupCard.hidden = false;
        setupTitle.textContent = conn && conn.installed
          ? `${spec.title} credentials: ${info.label}`
          : `Install ${spec.title} connector`;
        setupDesc.textContent = info.detail;
        setupPre.textContent = (conn && conn.setup_hint) ? conn.setup_hint : spec.fallbackHint;
      } else {
        setupCard.hidden = true;
      }

      planBtn.disabled = state.busy;
      runBtn.disabled = state.busy;
      planBtn.textContent = state.busy && state.busyKind === 'plan' ? 'Planning…' : 'Plan (AILANG)';
      runBtn.textContent = state.busy && state.busyKind === 'run' ? spec.busyRunLabel : spec.runLabel;
    };

    const findInForm = (id) => {
      const walk = (n) => {
        for (const c of Array.from((n && n.children) || [])) {
          if (c.id === id) return c;
          const hit = walk(c);
          if (hit) return hit;
        }
        return null;
      };
      return walk(formFieldsSlot);
    };

    const renderBrowserDomains = () => {
      const box = findInForm('mcpw-browser-domains');
      if (!box) return;
      box.replaceChildren();
      const conn = state.connectorsByName.browser;
      const domains = conn && Array.isArray(conn.allowed_domains) ? conn.allowed_domains : [];
      const head = el('div', 'mcpw-browser-domains-head');
      const title = el('span', 'mcpw-browser-domains-title', 'Allowed domains');
      title.appendChild(el('span', 'mcpw-browser-domains-count', String(domains.length)));
      head.appendChild(title);
      const add = el('button', 'mcpw-ghost-btn', 'Allow a domain');
      add.type = 'button';
      add.id = 'mcpw-browser-allow-open';
      add.hidden = !(conn && conn.installed);
      add.addEventListener('click', () => openAllowCard('', false));
      head.appendChild(add);
      box.appendChild(head);
      const chips = el('div', 'mcpw-browser-domain-chips');
      for (const d of domains) {
        const wild = String(d).startsWith('*.');
        const chip = el(wild ? 'span' : 'button', 'mcpw-domain-chip' + (wild ? ' is-wildcard' : ''), d);
        if (!wild) {
          chip.type = 'button';
          chip.title = 'Open ' + d;
          chip.addEventListener('click', () => navigateBrowser(normalizeBrowserAddressInput(d)));
        }
        chips.appendChild(chip);
      }
      if (!domains.length) {
        chips.appendChild(el('span', 'mcpw-domain-empty', state.connectorsLoaded ? 'None. Every address is blocked.' : 'Checking…'));
      }
      box.appendChild(chips);
    };

    const openAllowCard = (domain, blocked) => {
      state.browserAllow = { open: true, blocked: Boolean(blocked), domain: String(domain || ''), wildcard: false, prep: null, busy: false, statusText: '', statusTone: '' };
      renderAllowCard();
    };

    const renderAllowCard = () => {
      const card = findInForm('mcpw-browser-allow-card');
      if (!card) return;
      const a = state.browserAllow;
      card.replaceChildren();
      card.hidden = !a.open;
      if (!a.open) return;
      const head = el('div', 'mcpw-browser-allow-head');
      head.appendChild(el('strong', 'mcpw-browser-allow-title', a.blocked ? 'This site is not allowed yet' : 'Allow a domain'));
      if (a.blocked) head.appendChild(el('span', 'mcpw-browser-allow-host', a.domain));
      card.appendChild(head);

      const controls = el('div', 'mcpw-browser-allow-controls');
      const actions = el('div', 'mcpw-browser-allow-actions');
      const go = el('button', 'mcpw-primary-btn', !a.prep ? 'Review' : (inWorldApp(win) ? 'Approve in browser with Touch ID →' : 'Approve with Passkey'));
      go.type = 'button';
      go.id = 'mcpw-browser-allow-go';
      go.disabled = a.busy;
      if (a.prep) {
        card.appendChild(el('p', 'mcpw-browser-allow-desc', 'The browser, here and in running agent sessions, will be able to open:'));
        controls.appendChild(el('span', 'mcpw-browser-allow-preview', a.prep.domains.join('   ')));
        go.addEventListener('click', confirmAllowDomain);
      } else {
        if (!a.blocked) {
          const input = el('input', 'mcpw-input');
          input.type = 'text';
          input.id = 'mcpw-browser-allow-domain';
          input.setAttribute('aria-label', 'Domain');
          input.placeholder = 'example.com';
          input.value = a.domain;
          input.addEventListener('input', () => { a.domain = input.value; });
          // The card sits inside the address bar's form, so Enter must not submit that.
          input.addEventListener('keydown', (ev) => {
            if (ev.key !== 'Enter') return undefined;
            ev.preventDefault();
            return prepareAllowDomain();
          });
          controls.appendChild(input);
        }
        const label = el('label', 'mcpw-browser-allow-check');
        const box = el('input');
        box.type = 'checkbox';
        box.id = 'mcpw-browser-allow-wildcard';
        box.checked = a.wildcard;
        box.addEventListener('change', () => { a.wildcard = Boolean(box.checked); });
        label.appendChild(box);
        label.appendChild(el('span', '', 'Include all its subdomains'));
        controls.appendChild(label);
        go.addEventListener('click', prepareAllowDomain);
      }
      card.appendChild(controls);
      actions.appendChild(go);
      const cancel = el('button', 'mcpw-ghost-btn', 'Cancel');
      cancel.type = 'button';
      cancel.disabled = a.busy && !inWorldApp(win);
      cancel.addEventListener('click', () => { a.open = false; renderAllowCard(); });
      actions.appendChild(cancel);
      card.appendChild(actions);
      if (a.statusText) {
        card.appendChild(el('p', 'mcpw-browser-allow-status' + (a.statusTone ? ' is-' + a.statusTone : ''), a.statusText));
      }
    };

    const postAllowDomain = async (body) => {
      const resp = await win.fetch(CONNECTOR_ALLOW_DOMAIN_URL, {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ v: 1, ...body }),
      });
      const data = await resp.json().catch(() => null);
      if (!resp.ok || !data) {
        throw new Error((data && (data.reason || data.error)) || `Allow domain failed (${resp.status})`);
      }
      return data;
    };

    const runAllowStep = async (step) => {
      const a = state.browserAllow;
      if (a.busy) return;
      a.busy = true;
      a.statusText = '';
      renderAllowCard();
      try {
        await step(a);
      } catch (err) {
        // A challenge is used once, so any failure goes back to Review.
        a.prep = null;
        a.statusTone = 'error';
        a.statusText = (err && err.message) ? err.message : 'Could not allow this domain';
      } finally {
        a.busy = false;
        renderAllowCard();
      }
    };

    const prepareAllowDomain = () => runAllowStep(async (a) => {
      const prep = await postAllowDomain({ action: 'prepare', connector: 'browser', domain: domainFromInput(a.domain), wildcard: a.wildcard });
      if (!Array.isArray(prep.domains) || prep.domains.length === 0) throw new Error('The server named no domain to allow');
      a.prep = prep;
    });

    // approveInBrowser opens the same request in the system browser, then waits for
    // the domains to appear. The browser prepares and signs its own challenge.
    const approveInBrowser = async (a) => {
      const query = new URLSearchParams({ allow_domain: domainFromInput(a.domain) });
      if (a.wildcard) query.set('subdomains', '1');
      query.set('world_open_browser', '1');
      const wanted = a.prep.domains;
      a.busy = true;
      a.statusTone = '';
      a.statusText = 'Opened in your browser. Approve there with Touch ID; this page updates by itself.';
      renderAllowCard();
      win.location.href = `${win.location.origin}/surface?${query}#apps/browser`;
      for (let i = 0; i < 150; i++) {
        await new Promise((done) => win.setTimeout(done, 2000));
        if (state.browserAllow !== a || !a.open) return false;
        await loadConnectors();
        const conn = state.connectorsByName.browser;
        const have = conn && Array.isArray(conn.allowed_domains) ? conn.allowed_domains : [];
        if (wanted.every(d => have.includes(d))) {
          a.busy = false;
          a.open = false;
          renderAllowCard();
          return true;
        }
      }
      a.busy = false;
      a.prep = null;
      a.statusTone = 'error';
      a.statusText = 'Not approved in the browser within five minutes. Review it again to retry.';
      renderAllowCard();
      return false;
    };

    // A link from World.app carries the request here; the person still reviews and signs.
    const openLinkedAllowCard = () => {
      if (inWorldApp(win) || !win.location || state.activeApp !== 'browser') return;
      const query = new URLSearchParams(win.location.search || '');
      const domain = query.get('allow_domain');
      if (!domain) return;
      if (win.history && win.history.replaceState) win.history.replaceState(null, '', '/surface#apps/browser');
      openAllowCard(domain, false);
      state.browserAllow.wildcard = query.get('subdomains') === '1';
      prepareAllowDomain();
    };

    const confirmAllowDomain = async () => {
      let allowed = false;
      if (inWorldApp(win)) {
        if (state.browserAllow.busy) return;
        if (await approveInBrowser(state.browserAllow)) await afterDomainAllowed();
        return;
      }
      await runAllowStep(async (a) => {
        const webauthn = await signApprovalAssertionWithPasskey(a.prep, win);
        await postAllowDomain({ action: 'confirm', challenge: a.prep.challenge, webauthn });
        allowed = true;
        a.open = false;
      });
      if (allowed) await afterDomainAllowed();
    };

    const afterDomainAllowed = async () => {
      const retry = state.browserAllow.blocked;
      await loadConnectors();
      if (state.activeApp !== 'browser') return;
      state.noticeTone = 'ok';
      state.noticeText = 'Domain allowed.';
      renderNotice();
      if (retry) await handleRunSubmit();
    };

    const navigateBrowser = (url) => {
      state.forms.browser.url = url;
      state.forms.browser.tool = 'browser_snapshot';
      const input = findInForm('mcpw-browser-url');
      if (input) input.value = url;
      return handleRunSubmit();
    };

    const renderFormFields = () => {
      const slug = state.activeApp;
      formFieldsSlot.replaceChildren();
      if (slug === 'analytics') {
        const f = state.forms.analytics;
        const row1 = el('div', 'mcpw-field-row');

        const toolGroup = el('label', 'mcpw-field mcpw-field-compact');
        toolGroup.appendChild(el('span', 'mcpw-label', 'Action'));
        const toolSel = el('select', 'mcpw-select');
        toolSel.id = 'mcpw-ga-tool';
        for (const item of GA_TOOL_OPTIONS) {
          const opt = el('option', '', item.label);
          opt.value = item.value;
          toolSel.appendChild(opt);
        }
        toolSel.value = f.tool || 'run_report';
        toolSel.addEventListener('change', () => { f.tool = toolSel.value; });
        toolGroup.appendChild(toolSel);

        const propGroup = el('label', 'mcpw-field');
        propGroup.appendChild(el('span', 'mcpw-label', 'GA4 Property ID'));
        const propInput = el('input', 'mcpw-input');
        propInput.type = 'text';
        propInput.id = 'mcpw-ga-property';
        propInput.placeholder = '123456789 (run List accounts to discover)';
        propInput.value = f.propertyId || '';
        propInput.addEventListener('input', () => { f.propertyId = propInput.value; });
        propGroup.appendChild(propInput);

        const limGroup = el('label', 'mcpw-field mcpw-field-compact');
        limGroup.appendChild(el('span', 'mcpw-label', 'Row limit'));
        const limSel = el('select', 'mcpw-select');
        limSel.id = 'mcpw-ga-limit';
        for (const n of BQ_LIMIT_OPTIONS) {
          const opt = el('option', '', `${n} rows`);
          opt.value = String(n);
          limSel.appendChild(opt);
        }
        limSel.value = String(f.limit || 100);
        limSel.addEventListener('change', () => { f.limit = Number(limSel.value) || 100; });
        limGroup.appendChild(limSel);

        row1.appendChild(toolGroup);
        row1.appendChild(propGroup);
        row1.appendChild(limGroup);

        const row2 = el('div', 'mcpw-field-row');
        const startGroup = el('label', 'mcpw-field mcpw-field-compact');
        startGroup.appendChild(el('span', 'mcpw-label', 'Start date'));
        const startSel = el('select', 'mcpw-select');
        startSel.id = 'mcpw-ga-start';
        for (const preset of GA_DATE_PRESETS) {
          const opt = el('option', '', preset);
          opt.value = preset;
          startSel.appendChild(opt);
        }
        startSel.value = f.startDate || '7daysAgo';
        startSel.addEventListener('change', () => { f.startDate = startSel.value; });
        startGroup.appendChild(startSel);

        const endGroup = el('label', 'mcpw-field mcpw-field-compact');
        endGroup.appendChild(el('span', 'mcpw-label', 'End date'));
        const endInput = el('input', 'mcpw-input');
        endInput.type = 'text';
        endInput.id = 'mcpw-ga-end';
        endInput.placeholder = 'today';
        endInput.value = f.endDate || 'today';
        endInput.addEventListener('input', () => { f.endDate = endInput.value; });
        endGroup.appendChild(endInput);

        const metGroup = el('label', 'mcpw-field');
        metGroup.appendChild(el('span', 'mcpw-label', 'Metrics (comma-separated, 1..10)'));
        const metInput = el('input', 'mcpw-input');
        metInput.type = 'text';
        metInput.id = 'mcpw-ga-metrics';
        metInput.placeholder = 'activeUsers, sessions';
        metInput.value = f.metrics || '';
        metInput.addEventListener('input', () => { f.metrics = metInput.value; });
        metGroup.appendChild(metInput);

        const dimGroup = el('label', 'mcpw-field');
        dimGroup.appendChild(el('span', 'mcpw-label', 'Dimensions (comma-separated, 0..9)'));
        const dimInput = el('input', 'mcpw-input');
        dimInput.type = 'text';
        dimInput.id = 'mcpw-ga-dimensions';
        dimInput.placeholder = 'pagePath';
        dimInput.value = f.dimensions || '';
        dimInput.addEventListener('input', () => { f.dimensions = dimInput.value; });
        dimGroup.appendChild(dimInput);

        row2.appendChild(startGroup);
        row2.appendChild(endGroup);
        row2.appendChild(metGroup);
        row2.appendChild(dimGroup);

        formFieldsSlot.appendChild(row1);
        formFieldsSlot.appendChild(row2);
        return;
      }
      if (slug === 'blender') {
        const f = state.forms.blender;
        const row1 = el('div', 'mcpw-field-row');

        const toolGroup = el('label', 'mcpw-field mcpw-field-compact');
        toolGroup.appendChild(el('span', 'mcpw-label', 'Action'));
        const toolSel = el('select', 'mcpw-select');
        toolSel.id = 'mcpw-blender-tool';
        for (const item of BLENDER_TOOL_OPTIONS) {
          const opt = el('option', '', item.label);
          opt.value = item.value;
          toolSel.appendChild(opt);
        }
        toolSel.value = f.tool || 'get_scene_info';
        toolSel.addEventListener('change', () => {
          f.tool = toolSel.value;
          if (f.tool === 'export_glb' && !String(f.outputName || '').toLowerCase().endsWith('.glb')) {
            f.outputName = 'scene.glb';
          } else if (f.tool === 'render_scene' && String(f.outputName || '').toLowerCase().endsWith('.glb')) {
            f.outputName = 'render.png';
          }
          renderFormFields();
        });
        toolGroup.appendChild(toolSel);

        const objGroup = el('label', 'mcpw-field');
        objGroup.appendChild(el('span', 'mcpw-label', 'Object name'));
        const objInput = el('input', 'mcpw-input');
        objInput.type = 'text';
        objInput.id = 'mcpw-blender-object';
        objInput.placeholder = f.tool === 'get_object_info' ? 'Camera or Hero_Mesh (required)' : 'Optional (blank = whole scene)';
        objInput.value = f.objectName || '';
        objInput.addEventListener('input', () => { f.objectName = objInput.value; });
        objGroup.appendChild(objInput);

        const outGroup = el('label', 'mcpw-field mcpw-field-compact');
        outGroup.appendChild(el('span', 'mcpw-label', 'Output file'));
        const outInput = el('input', 'mcpw-input');
        outInput.type = 'text';
        outInput.id = 'mcpw-blender-output';
        outInput.placeholder = f.tool === 'export_glb' ? 'scene.glb' : 'render.png';
        outInput.value = f.outputName || (f.tool === 'export_glb' ? 'scene.glb' : 'render.png');
        outInput.addEventListener('input', () => { f.outputName = outInput.value; });
        outGroup.appendChild(outInput);

        row1.appendChild(toolGroup);
        row1.appendChild(objGroup);
        row1.appendChild(outGroup);

        const row2 = el('div', 'mcpw-field-row');
        const engGroup = el('label', 'mcpw-field mcpw-field-compact');
        engGroup.appendChild(el('span', 'mcpw-label', 'Engine'));
        const engSel = el('select', 'mcpw-select');
        engSel.id = 'mcpw-blender-engine';
        for (const eng of BLENDER_ENGINE_OPTIONS) {
          const opt = el('option', '', eng);
          opt.value = eng;
          engSel.appendChild(opt);
        }
        engSel.value = f.engine || 'BLENDER_EEVEE_NEXT';
        engSel.addEventListener('change', () => { f.engine = engSel.value; });
        engGroup.appendChild(engSel);

        const wGroup = el('label', 'mcpw-field mcpw-field-compact');
        wGroup.appendChild(el('span', 'mcpw-label', 'Width (64..2048)'));
        const wInput = el('input', 'mcpw-input');
        wInput.type = 'number';
        wInput.id = 'mcpw-blender-width';
        wInput.value = String(f.width || 1024);
        wInput.addEventListener('input', () => { f.width = Number(wInput.value) || 1024; });
        wGroup.appendChild(wInput);

        const hGroup = el('label', 'mcpw-field mcpw-field-compact');
        hGroup.appendChild(el('span', 'mcpw-label', 'Height (64..2048)'));
        const hInput = el('input', 'mcpw-input');
        hInput.type = 'number';
        hInput.id = 'mcpw-blender-height';
        hInput.value = String(f.height || 768);
        hInput.addEventListener('input', () => { f.height = Number(hInput.value) || 768; });
        hGroup.appendChild(hInput);

        const smpGroup = el('label', 'mcpw-field mcpw-field-compact');
        smpGroup.appendChild(el('span', 'mcpw-label', 'Samples (1..128)'));
        const smpInput = el('input', 'mcpw-input');
        smpInput.type = 'number';
        smpInput.id = 'mcpw-blender-samples';
        smpInput.value = String(f.samples || 32);
        smpInput.addEventListener('input', () => { f.samples = Number(smpInput.value) || 32; });
        smpGroup.appendChild(smpInput);

        const vpGroup = el('label', 'mcpw-field mcpw-field-compact');
        vpGroup.appendChild(el('span', 'mcpw-label', 'Viewport px'));
        const vpInput = el('input', 'mcpw-input');
        vpInput.type = 'number';
        vpInput.id = 'mcpw-blender-max-size';
        vpInput.value = String(f.maxSize || 800);
        vpInput.addEventListener('input', () => { f.maxSize = Number(vpInput.value) || 800; });
        vpGroup.appendChild(vpInput);

        row2.appendChild(engGroup);
        row2.appendChild(wGroup);
        row2.appendChild(hGroup);
        row2.appendChild(smpGroup);
        row2.appendChild(vpGroup);

        formFieldsSlot.appendChild(row1);
        formFieldsSlot.appendChild(row2);
        return;
      }

      if (slug === 'bigquery') {
        const f = state.forms.bigquery;
        const sqlGroup = el('label', 'mcpw-field');
        sqlGroup.appendChild(el('span', 'mcpw-label', 'Read-only SQL'));
        const ta = el('textarea', 'mcpw-textarea');
        ta.id = 'mcpw-bq-sql';
        ta.rows = 4;
        ta.placeholder = 'SELECT ... FROM dataset.table';
        ta.value = f.sql;
        ta.addEventListener('input', () => { f.sql = ta.value; });
        sqlGroup.appendChild(ta);

        const row = el('div', 'mcpw-field-row');
        const limGroup = el('label', 'mcpw-field mcpw-field-compact');
        limGroup.appendChild(el('span', 'mcpw-label', 'Row limit'));
        const sel = el('select', 'mcpw-select');
        sel.id = 'mcpw-bq-limit';
        for (const n of BQ_LIMIT_OPTIONS) {
          const opt = el('option', '', `${n} rows`);
          opt.value = String(n);
          sel.appendChild(opt);
        }
        sel.value = String(f.limit || 100);
        sel.addEventListener('change', () => { f.limit = Number(sel.value) || 100; });
        limGroup.appendChild(sel);
        row.appendChild(limGroup);

        formFieldsSlot.appendChild(sqlGroup);
        formFieldsSlot.appendChild(row);
        return;
      }

      if (slug === 'sentry') {
        const f = state.forms.sentry;
        const row = el('div', 'mcpw-field-row');

        const orgGroup = el('label', 'mcpw-field');
        orgGroup.appendChild(el('span', 'mcpw-label', 'Organization slug'));
        const orgInput = el('input', 'mcpw-input');
        orgInput.type = 'text';
        orgInput.id = 'mcpw-sentry-org';
        orgInput.placeholder = 'auto-detect (or org slug)';
        orgInput.value = f.org || '';
        orgInput.addEventListener('input', () => { f.org = orgInput.value; });
        orgGroup.appendChild(orgInput);

        const projGroup = el('label', 'mcpw-field');
        projGroup.appendChild(el('span', 'mcpw-label', 'Project slug'));
        const projInput = el('input', 'mcpw-input');
        projInput.type = 'text';
        projInput.id = 'mcpw-sentry-project';
        projInput.placeholder = 'optional project slug';
        projInput.value = f.project || '';
        projInput.addEventListener('input', () => { f.project = projInput.value; });
        projGroup.appendChild(projInput);

        const lvlGroup = el('label', 'mcpw-field mcpw-field-compact');
        lvlGroup.appendChild(el('span', 'mcpw-label', 'Level'));
        const lvlSel = el('select', 'mcpw-select');
        lvlSel.id = 'mcpw-sentry-level';
        for (const lvl of SENTRY_LEVEL_OPTIONS) {
          const opt = el('option', '', lvl);
          opt.value = lvl;
          lvlSel.appendChild(opt);
        }
        lvlSel.value = f.level || 'error';
        lvlSel.addEventListener('change', () => { f.level = lvlSel.value; });
        lvlGroup.appendChild(lvlSel);

        row.appendChild(orgGroup);
        row.appendChild(projGroup);
        row.appendChild(lvlGroup);

        const qGroup = el('label', 'mcpw-field');
        qGroup.appendChild(el('span', 'mcpw-label', 'Search query'));
        const qInput = el('input', 'mcpw-input');
        qInput.type = 'text';
        qInput.id = 'mcpw-sentry-query';
        qInput.placeholder = 'is:unresolved';
        qInput.value = f.query;
        qInput.addEventListener('input', () => { f.query = qInput.value; });
        qGroup.appendChild(qInput);

        formFieldsSlot.appendChild(row);
        formFieldsSlot.appendChild(qGroup);
        return;
      }

      if (slug === 'browser') {
        const f = state.forms.browser;
        f.tool = 'browser_snapshot';
        const bar = el('label', 'mcpw-browser-addressbar');
        bar.appendChild(el('span', 'mcpw-browser-lock', 'Confined'));
        const urlInput = el('input', 'mcpw-browser-url-input');
        urlInput.type = 'text';
        urlInput.id = 'mcpw-browser-url';
        urlInput.setAttribute('aria-label', 'Address');
        urlInput.setAttribute('inputmode', 'url');
        urlInput.setAttribute('autocomplete', 'off');
        urlInput.setAttribute('spellcheck', 'false');
        urlInput.placeholder = 'Enter an address, e.g. sunholo.com';
        urlInput.value = f.url;
        urlInput.addEventListener('input', () => { f.url = urlInput.value; });
        bar.appendChild(urlInput);
        formFieldsSlot.appendChild(bar);

        const domains = el('div', 'mcpw-browser-domains');
        domains.id = 'mcpw-browser-domains';
        formFieldsSlot.appendChild(domains);
        const card = el('section', 'mcpw-browser-allow-card');
        card.id = 'mcpw-browser-allow-card';
        formFieldsSlot.appendChild(card);
        renderBrowserDomains();
        renderAllowCard();
        return;
      }

      if (slug === 'email') {
        const f = state.forms.email;
        const row = el('div', 'mcpw-field-row');

        const toolGroup = el('label', 'mcpw-field mcpw-field-compact');
        toolGroup.appendChild(el('span', 'mcpw-label', 'Mode'));
        const toolSel = el('select', 'mcpw-select');
        toolSel.id = 'mcpw-email-tool';
        for (const item of EMAIL_TOOL_OPTIONS) {
          const opt = el('option', '', item.label);
          opt.value = item.value;
          toolSel.appendChild(opt);
        }
        toolSel.value = f.tool || 'email_search';
        toolSel.addEventListener('change', () => { f.tool = toolSel.value; });
        toolGroup.appendChild(toolSel);

        const qGroup = el('label', 'mcpw-field');
        qGroup.appendChild(el('span', 'mcpw-label', 'Query / filter'));
        const qInput = el('input', 'mcpw-input');
        qInput.type = 'text';
        qInput.id = 'mcpw-email-query';
        qInput.placeholder = 'from:alice@example.com or topic / PDF phrase';
        qInput.value = f.query;
        qInput.addEventListener('input', () => { f.query = qInput.value; });
        qGroup.appendChild(qInput);

        row.appendChild(toolGroup);
        row.appendChild(qGroup);
        formFieldsSlot.appendChild(row);
        return;
      }

      if (slug === 'gcs') {
        const f = state.forms.gcs;
        const row1 = el('div', 'mcpw-field-row');

        const toolGroup = el('label', 'mcpw-field mcpw-field-compact');
        toolGroup.appendChild(el('span', 'mcpw-label', 'Action'));
        const toolSel = el('select', 'mcpw-select');
        toolSel.id = 'mcpw-gcs-tool';
        for (const item of GCS_TOOL_OPTIONS) {
          const opt = el('option', '', item.label);
          opt.value = item.value;
          toolSel.appendChild(opt);
        }
        toolSel.value = f.tool || 'list_buckets';
        toolSel.addEventListener('change', () => { f.tool = toolSel.value; });
        toolGroup.appendChild(toolSel);

        const projGroup = el('label', 'mcpw-field');
        projGroup.appendChild(el('span', 'mcpw-label', 'GCP Project ID (for list_buckets)'));
        const projInput = el('input', 'mcpw-input');
        projInput.type = 'text';
        projInput.id = 'mcpw-gcs-project';
        projInput.placeholder = 'my-gcp-project';
        projInput.value = f.projectId;
        projInput.addEventListener('input', () => { f.projectId = projInput.value; });
        projGroup.appendChild(projInput);

        row1.appendChild(toolGroup);
        row1.appendChild(projGroup);

        const row2 = el('div', 'mcpw-field-row');
        const bGroup = el('label', 'mcpw-field');
        bGroup.appendChild(el('span', 'mcpw-label', 'Bucket name'));
        const bInput = el('input', 'mcpw-input');
        bInput.type = 'text';
        bInput.id = 'mcpw-gcs-bucket';
        bInput.placeholder = 'my-bucket';
        bInput.value = f.bucket;
        bInput.addEventListener('input', () => { f.bucket = bInput.value; });
        bGroup.appendChild(bInput);

        const oGroup = el('label', 'mcpw-field');
        oGroup.appendChild(el('span', 'mcpw-label', 'Prefix or object path'));
        const oInput = el('input', 'mcpw-input');
        oInput.type = 'text';
        oInput.id = 'mcpw-gcs-object';
        oInput.placeholder = 'reports/2026/summary.md';
        oInput.value = f.object;
        oInput.addEventListener('input', () => { f.object = oInput.value; });
        oGroup.appendChild(oInput);

        row2.appendChild(bGroup);
        row2.appendChild(oGroup);

        formFieldsSlot.appendChild(row1);
        formFieldsSlot.appendChild(row2);
        return;
      }

      if (slug === 'docs') {
        const f = state.forms.docs;
        const row = el('div', 'mcpw-field-row');

        const qGroup = el('label', 'mcpw-field');
        qGroup.appendChild(el('span', 'mcpw-label', 'Gemini API / SDK query'));
        const qInput = el('input', 'mcpw-input');
        qInput.type = 'text';
        qInput.id = 'mcpw-docs-query';
        qInput.placeholder = 'generateContent structured output';
        qInput.value = f.query;
        qInput.addEventListener('input', () => { f.query = qInput.value; });
        qGroup.appendChild(qInput);

        const langGroup = el('label', 'mcpw-field mcpw-field-compact');
        langGroup.appendChild(el('span', 'mcpw-label', 'Language'));
        const langSel = el('select', 'mcpw-select');
        langSel.id = 'mcpw-docs-lang';
        for (const item of DOCS_LANG_OPTIONS) {
          const opt = el('option', '', item.label);
          opt.value = item.value;
          langSel.appendChild(opt);
        }
        langSel.value = f.language || '';
        langSel.addEventListener('change', () => { f.language = langSel.value; });
        langGroup.appendChild(langSel);

        row.appendChild(qGroup);
        row.appendChild(langGroup);
        formFieldsSlot.appendChild(row);
        return;
      }

      if (slug === 'github') {
        const f = state.forms.github;
        const row1 = el('div', 'mcpw-field-row');

        const toolGroup = el('label', 'mcpw-field mcpw-field-compact');
        toolGroup.appendChild(el('span', 'mcpw-label', 'Action'));
        const toolSel = el('select', 'mcpw-select');
        toolSel.id = 'mcpw-github-tool';
        for (const item of GITHUB_TOOL_OPTIONS) {
          const opt = el('option', '', item.label);
          opt.value = item.value;
          toolSel.appendChild(opt);
        }
        toolSel.value = f.tool || 'list_issues';
        toolSel.addEventListener('change', () => { f.tool = toolSel.value; });
        toolGroup.appendChild(toolSel);

        const ownerGroup = el('label', 'mcpw-field');
        ownerGroup.appendChild(el('span', 'mcpw-label', 'Owner'));
        const ownerInput = el('input', 'mcpw-input');
        ownerInput.type = 'text';
        ownerInput.id = 'mcpw-github-owner';
        ownerInput.placeholder = 'sunholo-data';
        ownerInput.value = f.owner;
        ownerInput.addEventListener('input', () => { f.owner = ownerInput.value; });
        ownerGroup.appendChild(ownerInput);

        const repoGroup = el('label', 'mcpw-field');
        repoGroup.appendChild(el('span', 'mcpw-label', 'Repo'));
        const repoInput = el('input', 'mcpw-input');
        repoInput.type = 'text';
        repoInput.id = 'mcpw-github-repo';
        repoInput.placeholder = 'ailang-world';
        repoInput.value = f.repo;
        repoInput.addEventListener('input', () => { f.repo = repoInput.value; });
        repoGroup.appendChild(repoInput);

        row1.appendChild(toolGroup);
        row1.appendChild(ownerGroup);
        row1.appendChild(repoGroup);

        const row2 = el('div', 'mcpw-field-row');
        const stGroup = el('label', 'mcpw-field mcpw-field-compact');
        stGroup.appendChild(el('span', 'mcpw-label', 'State'));
        const stSel = el('select', 'mcpw-select');
        stSel.id = 'mcpw-github-state';
        for (const st of GITHUB_STATE_OPTIONS) {
          const opt = el('option', '', st);
          opt.value = st;
          stSel.appendChild(opt);
        }
        stSel.value = f.state || 'open';
        stSel.addEventListener('change', () => { f.state = stSel.value; });
        stGroup.appendChild(stSel);

        const qGroup = el('label', 'mcpw-field');
        qGroup.appendChild(el('span', 'mcpw-label', 'Search query (for search actions)'));
        const qInput = el('input', 'mcpw-input');
        qInput.type = 'text';
        qInput.id = 'mcpw-github-query';
        qInput.placeholder = 'repo:sunholo-data/ailang-world is:open';
        qInput.value = f.query;
        qInput.addEventListener('input', () => { f.query = qInput.value; });
        qGroup.appendChild(qInput);

        row2.appendChild(stGroup);
        row2.appendChild(qGroup);

        formFieldsSlot.appendChild(row1);
        formFieldsSlot.appendChild(row2);
      }
    };

    const renderPlan = () => {
      const res = state.ailResultByApp[state.activeApp];
      if (!res) {
        planSection.hidden = true;
        planSlot.replaceChildren();
        return;
      }
      planSection.hidden = false;
      renderA2UICardsToDOM(planSlot, res.a2ui_cards, res.chain, res.summary_markdown, doc);
    };

    const renderOutput = () => {
      const out = state.callResultByApp[state.activeApp];
      if (!out) {
        outputSection.hidden = true;
        outputSlot.replaceChildren();
        return;
      }
      outputSection.hidden = false;
      truthBadge.textContent = out.truth || 'CLAIMED';

      const metaParts = [];
      if (out.tool) metaParts.push(out.tool);
      if (out.durationMS !== undefined && out.durationMS !== null) {
        const dur = formatDuration(out.durationMS);
        if (dur) metaParts.push(dur);
      }
      outputMetaText.textContent = metaParts.join(' · ');

      if (out.runRef) {
        copyRefBtn.hidden = false;
        copyRefBtn.setAttribute('data-run-ref', out.runRef);
        copyRefBtn.textContent = out.runRef.length > 56 ? out.runRef.slice(0, 55) + '…' : out.runRef;
        copyRefBtn.title = 'Copy ' + out.runRef;
        openStudioBtn.hidden = false;
        openStudioBtn.title = 'Open ' + (out.studioRef || out.runRef) + ' in Document Studio';
        askAIBtn.hidden = false;
        askAIBtn.title = 'Open this app\'s Assistant thread to render as A2UI or evolve this view';
      } else {
        copyRefBtn.hidden = true;
        openStudioBtn.hidden = true;
        askAIBtn.hidden = true;
      }

      const rawText = out.response || out.previewJSON || '';
      const isEmailApp = state.activeApp === 'email';
      const isDocsApp = state.activeApp === 'docs';
      const preferredDlUrl = (isDocsApp && state.outputMode === 'table' && out.downloadMdUrl)
        ? out.downloadMdUrl
        : out.downloadUrl;
      const preferredDlName = (isDocsApp && state.outputMode === 'table' && out.downloadMdUrl)
        ? (out.downloadMdName || 'output.md')
        : (out.downloadName || 'output.json');
      const safeDl = safeBlobHref(preferredDlUrl);
      if (safeDl) {
        downloadLink.hidden = false;
        downloadLink.setAttribute('href', safeDl);
        downloadLink.setAttribute('download', preferredDlName);
      } else {
        downloadLink.hidden = true;
      }

      const prov = extractConnectorProvenance(out.previewJSON || out.response || '', {
        connector: out.connector || state.activeApp || '',
        tool: out.tool || '',
        mode: out.mode || '',
        truth: out.truth || '',
        durationMS: out.durationMS,
        outputSHA256: out.outputSHA256 || '',
      });
      if (prov && prov.truth) {
        truthBadge.textContent = prov.truth;
      }
      const emailData = isEmailApp ? extractEmailSearchResults(rawText, { tool: out.tool }) : null;
      const docsData = isDocsApp ? extractDocsResults(rawText, {
        tool: out.tool,
        query: out.query || '',
        language: out.language || '',
      }) : null;
      const browserData = state.activeApp === 'browser' && out.tool === 'browser_snapshot' && rawText && !out.failed
        ? extractBrowserCaptureData(rawText, { url: out.url || '', screenshotUrl: out.screenshotUrl || '' })
        : null;
      const images = extractMCPImages(rawText);
      const capturedOutputs = Array.isArray(out.capturedOutputs) ? out.capturedOutputs : [];
      const creativeBlobImages = (state.activeApp === 'blender' && images.length === 0)
        ? capturedOutputs
          .filter(o => o && /^image\/(png|jpeg|webp)$/i.test(String(o.mime_type || '')) && safeInlineBlobHref(o.download_url || ''))
          .map(o => ({ src: safeInlineBlobHref(o.download_url || ''), alt: `${o.name || 'Blender render'}` }))
        : [];
      let a2uiCards = Array.isArray(out.a2uiCards) ? out.a2uiCards : [];
      let a2uiSummary = typeof out.summaryMarkdown === 'string' ? out.summaryMarkdown : '';
      if (a2uiCards.length === 0 && out.previewJSON) {
        try {
          const envDoc = JSON.parse(out.previewJSON);
          if (envDoc && Array.isArray(envDoc.a2ui_cards) && envDoc.a2ui_cards.length > 0) {
            a2uiCards = envDoc.a2ui_cards;
            if (!a2uiSummary && typeof envDoc.summary_markdown === 'string') {
              a2uiSummary = envDoc.summary_markdown;
            }
          }
        } catch (_) {}
      }
      const tab = emailData || docsData || a2uiCards.length > 0 ? null : extractTabularRows(rawText);
      const prettyText = formatPrettyOutput(rawText) || '';
      const isRichMarkdown = !emailData && !docsData && a2uiCards.length === 0 && !tab && images.length === 0 && creativeBlobImages.length === 0 && prettyText !== '' && prettyText[0] !== '{' && prettyText[0] !== '[';
      const hasRichView = Boolean(browserData || emailData || docsData || a2uiCards.length > 0 || tab || images.length > 0 || creativeBlobImages.length > 0 || (state.activeApp === 'blender' && capturedOutputs.length > 0) || isRichMarkdown);
      if (hasRichView) {
        viewToggleBtn.hidden = false;
        viewToggleBtn.textContent = state.outputMode === 'table'
          ? 'Raw JSON'
          : (emailData || tab || a2uiCards.length > 0 ? 'Table view' : 'Formatted view');
      } else {
        viewToggleBtn.hidden = true;
      }

      outputSlot.replaceChildren();
      if (state.outputMode === 'table' && state.activeApp === 'blender' && capturedOutputs.length > 0) {
        const strip = el('div', 'mcpw-artifact-strip');
        let chipCount = 0;
        for (const art of capturedOutputs) {
          const href = safeBlobHref(art.download_url || '');
          if (!href) continue;
          const chip = el('a', 'mcpw-artifact-chip');
          chip.setAttribute('href', href);
          chip.setAttribute('download', art.name || 'artifact');
          chip.setAttribute('data-creative-artifact', String(art.name || ''));
          const isGLB = /\.glb$/i.test(String(art.name || '')) || String(art.mime_type || '').toLowerCase() === 'model/gltf-binary';
          chip.appendChild(el('span', 'mcpw-artifact-kind', isGLB ? 'GLB 3D' : 'RENDER'));
          chip.appendChild(el('span', '', String(art.name || 'artifact')));
          const metaItems = [];
          if (typeof art.bytes === 'number' && art.bytes > 0) {
            metaItems.push(art.bytes >= 1024 ? `${(art.bytes / 1024).toFixed(1)} KB` : `${art.bytes} B`);
          }
          if (art.sha256) metaItems.push(String(art.sha256).slice(0, 8));
          if (metaItems.length > 0) {
            chip.appendChild(el('span', 'mcpw-artifact-meta', metaItems.join(' · ')));
          }
          chip.appendChild(el('span', 'mcpw-artifact-meta', '↓'));
          strip.appendChild(chip);
          chipCount += 1;
        }
        if (chipCount > 0) {
          outputSlot.appendChild(strip);
        }
      }
      if (state.outputMode === 'table' && browserData) {
        renderBrowserCaptureToDOM(outputSlot, browserData, doc, {
          onNavigate: navigateBrowser,
          capturedOutputs,
          onCopyRef: (ref) => {
            if (win.navigator && win.navigator.clipboard && win.navigator.clipboard.writeText) {
              win.navigator.clipboard.writeText(ref).catch(() => {});
            }
          },
        });
      } else if (state.outputMode === 'table' && emailData) {
        renderEmailResultsToDOM(outputSlot, emailData, doc);
      } else if (state.outputMode === 'table' && docsData) {
        renderDocsResultsToDOM(outputSlot, docsData, doc, win);
      } else if (state.outputMode === 'table' && (images.length > 0 || creativeBlobImages.length > 0)) {
        const gallery = el('div', 'mcpw-image-gallery');
        for (const imgObj of images) {
          const fig = el('figure', 'mcpw-image-card');
          const img = doc.createElement('img');
          img.className = 'mcpw-image';
          img.setAttribute('src', `data:${imgObj.mimeType};base64,${imgObj.data}`);
          img.setAttribute('alt', `${state.activeApp || 'MCP'} captured image`);
          fig.appendChild(img);
          gallery.appendChild(fig);
        }
        for (const blobImg of creativeBlobImages) {
          const fig = el('figure', 'mcpw-image-card');
          const img = doc.createElement('img');
          img.className = 'mcpw-image';
          img.setAttribute('src', blobImg.src);
          img.setAttribute('alt', blobImg.alt);
          fig.appendChild(img);
          gallery.appendChild(fig);
        }
        outputSlot.appendChild(gallery);
        if (a2uiCards.length > 0) {
          renderA2UICardsToDOM(outputSlot, a2uiCards, null, a2uiSummary, doc);
        } else if (prettyText && prettyText[0] !== '{' && prettyText[0] !== '[') {
          renderMarkdownOutputToDOM(outputSlot, prettyText, doc);
        }
      } else if (state.outputMode === 'table' && a2uiCards.length > 0) {
        renderA2UICardsToDOM(outputSlot, a2uiCards, null, a2uiSummary, doc);
      } else if (tab && state.outputMode === 'table') {
        const wrap = el('div', 'mcpw-table-wrap');
        const table = el('table', 'mcpw-table');
        const thead = el('thead');
        const trH = el('tr');
        for (const col of tab.columns) trH.appendChild(el('th', '', col));
        thead.appendChild(trH);
        table.appendChild(thead);
        const tbody = el('tbody');
        for (const row of tab.rows) {
          const tr = el('tr');
          for (const col of tab.columns) tr.appendChild(el('td', '', formatCell(row[col])));
          tbody.appendChild(tr);
        }
        table.appendChild(tbody);
        wrap.appendChild(table);
        outputSlot.appendChild(wrap);
      } else if (isRichMarkdown && state.outputMode === 'table') {
        renderMarkdownOutputToDOM(outputSlot, prettyText, doc);
      } else if (docsData) {
        const rawJsonText = formatRawJSONOutput(out.previewJSON || rawText);
        const pre = el('pre', 'mcpw-output-pre', rawJsonText || '(empty response)');
        outputSlot.appendChild(pre);
      } else {
        const pre = el('pre', 'mcpw-output-pre', prettyText || '(empty response)');
        outputSlot.appendChild(pre);
      }
      if (prov) {
        renderProvenanceFooterToDOM(outputSlot, prov, doc);
      }
    };

    const renderRecentRuns = () => {
      const slug = state.activeApp;
      const runs = state.runsByApp[slug] || [];
      runsSlot.replaceChildren();
      if (!runs.length) {
        runsSlot.appendChild(el('p', 'mcpw-runs-empty', 'No recorded runs yet. Every live connector call saves an immutable world/app-run/v1 record here.'));
        return;
      }
      const ul = el('ul', 'mcpw-runs-list');
      const selectedId = state.selectedRunIdByApp[slug] || '';
      for (const run of runs) {
        const li = el('li', 'mcpw-run-row' + (run.id === selectedId ? ' is-selected' : ''));
        const btn = el('button', 'mcpw-run-btn');
        btn.type = 'button';

        const top = el('div', 'mcpw-run-top');
        top.appendChild(el('span', 'mcpw-run-dot ' + (run.status === 'ok' ? 'is-ok' : 'is-err')));
        top.appendChild(el('span', 'mcpw-run-action', run.action || 'call'));
        top.appendChild(el('span', 'mcpw-run-dur', formatDuration(run.duration_ms)));

        const meta = el('div', 'mcpw-run-meta', `${formatRunTime(run.created_at)} · ${run.id}`);
        btn.appendChild(top);
        btn.appendChild(meta);
        btn.addEventListener('click', () => selectRun(run));
        li.appendChild(btn);

        const outFile = Array.isArray(run.outputs) && run.outputs[0] ? run.outputs[0] : null;
        const dlHref = outFile ? safeBlobHref(outFile.download_url) : '';
        if (dlHref) {
          const dl = el('a', 'mcpw-run-dl', '↓');
          dl.setAttribute('href', dlHref);
          dl.setAttribute('download', outFile.name || 'output.json');
          dl.setAttribute('aria-label', 'Download ' + (outFile.name || 'output.json'));
          dl.title = 'Download ' + (outFile.name || 'output.json');
          li.appendChild(dl);
        }
        ul.appendChild(li);
      }
      runsSlot.appendChild(ul);
    };

    const selectRun = (run) => {
      if (!run || typeof run !== 'object') return;
      const slug = isSupportedMCPApp(run.app) ? String(run.app).toLowerCase() : state.activeApp;
      if (!slug) return;
      const outputs = Array.isArray(run.outputs) ? run.outputs : [];
      const outFile = outputs.find(o => o && o.name && /\.json$/i.test(o.name)) || outputs[0] || null;
      const mdFile = outputs.find(o => o && o.name && /\.md$/i.test(o.name)) || null;
      const prov = extractConnectorProvenance(run.preview_json, {
        connector: slug,
        tool: run.action || '',
        truth: 'CLAIMED',
        durationMS: run.duration_ms,
        outputSHA256: outFile ? (outFile.sha256 || '') : '',
      });
      const runRef = outFile ? formatAppRunRef(slug, run.id, outFile.name) : '';
      const studioRef = (slug === 'docs' && mdFile && run.id)
        ? formatAppRunRef(slug, run.id, mdFile.name)
        : runRef;
      state.selectedRunIdByApp[slug] = run.id || '';
      state.callResultByApp[slug] = {
        connector: slug,
        tool: (prov && prov.tool) || run.action || '',
        mode: (prov && prov.mode) || '',
        truth: (prov && prov.truth) || 'CLAIMED',
        durationMS: run.duration_ms,
        query: '',
        language: '',
        screenshotUrl: (outputs.find(o => o && /^image\//.test(String(o.mime_type || ''))) || {}).download_url || '',
        capturedOutputs: outputs.filter(o => o && o.name && o.name !== 'output.json' && safeBlobHref(o.download_url || '')),
        runRef,
        studioRef,
        downloadUrl: outFile ? outFile.download_url : '',
        downloadName: outFile ? outFile.name : 'output.json',
        downloadMdUrl: mdFile ? mdFile.download_url : '',
        downloadMdName: mdFile ? mdFile.name : '',
        outputSHA256: outFile ? (outFile.sha256 || '') : '',
        failed: run.status === 'error',
        previewJSON: run.preview_json || run.error || '',
        response: run.preview_json || run.error || '',
      };
      if (run.status === 'error') {
        state.noticeTone = 'error';
        state.noticeText = run.error || 'Connector call failed';
        renderNotice();
      }
      renderOutput();
      renderRecentRuns();
    };

    // ── Network Actions (ALL credentials: 'omit', cache: 'no-store') ──
    const loadConnectors = async () => {
      if (typeof win.fetch !== 'function') return;
      try {
        const resp = await win.fetch(CONNECTORS_URL, {
          credentials: 'omit',
          cache: 'no-store',
        });
        if (!resp.ok) return;
        const data = await resp.json().catch(() => null);
        if (data && Array.isArray(data.connectors)) {
          const map = {};
          for (const c of data.connectors) {
            if (c && c.name) map[String(c.name).toLowerCase()] = c;
          }
          state.connectorsByName = map;
          state.connectorsLoaded = true;
          renderHeaderAndSetup();
          renderBrowserDomains();
        }
      } catch (_) {}
    };

    const loadRecentRuns = async (slug) => {
      const target = String(slug || state.activeApp || '').trim().toLowerCase();
      if (!isSupportedMCPApp(target) || typeof win.fetch !== 'function') return;
      try {
        const resp = await win.fetch(`${APP_RUNS_BASE_URL}?app=${encodeURIComponent(target)}&limit=10`, {
          credentials: 'omit',
          cache: 'no-store',
        });
        if (!resp.ok) return;
        const data = await resp.json().catch(() => null);
        if (data && Array.isArray(data.runs)) {
          state.runsByApp[target] = data.runs;
          state.runsLoadedByApp[target] = true;
          if (state.activeApp === target) renderRecentRuns();
        }
      } catch (_) {}
    };

    const runAILPlan = async (slug) => {
      const target = String(slug || state.activeApp || '').trim().toLowerCase();
      const payload = buildAILRequest(target, state.forms[target]);
      if (!payload) return { ok: false, error: 'Unsupported app' };
      const resp = await win.fetch(RUN_AIL_URL, {
        method: 'POST',
        credentials: 'omit',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      });
      const data = await resp.json().catch(() => null);
      if (!resp.ok || !data) {
        return {
          ok: false,
          error: (data && (data.reason || data.error)) || `AILANG plan failed (${resp.status})`,
        };
      }
      const res = data.result || data;
      if (!res.ok) {
        return {
          ok: false,
          error: res.error || 'AILANG policy rejected this request',
          result: res,
        };
      }
      state.ailResultByApp[target] = res;
      if (state.activeApp === target) renderPlan();
      return { ok: true, result: res };
    };

    const handlePlanClick = async () => {
      if (state.busy || !isSupportedMCPApp(state.activeApp)) return;
      state.busy = true;
      state.busyKind = 'plan';
      state.noticeText = '';
      renderNotice();
      renderHeaderAndSetup();
      try {
        const res = await runAILPlan(state.activeApp);
        if (!res.ok) {
          state.noticeTone = 'error';
          state.noticeText = res.error;
          renderNotice();
        }
      } catch (err) {
        state.noticeTone = 'error';
        state.noticeText = (err && err.message) ? err.message : 'Network error running AILANG plan';
        renderNotice();
      } finally {
        state.busy = false;
        state.busyKind = '';
        renderHeaderAndSetup();
      }
    };

    const handleRunSubmit = async (ev) => {
      if (ev && typeof ev.preventDefault === 'function') ev.preventDefault();
      const slug = state.activeApp;
      if (state.busy || !isSupportedMCPApp(slug)) return;
      state.busy = true;
      state.busyKind = 'run';
      state.noticeText = '';
      renderNotice();
      renderHeaderAndSetup();
      try {
        // Step 1: Always validate via live AILANG first.
        const planned = await runAILPlan(slug);
        if (!planned.ok) {
          state.noticeTone = 'error';
          state.noticeText = planned.error;
          renderNotice();
          return;
        }

        // Step 2: Ensure connector status is known.
        if (!state.connectorsLoaded) {
          await loadConnectors();
        }
        const status = connectorStatusInfo(state.connectorsByName[slug]);
        if (!status.ready) {
          state.noticeTone = 'warn';
          state.noticeText = `Validated in AILANG. ${status.detail}`;
          renderNotice();
          renderHeaderAndSetup();
          return;
        }

        // Step 3: Invoke generic read-only connector bridge.
        const callPayload = buildConnectorCallRequest(slug, state.forms[slug], planned.result);
        const resp = await win.fetch(CONNECTOR_CALL_URL, {
          method: 'POST',
          credentials: 'omit',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(callPayload),
        });
        const data = await resp.json().catch(() => null);
        if (!resp.ok || !data) {
          state.noticeTone = 'error';
          state.noticeText = (data && (data.reason || data.error)) || `Connector call failed (${resp.status})`;
          renderNotice();
          return;
        }
        if (data.run && data.run.status === 'error') {
          state.noticeTone = 'error';
          state.noticeText = data.error || data.run.error || 'Connector call returned an error';
          const blockedHost = slug === 'browser' ? extractBlockedBrowserHost(data, state.forms.browser.url) : '';
          if (blockedHost) {
            state.noticeText = '';
            openAllowCard(blockedHost, true);
          }
          renderNotice();
          await loadConnectors();
          await loadRecentRuns(slug);
          return;
        }

        if (slug === 'browser') {
          state.browserAllow.open = false;
          renderAllowCard();
        }
        const outputs = (data.run && Array.isArray(data.run.outputs)) ? data.run.outputs : [];
        const outArt = outputs.find(o => o && o.name && /\.json$/i.test(o.name)) || outputs[0] || null;
        const mdArt = outputs.find(o => o && o.name && /\.md$/i.test(o.name)) || null;
        const runRef = data.run_ref || (outArt && data.run ? formatAppRunRef(slug, data.run.id, outArt.name) : '');
        const studioRef = (slug === 'docs' && mdArt && data.run && data.run.id)
          ? formatAppRunRef(slug, data.run.id, mdArt.name)
          : runRef;
        const callArgs = (callPayload && callPayload.args && typeof callPayload.args === 'object') ? callPayload.args : {};
        state.selectedRunIdByApp[slug] = (data.run && data.run.id) || '';
        state.callResultByApp[slug] = {
          connector: data.connector || slug,
          tool: data.tool || callPayload.tool,
          mode: data.mode || '',
          truth: data.truth || 'CLAIMED',
          durationMS: data.run ? data.run.duration_ms : 0,
          query: String(callArgs.query || callArgs.chunk_id || '').trim(),
          language: String(callArgs.language || '').trim(),
          url: String(callArgs.url || '').trim(),
          screenshotUrl: (outputs.find(o => o && /^image\//.test(String(o.mime_type || ''))) || {}).download_url || '',
          capturedOutputs: outputs.filter(o => o && o.name && o.name !== 'output.json' && safeBlobHref(o.download_url || '')),
          runRef,
          studioRef,
          downloadUrl: outArt ? outArt.download_url : '',
          downloadName: outArt ? outArt.name : 'output.json',
          downloadMdUrl: mdArt ? mdArt.download_url : '',
          downloadMdName: mdArt ? mdArt.name : '',
          outputSHA256: outArt ? (outArt.sha256 || '') : '',
          previewJSON: data.run ? data.run.preview_json : '',
          response: data.response || (data.run ? data.run.preview_json : ''),
          a2uiCards: Array.isArray(data.a2ui_cards) ? data.a2ui_cards : [],
          summaryMarkdown: typeof data.summary_markdown === 'string' ? data.summary_markdown : '',
          ailSource: typeof data.ail_source === 'string' ? data.ail_source : '',
          ailSourceSHA256: typeof data.ail_source_sha256 === 'string' ? data.ail_source_sha256 : '',
        };
        state.outputMode = 'table';
        renderOutput();
        await loadRecentRuns(slug);
      } catch (err) {
        state.noticeTone = 'error';
        state.noticeText = (err && err.message) ? err.message : 'Network error calling connector';
        renderNotice();
      } finally {
        state.busy = false;
        state.busyKind = '';
        renderHeaderAndSetup();
      }
    };

    // ── Wire Events ──
    planBtn.addEventListener('click', handlePlanClick);
    browserConsoleBtn.addEventListener('click', async () => {
      state.forms.browser.tool = 'browser_console_messages';
      try {
        await handleRunSubmit();
      } finally {
        state.forms.browser.tool = 'browser_snapshot';
      }
    });
    formCard.addEventListener('submit', handleRunSubmit);
    recheckBtn.addEventListener('click', () => loadConnectors());
    refreshRunsBtn.addEventListener('click', () => loadRecentRuns(state.activeApp));

    copySetupBtn.addEventListener('click', () => {
      const text = setupPre.textContent || '';
      if (text && win.navigator && win.navigator.clipboard && win.navigator.clipboard.writeText) {
        win.navigator.clipboard.writeText(text).then(() => {
          copySetupBtn.textContent = 'Copied';
          if (win.setTimeout) win.setTimeout(() => { copySetupBtn.textContent = 'Copy commands'; }, 1400);
        }).catch(() => {});
      }
    });

    copyRefBtn.addEventListener('click', () => {
      const out = state.callResultByApp[state.activeApp];
      const ref = out && out.runRef;
      if (ref && win.navigator && win.navigator.clipboard && win.navigator.clipboard.writeText) {
        win.navigator.clipboard.writeText(ref).then(() => {
          copyRefBtn.textContent = 'Copied ref';
          if (win.setTimeout) win.setTimeout(renderOutput, 1400);
        }).catch(() => {});
      }
    });

    openStudioBtn.addEventListener('click', () => {
      const out = state.callResultByApp[state.activeApp];
      const ref = out && (out.studioRef || out.runRef);
      if (ref && typeof win.WorldOpenInFilesStudio === 'function') {
        win.WorldOpenInFilesStudio(ref);
      }
    });

    askAIBtn.addEventListener('click', () => {
      const out = state.callResultByApp[state.activeApp];
      const ref = out && out.runRef;
      if (ref && typeof win.WorldOpenAssistantPrompt === 'function') {
        win.WorldOpenAssistantPrompt(`Summarise and render ${ref} as helpful A2UI cards, or suggest how to improve this app's output view.`, true);
      }
    });

    viewToggleBtn.addEventListener('click', () => {
      state.outputMode = state.outputMode === 'table' ? 'json' : 'table';
      renderOutput();
    });

    const activateApp = (slug) => {
      const clean = String(slug || '').trim().toLowerCase();
      if (!isSupportedMCPApp(clean)) return false;
      const changed = state.activeApp !== clean;
      state.activeApp = clean;
      shell.setAttribute('data-mcp-app', clean);
      if (changed) {
        state.noticeText = '';
        renderNotice();
        renderFormFields();
        openLinkedAllowCard();
      }
      renderHeaderAndSetup();
      renderPlan();
      renderOutput();
      renderRecentRuns();
      if (!state.connectorsLoaded) loadConnectors();
      if (!state.runsLoadedByApp[clean]) loadRecentRuns(clean);
      return true;
    };

    const mountIntoAppsSpace = () => {
      const space = doc.getElementById('apps-space');
      if (!space) return false;
      if (shell.parentNode !== space) {
        space.appendChild(shell);
      }
      const active = (space.dataset && space.dataset.activeApp)
        ? String(space.dataset.activeApp).trim().toLowerCase()
        : (typeof space.getAttribute === 'function' ? String(space.getAttribute('data-active-app') || '').trim().toLowerCase() : '');
      if (!space.hidden && isSupportedMCPApp(active)) {
        activateApp(active);
      }
      return true;
    };

    mountIntoAppsSpace();

    if (typeof win.MutationObserver === 'function') {
      const space = doc.getElementById('apps-space');
      if (space) {
        const obs = new win.MutationObserver(() => mountIntoAppsSpace());
        obs.observe(space, { childList: true, attributes: true, attributeFilter: ['hidden', 'data-active-app'] });
      }
    }

    const instance = {
      panel: shell,
      state,
      mountIntoAppsSpace,
      activateApp,
      loadConnectors,
      loadRecentRuns,
      runAILPlan,
      handlePlanClick,
      handleRunSubmit,
      selectRun,
    };
    if (globalThis.WorldMCPWorkbench) {
      globalThis.WorldMCPWorkbench._instance = instance;
    }
    return instance;
  }

  globalThis.WorldMCPWorkbench = {
    SUPPORTED_APPS,
    APP_SPECS,
    isSupportedMCPApp,
    safeBlobHref,
    formatAppRunRef,
    formatRunTime,
    formatDuration,
    connectorStatusInfo,
    buildAILRequest,
    buildConnectorCallRequest,
    normalizeBrowserAddressInput,
    domainFromInput,
    extractBlockedBrowserHost,
    parseAccessibilitySnapshot,
    extractBrowserCaptureData,
    unwrapConnectorEnvelope,
    extractConnectorProvenance,
    formatEmailDate,
    formatEmailSender,
    extractEmailSearchResults,
    safeExternalDocHref,
    extractDocsResults,
    extractTabularRows,
    extractMCPImages,
    renderBrowserCaptureToDOM,
    renderEmailResultsToDOM,
    renderDocsResultsToDOM,
    renderProvenanceFooterToDOM,
    renderMarkdownOutputToDOM,
    formatPrettyOutput,
    formatRawJSONOutput,
    renderA2UICardsToDOM,
    initMCPWorkbench,
  };

  if (typeof document !== 'undefined' && typeof window !== 'undefined') {
    const boot = () => initMCPWorkbench(document, window);
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', boot, { once: true });
    } else {
      boot();
    }
  }
})();
