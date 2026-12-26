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

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let opts = match parse_args(&args) {
        Ok(o) => o,
        Err(e) => {
            eprintln!("World: {e}");
            std::process::exit(2);
        }
    };
    let origin = opts.url.origin();
    tauri::Builder::default()
        .setup(move |app| {
            let allowed = origin.clone();
            WebviewWindowBuilder::new(app, "world", WebviewUrl::External(opts.url.clone()))
                .title("World")
                .inner_size(1440.0, 900.0)
                .min_inner_size(390.0, 600.0)
                .maximized(!opts.fullscreen)
                .fullscreen(opts.fullscreen)
                // Same-origin only: a link elsewhere does not navigate the World window.
                .on_navigation(move |u| u.origin() == allowed)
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
}
