//! World.app (row 188 N3, design_docs/planned/w-world-os-surface-sprint-plan.md §"S1 re-cut").
//!
//! A native window onto the World surface that the local `ailang-worldd` serves. The app
//! holds no data and no logic: every pixel comes from the daemon's `/surface`, the same page
//! the browser shows. The window may show only a World surface: loopback, or an https
//! address on the operator's tailnet (`*.ts.net`). It refuses to navigate to any other
//! origin, and the remote page gets no Tauri APIs, because no capability grants them.
//!
//! Usage:
//!   World                                   # http://localhost:7644/surface
//!   World --url https://studio.tailXXXX.ts.net:8453/surface
//!   World --fullscreen
//!   open World.app --args --url <url> --fullscreen

#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use tauri::{Url, WebviewUrl, WebviewWindowBuilder};

/// WebAuthn refuses IP-address origins, so the default names localhost, not 127.0.0.1.
const DEFAULT_URL: &str = "http://localhost:7644/surface";

/// Options is the parsed command line.
#[derive(Debug, PartialEq)]
struct Options {
    url: Url,
    fullscreen: bool,
}

/// surface_allowed is the window's address law. The scheme must be http or https. The host
/// must be loopback (127.0.0.1, ::1 or localhost) with either scheme, or a tailnet name
/// (`*.ts.net`) with https only. The path must be `/surface` or under it. No userinfo.
fn surface_allowed(u: &Url) -> Result<(), String> {
    let host = u.host_str().unwrap_or("");
    let loopback = matches!(host, "127.0.0.1" | "[::1]" | "::1" | "localhost");
    let tailnet = host.ends_with(".ts.net") && host.len() > ".ts.net".len();
    match u.scheme() {
        "http" if loopback => {}
        "https" if loopback || tailnet => {}
        "http" if tailnet => return Err(format!("{u}: a tailnet address must be https")),
        _ => {
            return Err(format!(
                "{u}: World.app shows only the World surface on loopback or an https *.ts.net address"
            ))
        }
    }
    if !u.username().is_empty() || u.password().is_some() {
        return Err(format!("{u}: an address with credentials is refused"));
    }
    let path = u.path();
    if path != "/surface" && !path.starts_with("/surface/") {
        return Err(format!("{u}: the path must be /surface"));
    }
    Ok(())
}

/// parse_args reads `--url <url>` and `--fullscreen`. Anything else is refused, so a typo
/// is loud rather than silently ignored. (macOS passes `-psn_…` to apps launched from the
/// Finder on older systems; it is skipped.)
fn parse_args(args: &[String]) -> Result<Options, String> {
    let mut url = DEFAULT_URL.to_string();
    let mut fullscreen = false;
    let mut i = 1;
    while i < args.len() {
        match args[i].as_str() {
            "--url" => {
                i += 1;
                url = args.get(i).ok_or("--url needs an address")?.clone();
            }
            "--fullscreen" => fullscreen = true,
            a if a.starts_with("-psn_") => {}
            other => return Err(format!("unknown argument {other:?} (use --url <address> and --fullscreen)")),
        }
        i += 1;
    }
    let parsed = Url::parse(&url).map_err(|e| format!("{url}: {e}"))?;
    surface_allowed(&parsed)?;
    Ok(Options { url: parsed, fullscreen })
}

/// WorldApp user-agent marker lets /surface pages hand WebAuthn passkey ceremonies
/// off to the operator's system browser (where passkey entitlements live).
const WORLD_APP_UA: &str =
    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) WorldApp/0.1";

/// browser_handoff_url checks whether a same-origin /surface navigation explicitly asks
/// World.app to open the page in the system browser (e.g. for WebAuthn Touch ID).
/// Any cross-origin or non-/surface URL is refused.
fn browser_handoff_url(u: &Url, allowed_url: &Url) -> Option<Url> {
    if u.origin() != allowed_url.origin() || surface_allowed(u).is_err() {
        return None;
    }
    let has_flag = u
        .query_pairs()
        .any(|(k, v)| k == "world_open_browser" && v == "1");
    if !has_flag {
        return None;
    }
    let kept: Vec<(String, String)> = u
        .query_pairs()
        .filter(|(k, _)| k != "world_open_browser")
        .map(|(k, v)| (k.into_owned(), v.into_owned()))
        .collect();
    let mut clean = u.clone();
    if kept.is_empty() {
        clean.set_query(None);
    } else {
        clean.query_pairs_mut().clear().extend_pairs(kept);
    }
    Some(clean)
}

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let opts = match parse_args(&args) {
        Ok(o) => o,
        Err(e) => {
            eprintln!("World: {e}");
            std::process::exit(2);
        }
    };
    let allowed_url = opts.url.clone();
    tauri::Builder::default()
        .setup(move |app| {
            let allowed = allowed_url.clone();
            WebviewWindowBuilder::new(app, "world", WebviewUrl::External(opts.url.clone()))
                .title("World")
                .user_agent(WORLD_APP_UA)
                .inner_size(1440.0, 900.0)
                .min_inner_size(390.0, 600.0)
                .maximized(!opts.fullscreen)
                .fullscreen(opts.fullscreen)
                // Same-origin only: a link elsewhere does not navigate the World window.
                // Same-origin ?world_open_browser=1 links hand off WebAuthn Touch ID to the
                // system browser while keeping the World window in place.
                .on_navigation(move |u| {
                    if let Some(clean) = browser_handoff_url(u, &allowed) {
                        let _ = std::process::Command::new("/usr/bin/open")
                            .arg(clean.as_str())
                            .spawn();
                        return false;
                    }
                    u.origin() == allowed.origin()
                })
                .build()?;
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("World.app could not start");
}

#[cfg(test)]
mod tests {
    use super::*;

    fn args(a: &[&str]) -> Vec<String> {
        std::iter::once("World").chain(a.iter().copied()).map(String::from).collect()
    }

    #[test]
    fn defaults_to_the_local_daemon() {
        let o = parse_args(&args(&[])).unwrap();
        assert_eq!(o.url.as_str(), "http://localhost:7644/surface");
        assert!(!o.fullscreen);
        assert!(parse_args(&args(&["--fullscreen"])).unwrap().fullscreen);
    }

    #[test]
    fn accepts_world_surfaces() {
        for u in [
            "http://127.0.0.1:7644/surface",
            "http://localhost:7644/surface/",
            "https://127.0.0.1:9000/surface/apps.json",
            "https://voights-mac-studio.tail97eda0.ts.net:8453/surface",
        ] {
            assert!(parse_args(&args(&["--url", u])).is_ok(), "{u} should be allowed");
        }
    }

    #[test]
    fn refuses_everything_else() {
        for u in [
            "https://example.com/surface",
            "http://voights-mac-studio.tail97eda0.ts.net:8453/surface",
            "https://ts.net/surface",
            "https://evil.ts.net.example.com/surface",
            "http://127.0.0.1:7644/",
            "http://127.0.0.1:7644/surfaces",
            "http://127.0.0.1:7644/v1/log",
            "file:///etc/passwd",
            "http://user:pw@127.0.0.1:7644/surface",
            "not a url",
        ] {
            assert!(parse_args(&args(&["--url", u])).is_err(), "{u} should be refused");
        }
        assert!(parse_args(&args(&["--url"])).is_err());
        assert!(parse_args(&args(&["--bogus"])).is_err());
    }

    #[test]
    fn browser_handoff_allows_same_origin_surface_only() {
        let allowed = Url::parse("http://localhost:7644/surface").unwrap();
        let req = Url::parse("http://localhost:7644/surface/repos?preset=ailang-world&grant=1&world_open_browser=1").unwrap();
        let clean = browser_handoff_url(&req, &allowed).expect("expected handoff URL");
        assert_eq!(clean.as_str(), "http://localhost:7644/surface/repos?preset=ailang-world&grant=1");

        let normal = Url::parse("http://localhost:7644/surface/repos?preset=ailang-world").unwrap();
        assert!(browser_handoff_url(&normal, &allowed).is_none());

        let cross = Url::parse("https://example.com/surface/repos?world_open_browser=1").unwrap();
        assert!(browser_handoff_url(&cross, &allowed).is_none());

        let non_surface = Url::parse("http://localhost:7644/v1/log?world_open_browser=1").unwrap();
        assert!(browser_handoff_url(&non_surface, &allowed).is_none());
    }
}
