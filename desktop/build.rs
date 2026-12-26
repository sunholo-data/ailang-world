// build.rs — generate the app icon, then run tauri-build.
//
// The icon is GENERATED, not committed: World's tracked-binary gate (scripts/verify_go.sh,
// fleet-owned) admits only the release PNGs and the pinned fonts, so a PNG under desktop/
// would red it. icons/icon.png is drawn here with std only (an uncompressed PNG: zlib
// stored blocks, CRC-32 and Adler-32 computed below) and is git-ignored.
//
// The drawing is the AILANG hexagon of host/surfacepage/app/index.html on a dark macOS tile.
// Each point belongs to one Part. A pixel whose corners share a part is shaded once; the others
// take 4 × 4 samples, which keeps an unoptimised build script well under a second.

use std::fs;
use std::path::Path;

const SIZE: usize = 512;
const SAMPLES: usize = 4;
const CENTRE: f64 = 256.0;
const EMBLEM: f64 = 0.6; // the logo's 512-unit view box on the tile
const SQRT3: f64 = 1.732_050_807_568_877_2;

type Rgb = [f64; 3];

const NIGHT: Rgb = [11.0, 16.0, 27.0]; // #0b101b
const NAVY: Rgb = [20.0, 27.0, 45.0]; // #141b2d
const WARM: Rgb = [192.0, 128.0, 21.0]; // #c08015
const TEAL: Rgb = [47.0, 107.0, 90.0]; // #2f6b5a
const AMBER: Rgb = [221.0, 107.0, 32.0]; // #dd6b20
const RED: Rgb = [231.0, 60.0, 23.0]; // #e73c17
const INK: Rgb = [15.0, 20.0, 32.0]; // #0f1420
const WHITE: Rgb = [255.0, 255.0, 255.0];

#[derive(Clone, Copy, PartialEq)]
enum Part {
    Outside,
    Border,
    Tile,
    Meridian,
    Orbit,
    Rim,
    Core,
    Lambda,
    Bar,
    Bracket,
}

fn mix(a: Rgb, b: Rgb, t: f64) -> Rgb {
    let t = t.clamp(0.0, 1.0);
    [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t, a[2] + (b[2] - a[2]) * t]
}

// A superellipse: macOS's continuous-corner tile.
fn in_tile(dx: f64, dy: f64, half: f64) -> bool {
    let (x, y) = ((dx / half).abs(), (dy / half).abs());
    x * x * x * x * x + y * y * y * y * y <= 1.0
}

fn in_hexagon(u: f64, v: f64, radius: f64) -> bool {
    v.abs() <= radius * SQRT3 / 2.0 && SQRT3 * u.abs() + v.abs() <= SQRT3 * radius
}

// Within half a line width of the ellipse with semi-axes a and b, to first order.
fn on_ellipse(dx: f64, dy: f64, a: f64, b: f64, width: f64) -> bool {
    let (x, y) = (dx / a, dy / b);
    let slope = 2.0 * ((x / a) * (x / a) + (y / b) * (y / b)).sqrt();
    (x * x + y * y - 1.0).abs() <= slope * width / 2.0
}

// Between two slanted edges: x runs from left to left + width at y = top, moving by slope per unit of y.
fn in_stroke(x: f64, y: f64, top: f64, bottom: f64, left: f64, width: f64, slope: f64) -> bool {
    let edge = left + (y - top) * slope;
    y >= top && y <= bottom && x >= edge && x <= edge + width
}

fn part(px: f64, py: f64) -> Part {
    let (dx, dy) = (px - CENTRE, py - CENTRE);
    if !in_tile(dx, dy, 206.0) {
        return Part::Outside;
    }
    let (u, v) = (dx / EMBLEM, dy / EMBLEM);
    if in_hexagon(u, v, 232.0) {
        if !in_hexagon(u, v, 200.0) {
            return Part::Rim;
        }
        let (x, y) = (u + 256.0, v + 256.0);
        if in_stroke(x, y, 146.0, 372.0, 178.0, 42.0, 0.5575)
            || in_stroke(x, y, 245.1, 372.0, 233.3, 42.0, -0.53)
        {
            return Part::Lambda;
        }
        if (195.0..=317.0).contains(&x) && (398.0..=410.0).contains(&y) {
            return Part::Bar;
        }
        let side = u.abs(); // the two brackets mirror each other
        if (68.0..=95.5).contains(&side) && (100.5..=128.0).contains(&y) && (side >= 90.5 || y <= 105.5) {
            return Part::Bracket;
        }
        return Part::Core;
    }
    if !in_tile(dx, dy, 203.0) {
        return Part::Border;
    }
    // Two amber arcs, opposite each other, outside a teal globe.
    if on_ellipse(dx, dy, 184.0, 184.0, 3.0) && dx * dy < 0.0 && dx.abs() > 60.0 && dy.abs() > 24.0 {
        return Part::Orbit;
    }
    if on_ellipse(dx, dy, 168.0, 168.0, 2.5)
        || on_ellipse(dx, dy, 84.0, 168.0, 2.0)
        || on_ellipse(dx, dy, 168.0, 62.0, 2.0)
    {
        return Part::Meridian;
    }
    Part::Tile
}

fn tile(px: f64, py: f64) -> Rgb {
    let (dx, dy) = (px - CENTRE, py - 180.0);
    mix(NAVY, NIGHT, (dx * dx + dy * dy).sqrt() / 290.0)
}

fn shade(part: Part, px: f64, py: f64) -> Rgb {
    match part {
        Part::Outside => [0.0; 3],
        Part::Border => mix(mix(tile(px, py), WARM, 0.75), tile(px, py), (py - 50.0) / 480.0),
        Part::Tile => tile(px, py),
        Part::Meridian => mix(tile(px, py), TEAL, 0.7),
        Part::Orbit => mix(tile(px, py), AMBER, 0.75),
        Part::Rim => mix(RED, WARM, ((px - CENTRE) + (py - CENTRE)) / (EMBLEM * 866.0) + 0.5),
        Part::Core => INK,
        Part::Lambda => WHITE,
        Part::Bar => AMBER,
        Part::Bracket => mix(INK, AMBER, 0.65),
    }
}

fn pixels() -> Vec<u8> {
    let side = SIZE + 1;
    let mut corners = Vec::with_capacity(side * side);
    for y in 0..side {
        for x in 0..side {
            corners.push(part(x as f64, y as f64));
        }
    }
    let mut raw = Vec::with_capacity((SIZE * 4 + 1) * SIZE);
    for y in 0..SIZE {
        raw.push(0); // filter: none
        for x in 0..SIZE {
            let at = y * side + x;
            let first = corners[at];
            if first == corners[at + 1] && first == corners[at + side] && first == corners[at + side + 1] {
                let c = shade(first, x as f64 + 0.5, y as f64 + 0.5);
                let alpha = if first == Part::Outside { 0 } else { 255 };
                raw.extend_from_slice(&[c[0].round() as u8, c[1].round() as u8, c[2].round() as u8, alpha]);
                continue;
            }
            let (mut sum, mut hits) = ([0.0f64; 3], 0u32);
            for i in 0..SAMPLES * SAMPLES {
                let px = x as f64 + ((i % SAMPLES) as f64 + 0.5) / SAMPLES as f64;
                let py = y as f64 + ((i / SAMPLES) as f64 + 0.5) / SAMPLES as f64;
                let p = part(px, py);
                if p != Part::Outside {
                    let c = shade(p, px, py);
                    sum = [sum[0] + c[0], sum[1] + c[1], sum[2] + c[2]];
                    hits += 1;
                }
            }
            // PNG alpha is not premultiplied: the colour is the mean of the covered samples only.
            let n = f64::from(hits.max(1));
            let alpha = hits as usize * 255 / (SAMPLES * SAMPLES);
            raw.extend_from_slice(&[
                (sum[0] / n).round() as u8,
                (sum[1] / n).round() as u8,
                (sum[2] / n).round() as u8,
                alpha as u8,
            ]);
        }
    }
    raw
}

fn crc32(data: &[u8]) -> u32 {
    let mut table = [0u32; 256];
    for (i, entry) in table.iter_mut().enumerate() {
        let mut c = i as u32;
        for _ in 0..8 {
            c = if c & 1 != 0 { (c >> 1) ^ 0xedb8_8320 } else { c >> 1 };
        }
        *entry = c;
    }
    let mut crc = 0xffff_ffffu32;
    for &b in data {
        crc = (crc >> 8) ^ table[((crc ^ b as u32) & 0xff) as usize];
    }
    !crc
}

fn adler32(data: &[u8]) -> u32 {
    let (mut a, mut b) = (1u32, 0u32);
    for &x in data {
        a = (a + x as u32) % 65521;
        b = (b + a) % 65521;
    }
    (b << 16) | a
}

fn chunk(out: &mut Vec<u8>, kind: &[u8; 4], data: &[u8]) {
    out.extend_from_slice(&(data.len() as u32).to_be_bytes());
    let mut body = kind.to_vec();
    body.extend_from_slice(data);
    out.extend_from_slice(&body);
    out.extend_from_slice(&crc32(&body).to_be_bytes());
}

fn png() -> Vec<u8> {
    let raw = pixels();
    // zlib stream of stored (uncompressed) deflate blocks, at most 65535 bytes each.
    let mut z = vec![0x78, 0x01];
    let blocks: Vec<&[u8]> = raw.chunks(65535).collect();
    for (i, block) in blocks.iter().enumerate() {
        z.push(if i + 1 == blocks.len() { 1 } else { 0 });
        let len = block.len() as u16;
        z.extend_from_slice(&len.to_le_bytes());
        z.extend_from_slice(&(!len).to_le_bytes());
        z.extend_from_slice(block);
    }
    z.extend_from_slice(&adler32(&raw).to_be_bytes());

    let mut out = b"\x89PNG\r\n\x1a\n".to_vec();
    let mut ihdr = Vec::new();
    ihdr.extend_from_slice(&(SIZE as u32).to_be_bytes());
    ihdr.extend_from_slice(&(SIZE as u32).to_be_bytes());
    ihdr.extend_from_slice(&[8, 6, 0, 0, 0]); // 8-bit RGBA
    chunk(&mut out, b"IHDR", &ihdr);
    chunk(&mut out, b"IDAT", &z);
    chunk(&mut out, b"IEND", &[]);
    out
}

fn main() {
    let icon = Path::new("icons/icon.png");
    fs::create_dir_all("icons").expect("create icons/");
    let bytes = png();
    if fs::read(icon).ok().as_deref() != Some(bytes.as_slice()) {
        fs::write(icon, &bytes).expect("write icons/icon.png");
    }
    println!("cargo:rerun-if-changed=build.rs");
    tauri_build::build()
}
