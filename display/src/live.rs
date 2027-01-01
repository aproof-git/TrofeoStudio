use font8x8::{UnicodeFonts, BASIC_FONTS};
use serde_json::Value;
use std::{
    io::Read,
    thread,
    time::{Duration, Instant},
};
use trofeo_display::{session, Bulk, Result};
type Temps = [Option<f32>; 2];

fn collect(n: &Value, t: &mut Temps) {
    if let Some(children) = n["Children"].as_array() {
        for c in children {
            collect(c, t)
        }
    }
    let index = match n["Text"]
        .as_str()
        .unwrap_or("")
        .trim()
        .to_lowercase()
        .as_str()
    {
        "core (tctl/tdie)" | "cpu package" => 0,
        "gpu core" => 1,
        _ => return,
    };
    let raw = n["Value"].as_str().unwrap_or("").trim().replace(',', ".");
    let number = if let Some(v) = raw.strip_suffix("°C") {
        v.trim().parse::<f32>().ok()
    } else if n["Type"] == "Temperature" {
        n["Value"]
            .as_f64()
            .map(|x| x as f32)
            .or_else(|| raw.parse().ok())
    } else {
        None
    };
    if let Some(v) = number.filter(|v| (-40.0..=150.0).contains(v)) {
        t[index] = Some(t[index].map_or(v, |old| old.max(v)));
    }
}

pub fn tree() -> Result<Value> {
    let config = ureq::Agent::config_builder()
        .proxy(None)
        .max_redirects(0)
        .timeout_global(Some(Duration::from_millis(800)))
        .build();
    let agent = ureq::Agent::new_with_config(config);
    let mut response = agent.get("http://127.0.0.1:8085/data.json").call()?;
    if response.status() != 200 {
        return Err("LHM HTTP".into());
    }
    let mut body = Vec::new();
    response
        .body_mut()
        .as_reader()
        .take(2_097_153)
        .read_to_end(&mut body)?;
    if body.len() > 2_097_152 {
        return Err("LHM limit".into());
    }
    Ok(serde_json::from_slice(&body)?)
}
fn sample() -> Result<Temps> {
    let mut t = [None; 2];
    collect(&tree()?, &mut t);
    Ok(t)
}

type Color = [u8; 3];
const BLUE: Color = [39, 215, 243];
const RED: Color = [255, 85, 110];
const WHITE: Color = [230, 242, 255];
struct Canvas {
    p: Vec<u8>,
    vertical: bool,
}
impl Canvas {
    fn rect(&mut self, x: usize, y: usize, w: usize, h: usize, c: Color) {
        for j in y..y + h {
            for i in x..x + w {
                let k = if self.vertical {
                    i * 1920 + 1919 - j
                } else {
                    j * 1920 + i
                };
                self.p[3 * k..3 * k + 3].copy_from_slice(&c)
            }
        }
    }
    fn text(&mut self, x: usize, y: usize, s: usize, label: &str, c: Color) {
        for (i, ch) in label.chars().enumerate() {
            if let Some(g) = BASIC_FONTS.get(ch) {
                for (row, bits) in g.iter().enumerate() {
                    for col in 0..8 {
                        if bits & (1 << col) != 0 {
                            self.rect(x + (8 * i + col) * s, y + row * s, s, s, c)
                        }
                    }
                }
            }
        }
    }
}
fn render(vertical: bool, t: Temps, frame: usize, elapsed: Duration) -> Result<Vec<u8>> {
    let mut a = Canvas {
        p: vec![0; 1920 * 462 * 3],
        vertical,
    };
    let (w, h) = if vertical { (462, 1920) } else { (1920, 462) };
    a.rect(0, 0, w, h, [7, 16, 30]);
    a.text(32, 40, 4, "TROFEO", WHITE);
    a.text(260, 40, 4, "LIVE", BLUE);
    for (i, (label, col)) in [("CPU", BLUE), ("GPU", RED)].into_iter().enumerate() {
        let (x, y) = if vertical {
            (32, 378 + 650 * i)
        } else {
            (430 + 750 * i, 84)
        };
        a.text(x, y, 6, label, col);
        let value = t[i].map_or("-- C".to_string(), |v| format!("{v:.1} C"));
        a.text(x, y + 94, if vertical { 7 } else { 10 }, &value, WHITE);
        let width = if vertical { 398 } else { 640 };
        a.rect(x, y + 224, width, 16, [29, 46, 68]);
        if let Some(v) = t[i] {
            a.rect(
                x,
                y + 224,
                (v.clamp(0., 100.) * width as f32 / 100.) as usize,
                16,
                col,
            )
        }
    }
    let y = if vertical { h - 230 } else { 182 };
    a.text(32, y, 4, &format!("USB {frame:03}"), WHITE);
    a.text(
        32,
        y + 66,
        4,
        &format!("{:02} / 30 S", elapsed.as_secs()),
        BLUE,
    );
    a.rect(0, h - 14, w, 14, [29, 46, 68]);
    a.rect(
        0,
        h - 14,
        (elapsed.as_secs_f32() / 30. * w as f32).min(w as f32) as usize,
        14,
        BLUE,
    );
    let mut out = vec![];
    jpeg_encoder::Encoder::new(&mut out, 90).encode(
        &a.p,
        1920,
        462,
        jpeg_encoder::ColorType::Rgb,
    )?;
    Ok(out)
}

pub fn run(io: &impl Bulk, pid: u16, portrait: bool) -> Result<usize> {
    let (tx, rx) = std::sync::mpsc::channel();
    thread::spawn(move || loop {
        let t = sample().unwrap_or([None; 2]);
        if tx.send((Instant::now(), t)).is_err() {
            break;
        }
        thread::sleep(Duration::from_secs(2))
    });
    let start = Instant::now();
    let mut latest = (start, [None; 2]);
    let mut due = start;
    let mut frames = 0;
    let last = session(
        io,
        pid,
        || {
            thread::sleep(due.saturating_duration_since(Instant::now()));
            let elapsed = start.elapsed();
            if elapsed >= Duration::from_secs(30) {
                return Ok(None);
            }
            due = Instant::now() + Duration::from_millis(100);
            for item in rx.try_iter() {
                latest = item
            }
            let values = if latest.0.elapsed() < Duration::from_secs(4) {
                latest.1
            } else {
                [None; 2]
            };
            frames += 1;
            if frames % 50 == 0 {
                println!("USB {frames} | CPU/GPU {values:?}")
            }
            Ok(Some(render(portrait, values, frames, elapsed)?))
        },
        300,
    )?;
    println!(
        "USB frames / Bilder: {frames}, {:.2} s, {:.2} fps, last RX / letzte Antwort: {last} B",
        start.elapsed().as_secs_f64(),
        frames as f64 / start.elapsed().as_secs_f64()
    );
    Ok(last)
}
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn sensors() {
        let mut t = [None; 2];
        collect(
            &serde_json::json!({"Children":[{"Text":"Core (Tctl/Tdie)","Value":"54,6 °C"},{"Text":"GPU Core","Value":"45.2 °C"},{"Text":"GPU Core","Value":"97 %"},{"Text":"CPU Package","Value":"125 W"}]}),
            &mut t,
        );
        assert_eq!(t, [Some(54.6), Some(45.2)]);
    }
    #[test]
    fn both_views() {
        for vertical in [true, false] {
            for values in [[None, None], [Some(-40.), Some(150.)]] {
                let jpeg = render(vertical, values, 300, Duration::from_secs(30)).unwrap();
                assert!(jpeg.starts_with(&[255, 216]) && jpeg.len() < 450000)
            }
        }
    }
}
