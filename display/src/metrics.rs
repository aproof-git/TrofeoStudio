#[cfg(any(windows, test))]
use serde_json::Value;
use std::{
    collections::HashMap,
    sync::mpsc,
    thread,
    time::{Duration, Instant},
};
pub type Values = HashMap<&'static str, f32>;
fn put(v: &mut Values, k: &'static str, n: f32) {
    if n.is_finite()
        && match k {
            "cpu" | "gpu" | "ram" => (0.0..=100.).contains(&n),
            "cpu_temp" | "gpu_temp" => (-40.0..=150.).contains(&n),
            _ => (0.0..=100000.).contains(&n),
        }
    {
        v.entry(k).and_modify(|s| *s = s.max(n)).or_insert(n);
    }
}
#[cfg(any(windows, test))]
fn lhm(n: &Value, v: &mut Values) {
    if let Some(items) = n["Children"].as_array() {
        for c in items {
            lhm(c, v)
        }
    }
    let label = n["Text"].as_str().unwrap_or("").trim().to_ascii_lowercase();
    let raw = n["Value"].as_str().unwrap_or("").trim().replace(',', ".");
    let unit = match n["Type"].as_str().unwrap_or("") {
        "Temperature" => "°C",
        "Load" => "%",
        "Power" => "W",
        "Clock" => "MHz",
        "Fan" => "RPM",
        "Data" => "GB",
        _ => "",
    };
    let mut value = n["Value"]
        .as_f64()
        .map(|x| x as f32)
        .or_else(|| raw.parse().ok());
    let mut u = unit;
    for suffix in ["°C", "%", "W", "MHz", "GB", "RPM"] {
        if let Some(s) = raw.strip_suffix(suffix) {
            value = s.trim().parse().ok();
            u = suffix;
            break;
        }
    }
    let Some(x) = value else { return };
    let k = match (label.as_str(), u) {
        ("cpu package" | "core (tctl/tdie)", "°C") => "cpu_temp",
        ("gpu core", "°C") => "gpu_temp",
        ("gpu hot spot" | "gpu hotspot", "°C") => "HOT",
        ("gpu memory junction" | "gpu memory", "°C") => "VRAM",
        ("gpu fan 1" | "gpu fan", "RPM") => "GPU1",
        ("gpu fan 2", "RPM") => "GPU2",
        (name, "°C") if name.starts_with("ccd1") || name.starts_with("cpu ccd1") => "CCD",
        ("cpu total", "%") => "cpu",
        ("gpu core", "%") => "gpu",
        ("memory" | "physical memory", "%") => "ram",
        ("memory used" | "physical memory used", "GB") => "ram_used",
        ("cpu package", "W") => "cpu_power",
        ("gpu power" | "gpu package" | "gpu board power" | "gpu ppt", "W") => "gpu_power",
        (name, "MHz") if name.starts_with("cpu core #") || name.starts_with("core #") => "cpu_freq",
        _ => return,
    };
    put(v, k, x);
}
#[cfg(target_os = "linux")]
fn linux(v: &mut Values, previous: &mut Option<(u64, u64)>) {
    use std::fs::{read_dir, read_to_string as read};
    if let Ok(stat) = read("/proc/stat") {
        let fields: Vec<u64> = stat
            .lines()
            .next()
            .unwrap_or("")
            .split_whitespace()
            .skip(1)
            .take(8)
            .filter_map(|s| s.parse().ok())
            .collect();
        if fields.len() >= 5 {
            let total = fields.iter().sum::<u64>();
            let idle = fields[3] + fields[4];
            if let Some((a, b)) = previous.replace((total, idle)) {
                if total > a {
                    put(
                        v,
                        "cpu",
                        100. * (1. - idle.saturating_sub(b) as f32 / (total - a) as f32),
                    )
                }
            }
        }
    }
    if let Ok(mem) = read("/proc/meminfo") {
        let kb = |key: &str| {
            mem.lines()
                .find(|s| s.starts_with(key))?
                .split_whitespace()
                .nth(1)?
                .parse::<f32>()
                .ok()
        };
        if let (Some(t), Some(a)) = (kb("MemTotal:"), kb("MemAvailable:")) {
            put(v, "ram", 100. * (t - a) / t);
            put(v, "ram_used", (t - a) / 1048576.)
        }
    }
    if let Ok(info) = read("/proc/cpuinfo") {
        for line in info.lines().filter(|s| s.starts_with("cpu MHz")) {
            if let Some(n) = line.split_whitespace().last().and_then(|s| s.parse().ok()) {
                put(v, "cpu_freq", n)
            }
        }
    }
    for entry in read_dir("/sys/class/hwmon").into_iter().flatten().flatten() {
        let path = entry.path();
        let number = |key: &str| read(path.join(key)).ok()?.trim().parse::<f32>().ok();
        let kind = read(path.join("name")).unwrap_or_default();
        let gpu = matches!(kind.trim(), "amdgpu" | "nvidia" | "nouveau");
        if !gpu && !matches!(kind.trim(), "k10temp" | "coretemp" | "zenpower") {
            continue;
        }
        let label = read(path.join("temp1_label")).unwrap_or_default();
        if label.is_empty()
            || matches!(label.trim(), "edge" | "Tctl" | "Tdie" | "GPU")
            || label.starts_with("Package id")
        {
            if let Some(x) = number("temp1_input") {
                put(v, if gpu { "gpu_temp" } else { "cpu_temp" }, x / 1000.)
            }
        }
        if gpu {
            if let Some(n) = number("device/gpu_busy_percent") {
                put(v, "gpu", n)
            }
            if let Some(n) = number("power1_average").or_else(|| number("power1_input")) {
                put(v, "gpu_power", n / 1e6)
            }
        }
    }
}
pub fn monitor() -> mpsc::Receiver<(Instant, Values)> {
    let (tx, rx) = mpsc::channel();
    thread::spawn(move || {
        #[cfg(target_os = "linux")]
        let mut previous = None;
        loop {
            let mut v = Values::new();
            #[cfg(target_os = "linux")]
            linux(&mut v, &mut previous);
            #[cfg(windows)]
            if let Ok(tree) = crate::live::tree() {
                lhm(&tree, &mut v)
            }
            if tx.send((Instant::now(), v)).is_err() {
                break;
            }
            thread::sleep(Duration::from_secs(1))
        }
    });
    rx
}
#[test]
fn units() {
    let mut v = Values::new();
    lhm(
        &serde_json::json!({"Children":[{"Text":"GPU Core","Value":"46,5 °C"},{"Text":"GPU Core","Value":"85 %"},{"Text":"GPU Core","Value":"1600 MHz"},{"Text":"CPU Package","Value":"44 W"},{"Text":"CPU Package","Value":56,"Type":"Temperature"}]}),
        &mut v,
    );
    assert_eq!(
        (v["gpu_temp"], v["gpu"], v["cpu_temp"], v["cpu_power"]),
        (46.5, 85., 56., 44.)
    );
}
