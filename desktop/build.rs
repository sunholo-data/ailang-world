// build.rs — generate the app icon, then run tauri-build.
//
// The icon is GENERATED, not committed: World's tracked-binary gate (scripts/verify_go.sh,
// fleet-owned) admits only the release PNGs and the pinned fonts, so a PNG under desktop/
// would red it. icons/icon.png is written here with std only (an uncompressed PNG: zlib
// stored blocks, CRC-32 and Adler-32 computed below) and is git-ignored. N4's style pass may
// replace the drawing; it stays a generated artefact.

use std::fs;
use std::path::Path;

const SIZE: u32 = 256;

fn pixel(x: u32, y: u32) -> [u8; 4] {
    let (cx, cy) = (x as f64 - 128.0, y as f64 - 128.0);
    let d = (cx * cx + cy * cy).sqrt();
    if d < 75.0 {
        [232, 220, 196, 255] // light disc
    } else if d < 85.0 {
        [196, 120, 64, 255] // amber ring
    } else {
        [31, 30, 27, 255] // dark tile
    }
}

fn crc32(data: &[u8]) -> u32 {
    let mut crc = 0xffff_ffffu32;
    for &b in data {
        crc ^= b as u32;
        for _ in 0..8 {
            crc = if crc & 1 != 0 { (crc >> 1) ^ 0xedb8_8320 } else { crc >> 1 };
        }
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
    let mut raw = Vec::with_capacity(((SIZE * 4 + 1) * SIZE) as usize);
    for y in 0..SIZE {
        raw.push(0); // filter: none
        for x in 0..SIZE {
            raw.extend_from_slice(&pixel(x, y));
        }
    }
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
    ihdr.extend_from_slice(&SIZE.to_be_bytes());
    ihdr.extend_from_slice(&SIZE.to_be_bytes());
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
