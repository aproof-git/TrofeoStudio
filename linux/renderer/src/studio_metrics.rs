//! Local Linux measurements. Never substitute the panel refresh rate for game FPS.
use std::fs::{self, File};
use std::io::{Read, Seek, SeekFrom};
use std::path::Path;
use std::time::{Duration, SystemTime};

fn fresh(path: &Path, seconds: u64) -> Option<(u64, SystemTime)> {
    let m = fs::symlink_metadata(path).ok()?;
    let time = m.modified().ok()?;
    if !m.is_file() || time.elapsed().ok()? >= Duration::from_secs(seconds) {
        return None;
    }
    Some((m.len(), time))
}

fn scalar(path: &Path, seconds: u64, max: f32) -> Option<f32> {
    let (size, _) = fresh(path, seconds)?;
    if size > 32 { return None; }
    let mut buf = String::new();
    File::open(path).ok()?.take(33).read_to_string(&mut buf).ok()?;
    let value = buf.trim().parse::<f32>().ok()?;
    (buf.len() <= 32 && (0.0..=max).contains(&value)).then_some(value)
}

pub fn package_watts() -> Option<f32> {
    scalar(Path::new("/run/trofeo-power/watts"), 4, 3000.0)
}

// MangoHud logs may be hours long. Only inspect the header and last complete samples.
fn mango_csv(path: &Path) -> Option<i32> {
    let mut file = File::open(path).ok()?;
    let size = file.metadata().ok()?.len();
    let mut header = Vec::new();
    Read::by_ref(&mut file).take(8192).read_to_end(&mut header).ok()?;
    if !String::from_utf8_lossy(&header).lines().any(|line| line.starts_with("fps,frametime,")) {
        return None;
    }
    let start = size.saturating_sub(4096);
    file.seek(SeekFrom::Start(start)).ok()?;
    let mut bytes = Vec::new();
    file.take(4096).read_to_end(&mut bytes).ok()?;
    let data = String::from_utf8_lossy(&bytes);
    let complete = data.rsplit_once('\n')?.0;
    let rows = if start > 0 { complete.split_once('\n')?.1 } else { complete };
    let mut fields = rows.lines().rev().find(|line| !line.trim().is_empty())?.split(',');
    let fps = fields.next()?.trim().parse::<f32>().ok()?;
    let ms = fields.next()?.trim().parse::<f32>().ok()?;
    (ms.is_finite() && ms >= 0.0 && (0.0..=5000.0).contains(&fps)).then(|| fps.round() as i32)
}

fn runtime_fps(root: &Path) -> Option<i32> {
    if let Some(v) = scalar(&root.join("trofeo.fps"), 5, 5000.0) {
        return Some(v.round() as i32);
    }
    let mut recent = Vec::new();
    for entry in fs::read_dir(root.join("trofeo-fps")).ok()?.flatten() {
        let path = entry.path();
        let name = entry.file_name();
        let name = name.to_string_lossy();
        if !name.ends_with(".csv") || name.ends_with("_summary.csv") { continue; }
        if let Some((_, time)) = fresh(&path, 5) { recent.push((time, path)); }
    }
    recent.sort_unstable_by(|a,b| b.cmp(a));
    recent.iter().find_map(|(_, path)| mango_csv(path))
}

pub fn fps() -> Option<i32> {
    if let Some(path) = std::env::var_os("TROFEO_FPS_FILE") {
        return scalar(Path::new(&path), 5, 5000.0).map(|v| v.round() as i32);
    }
    let root = std::env::var_os("XDG_RUNTIME_DIR")?;
    let dir = Path::new(&root);
    if !dir.is_absolute() { return None; }
    runtime_fps(dir)
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn game_rate_and_package_samples() {
        let root = std::env::temp_dir().join(format!("trofeo-metrics-{}", std::process::id()));
        let dir = root.join("trofeo-fps");
        fs::create_dir_all(&dir).unwrap();
        let path = dir.join("game.csv");
        let text = format!("os,cpu\nlinux,test\nfps,frametime,cpu_load\n{}127.8,7.8,50\n13,", "60,16.7,30\n".repeat(900));
        fs::write(&path, text).unwrap();
        fs::write(dir.join("game_summary.csv"),"fps,frametime,x\n11,1,1\n").unwrap();
        assert_eq!(runtime_fps(&root), Some(128));
        let direct = root.join("trofeo.fps");
        fs::write(&direct, "37.2\n").unwrap();
        assert_eq!(scalar(&direct, 4, 3000.), Some(37.2));
        assert_eq!(runtime_fps(&root), Some(37));
        fs::write(&direct, "NaN").unwrap();
        File::open(&path).unwrap().set_modified(SystemTime::UNIX_EPOCH).unwrap();
        assert_eq!(runtime_fps(&root), None);
        fs::remove_dir_all(root).unwrap();
    }
}
