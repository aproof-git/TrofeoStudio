use crate::metrics::{monitor, Values};
use fontdue::Font;
use std::{
    collections::HashMap,
    fs::File,
    io::{BufReader, Write},
    path::Path,
    thread,
    time::{Duration, Instant},
};
use trofeo_display::{session, Bulk, Result};
type Color = [u8; 3];
fn layout(name: &str, vertical: bool) -> Result<(&'static str, &'static str)> {
    macro_rules! pick{($($name:literal => $id:literal),*)=>{match name.to_ascii_lowercase().as_str(){
 $($id=>Ok(($name,if vertical{include_str!(concat!("../../templates/atlas/",$id,".layout"))}else{include_str!(concat!("../../templates/atlas/",$id,".wide.layout"))}))),*,
 _=>Err("Unknown Atlas profile / Unbekanntes Atlas-Profil".into())
 }}}
    pick!("Duel"=>"duel","Apex"=>"apex","Prism"=>"prism","Horizon"=>"horizon","Glacier"=>"glacier","Canopy"=>"canopy","Ember"=>"ember","Ion"=>"ion","Meadow"=>"meadow","Allstars"=>"allstars","Aura"=>"aura","Raptor"=>"raptor","Rooms"=>"rooms","Happy2027"=>"happy2027")
}
struct Movie {
    path: std::path::PathBuf,
    decoder: gif::Decoder<BufReader<File>>,
    screen: gif_dispose::Screen,
    due: Duration,
    vertical: bool,
}
impl Movie {
    fn open(path: &Path, vertical: bool) -> Result<Self> {
        let mut opts = gif::DecodeOptions::new();
        opts.check_frame_consistency(true);
        let decoder = opts.read_info(BufReader::new(File::open(path)?))?;
        if (decoder.width(), decoder.height()) != if vertical { (462, 1920) } else { (1920, 462) } {
            return Err("Wrong GIF dimensions / Falsche GIF-Größe".into());
        }
        let screen = gif_dispose::Screen::new_decoder(&decoder);
        Ok(Self {
            path: path.to_owned(),
            decoder,
            screen,
            due: Duration::ZERO,
            vertical,
        })
    }
    fn background(&mut self, now: Duration) -> Result<Vec<u8>> {
        for _ in 0..8 {
            if self.due > now {
                break;
            }
            if let Some(frame) = self.decoder.read_next_frame()? {
                self.screen.blit_frame(frame)?;
                self.due += Duration::from_millis(frame.delay.max(2) as u64 * 10);
            } else {
                let due = self.due;
                *self = Self::open(&self.path, self.vertical)?;
                self.due = due;
                let frame = self.decoder.read_next_frame()?.ok_or("Empty GIF")?;
                self.screen.blit_frame(frame)?;
                self.due += Duration::from_millis(frame.delay.max(2) as u64 * 10);
            }
        }
        if self.due <= now {
            self.due = now + Duration::from_millis(20)
        }
        let mut rgb = Vec::with_capacity(1920 * 462 * 3);
        for p in self.screen.pixels_rgba().pixels() {
            rgb.extend_from_slice(&if p.a == 0 {
                [6, 12, 22]
            } else {
                [p.r, p.g, p.b]
            })
        }
        Ok(rgb)
    }
}
struct Canvas {
    rgb: Vec<u8>,
    w: i32,
    h: i32,
}
fn sensor_key(key: &str) -> &str {
    match key {
        "gpu_hotspot" => "HOT",
        "cpu_mhz" => "cpu_freq",
        _ => key,
    }
}

impl Canvas {
    fn blend(&mut self, x: i32, y: i32, col: Color, alpha: u8) {
        if x < 0 || y < 0 || x >= self.w || y >= self.h {
            return;
        }
        let pos = ((y * self.w + x) * 3) as usize;
        let a = alpha as u32;
        for (p, c) in self.rgb[pos..pos + 3].iter_mut().zip(col) {
            *p = ((*p as u32 * (255 - a) + c as u32 * a + 127) / 255) as u8
        }
    }
    fn rect(&mut self, x: i32, y: i32, w: i32, h: i32, col: Color, a: u8) {
        for j in y..y + h {
            for i in x..x + w {
                self.blend(i, j, col, a)
            }
        }
    }
    fn text(
        &mut self,
        font: &Font,
        x: i32,
        y: i32,
        anchor: &str,
        width: i32,
        size: f32,
        text: &str,
        color: Color,
        alpha: u8,
    ) {
        let measure = |s: f32| {
            text.chars()
                .map(|c| font.metrics(c, s).advance_width)
                .sum::<f32>()
        };
        // Match the original renderer's seven-pixel cap height and integral fit steps.
        let mut scale = size.max(1.).round();
        while scale > 1. && measure(scale * 7. / 0.725) > width as f32 {
            scale -= 1.;
        }
        let px = scale * 7. / 0.725;
        let mut pen = x as f32
            - measure(px)
                * match anchor {
                    "c" => 0.5,
                    "r" => 1.,
                    _ => 0.,
                };
        let base = y + (font.metrics('H', px).height / 2) as i32;
        for c in text.chars() {
            let (m, mask) = font.rasterize(c, px);
            for (i, &a) in mask.iter().enumerate() {
                if a != 0 {
                    self.blend(
                        pen.round() as i32 + m.xmin + (i % m.width) as i32,
                        base - m.ymin - m.height as i32 + (i / m.width) as i32,
                        color,
                        ((a as u16 * alpha as u16 + 127) / 255) as u8,
                    )
                }
            }
            pen += m.advance_width;
        }
    }
    fn paint(&mut self, layout: &str, font: &Font, v: &Values, fps: Option<f32>) -> Result<()> {
        let now = chrono::Local::now();
        for line in layout.lines() {
            // Editor edits can append properties after the quoted label.
            let (head, label, tail) = match line.split_once(r#"text=""#) {
                Some((before, rest)) => {
                    let (value, after) = rest.split_once('"').ok_or("Unclosed text label")?;
                    (before, value, after)
                }
                None => (line, "", ""),
            };
            let mut parts = head.split_whitespace().chain(tail.split_whitespace());
            let Some(kind) = parts.next() else { continue };
            if kind == "spectrum" {
                continue;
            }
            let fields: HashMap<_, _> = parts.filter_map(|s| s.split_once('=')).collect();
            let get = |key: &str| fields.get(key).copied().unwrap_or("");
            let num = |key: &str| get(key).parse::<f32>().unwrap_or_default();
            let color = |k: &str| -> Result<Color> {
                let b = u32::from_str_radix(get(k).trim_start_matches('#'), 16)?.to_be_bytes();
                Ok([b[1], b[2], b[3]])
            };
            let x = (num("x") * self.w as f32 / 100.).round() as i32;
            let y = (num("y") * self.h as f32 / 100.).round() as i32;
            let w = (num("w") * self.w as f32 / 100.).round() as i32;
            let h = (num("h") * self.h as f32 / 100.).round() as i32;
            if ["x","y","w","h","size"].iter().any(|k| !num(k).is_finite() || num(k).abs()>200.) || num("size")>80. {
                return Err("Invalid layer geometry".into());
            }
            let fg = color("color")?;
            let fraction = v.get(sensor_key(get("value"))).copied().unwrap_or(0.).clamp(0.,100.) / 100.;
            let mut text = label
                .replace("{time_short}", &now.format("%H:%M").to_string())
                .replace("{date}", &now.format("%d.%m.%Y").to_string())
                .replace("{fps}", &fps.map_or("--".into(), |x| format!("{x:.0}")));
            for (key, unit) in [
                ("cpu", "%"),
                ("gpu", "%"),
                ("ram", "%"),
                ("cpu_temp", "°C"),
                ("gpu_temp", "°C"),
                ("cpu_power", " W"),
                ("gpu_power", " W"),
                ("ram_used", " GB"),
                ("cpu_freq", " GHz"),
                ("cpu_mhz", ""),
                ("gpu_hotspot", "°C"),
            ] {
                let token = format!("{{{key}}}");
                if text.contains(&token) {
                    let val = v.get(sensor_key(key)).map_or("--".into(), |n| match key {
                        "cpu_freq" => format!("{:.1}", n / 1000.),
                        "ram_used" => format!("{n:.1}"),
                        _ => format!("{n:.0}"),
                    });
                    text = text.replace(&token, &format!("{val}{unit}"))
                }
            }
            if text.contains('@') {
                for key in [
                    "CCD", "HOT", "VRAM", "PUMP", "RAD", "REAR", "TOP", "GPU1", "GPU2", "DIMM1",
                    "DIMM2", "SSD1", "SSD2", "DELTA",
                ] {
                    let value = if key == "DELTA" {
                        v.get("HOT")
                            .zip(v.get("gpu_temp"))
                            .map(|(hot, core)| format!("{:.1}", hot - core))
                    } else {
                        v.get(key).map(|x| format!("{x:.0}"))
                    };
                    text = text.replace(&format!("@{key}@"), value.as_deref().unwrap_or("--"));
                }
            }
            if text.contains(['@', '{', '}']) {
                return Err(format!("Unresolved field: {text}").into());
            }
            let alpha = if fields.contains_key("opacity") {
                (num("opacity").clamp(0., 100.) * 2.55).round() as u8
            } else {
                255
            };
            match kind {
                "rect" => self.rect(x, y, w, h, fg, (num("opacity") * 2.55).round() as u8),
                "text" => self.text(font, x, y, get("anchor"), w, num("size"), &text, fg, alpha),
                "bar" => {
                    self.rect(x, y, w, h, color("back")?, 255);
                    self.rect(x, y, (fraction * w as f32).round() as i32, h, fg, 255)
                }
                "ring" => {
                    let r = w.min(h) / 2;
                    // Earlier editor versions omitted both ring properties.
                    let back = if fields.contains_key("back") {
                        color("back")?
                    } else {
                        [0x18, 0x31, 0x42]
                    };
                    let thickness = fields.get("thick").map(|s| s.parse::<f32>())
                        .transpose()?.unwrap_or(10.0);
                    if !thickness.is_finite() || !(2.0..=100.0).contains(&thickness) {
                        return Err("Invalid ring thickness".into());
                    }
                    for j in -r..=r {
                        for i in -r..=r {
                            let d = ((i * i + j * j) as f32).sqrt();
                            if d <= r as f32 && d >= r as f32 - thickness {
                                let angle = ((i as f32).atan2(-j as f32) / std::f32::consts::TAU)
                                    .rem_euclid(1.);
                                self.blend(
                                    x + i,
                                    y + j,
                                    if angle < fraction { fg } else { back },
                                    alpha,
                                )
                            }
                        }
                    }
                    self.text(font, x, y, "c", r, r as f32 * 0.42, &text, fg, alpha)
                }
                _ => return Err(format!("Unsupported layer {kind}").into()),
            }
        }
        Ok(())
    }
    fn pixels(self, wire: bool, flip: bool) -> (Vec<u8>, usize, usize) {
        let (mut w, mut h) = (self.w as usize, self.h as usize);
        let mut rgb = if wire && w == 462 {
            let mut rotated = vec![0; self.rgb.len()];
            for (i, p) in self.rgb.chunks_exact(3).enumerate() {
                let off = ((i % w) * h + h - 1 - i / w) * 3;
                rotated[off..off + 3].copy_from_slice(p)
            }
            std::mem::swap(&mut w, &mut h);
            rotated
        } else {
            self.rgb
        };
        // Reverse whole RGB pixels after the panel-specific portrait transform.
        if flip {
            rgb.as_chunks_mut::<3>().0.reverse();
        }
        (rgb, w, h)
    }
    fn jpeg(self, wire: bool, full_chroma_y: bool, flip: bool) -> Result<Vec<u8>> {
        let (rgb, w, h) = self.pixels(wire, flip);
        for q in [75, 66, 54, 42] {
            let mut out = vec![];
            let mut encoder = jpeg_encoder::Encoder::new(&mut out, q);
            encoder.set_sampling_factor(if full_chroma_y {
                jpeg_encoder::SamplingFactor::F_2_1
            } else {
                jpeg_encoder::SamplingFactor::F_2_2
            });
            encoder.encode(&rgb, w as u16, h as u16, jpeg_encoder::ColorType::Rgb)?;
            if out.len() <= 450000 {
                return Ok(out);
            }
        }
        Err("JPEG > 450000".into())
    }
}
fn dim_background(rgb: &mut [u8], percent: u8) {
    if percent == 0 {
        return;
    }
    let light = u16::from(100 - percent.min(100));
    for channel in rgb {
        *channel = ((u16::from(*channel) * light + 50) / 100) as u8;
    }
}

#[path = "personal.rs"]
mod personal;

pub struct Atlas {
    personal: Option<personal::Personal>,
    dim: u8,
    solid: Color,
    pub full_chroma_y: bool,
    flip: bool,
    movie: Option<Movie>,
    vertical: bool,
    font: Font,
    layout: String,
}
impl Atlas {
    pub fn open(root: &str, name: &str, vertical: bool) -> Result<Self> {
        let (movie, layout) = if name == "Classic" {
            (None, "")
        } else {
            let (folder, layout) = layout(name, vertical)?;
            let path = Path::new(root).join(folder).join(if vertical {
                "portrait.gif"
            } else {
                "landscape.gif"
            });
            println!("Atlas: {}", path.display());
            (Some(Movie::open(&path, vertical)?), layout)
        };
        let font = Font::from_bytes(
            include_bytes!("../assets/Poppins-Medium-subset.ttf") as &[u8],
            Default::default(),
        )?;
        Ok(Self {
            personal: if name == "Classic" { personal::Personal::receive(vertical)? } else { None },
            dim: std::env::var("TROFEO_STUDIO_DIM")
                .ok().and_then(|v| v.parse::<u8>().ok()).unwrap_or(0).min(100),
            solid: std::env::var("TROFEO_STUDIO_COLOR").ok()
                .and_then(|v| u32::from_str_radix(v.strip_prefix('#')?, 16).ok())
                .map(|n| [((n >> 16) & 255) as u8, ((n >> 8) & 255) as u8, n as u8])
                .unwrap_or([7, 16, 30]),
            full_chroma_y: false,
            flip: std::env::var("TROFEO_STUDIO_FLIP").as_deref() == Ok("true"),
            movie,
            vertical,
            font,
            layout: layout.to_owned(),
        })
    }
    pub(crate) fn set_layout(&mut self, layout: &str) -> Result<()> {
        if layout.trim().is_empty() || layout.len() > 9000 || layout.lines().count() > 200 {
            return Err("Invalid LCD layout".into());
        }
        self.layout = layout.to_owned();
        Ok(())
    }
    pub(crate) fn frame(
        &mut self,
        elapsed: Duration,
        v: &Values,
        fps: Option<f32>,
        wire: bool,
    ) -> Result<Vec<u8>> {
        let (w, h) = if self.vertical {
            (462, 1920)
        } else {
            (1920, 462)
        };
        let mut image = Canvas {
            rgb: match self.movie.as_mut() {
                Some(m) => m.background(elapsed)?,
                None if self.personal.is_some() => self.personal.as_mut().unwrap().frame(elapsed, self.solid)?,
                None => self.solid.repeat((w * h) as usize),
            },
            w,
            h,
        };
        if self.movie.is_some() || self.personal.is_some() {
            dim_background(&mut image.rgb, self.dim);
        }
        image.paint(&self.layout, &self.font, v, fps)?;
        image.jpeg(wire, self.full_chroma_y, self.flip)
    }
    pub fn preview(&mut self, file: &str) -> Result<()> {
        let v = monitor().recv_timeout(Duration::from_secs(2))?.1;
        let jpeg = self.frame(Duration::ZERO, &v, None, false)?;
        File::create_new(file)?.write_all(&jpeg)?;
        Ok(())
    }
    pub fn run(&mut self, io: &impl Bulk, pid: u16) -> Result<usize> {
        let rx = monitor();
        let mut latest = (Instant::now(), Values::new());
        let mut start = None;
        let mut due = Instant::now();
        let mut frames = 0;
        let last = session(
            io,
            pid,
            || {
                thread::sleep(due.saturating_duration_since(Instant::now()));
                let elapsed = start.get_or_insert_with(Instant::now).elapsed();
                if elapsed >= Duration::from_secs(30) {
                    return Ok(None);
                }
                due = Instant::now() + Duration::from_millis(100);
                for item in rx.try_iter() {
                    latest = item
                }
                if latest.0.elapsed() > Duration::from_secs(4) {
                    latest.1.clear()
                }
                let fps = if frames >= 5 {
                    Some(frames as f32 / elapsed.as_secs_f32())
                } else {
                    None
                };
                let frame = self.frame(elapsed, &latest.1, fps, true)?;
                frames += 1;
                if frames % 50 == 0 {
                    println!("Atlas {frames} | JPEG {} B | {:?}", frame.len(), latest.1)
                }
                Ok(Some(frame))
            },
            300,
        )?;
        let seconds = start.unwrap().elapsed().as_secs_f64();
        println!(
            "Atlas USB: {frames} / {seconds:.2} s / {:.2} fps / RX {last} B",
            frames as f64 / seconds
        );
        Ok(last)
    }
}
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn background_brightness_boundaries() {
        let mut pixels = [0, 100, 255];
        dim_background(&mut pixels, 0);
        assert_eq!(pixels, [0, 100, 255]);
        dim_background(&mut pixels, 50);
        assert_eq!(pixels, [0, 50, 128]);
        dim_background(&mut pixels, 100);
        assert_eq!(pixels, [0, 0, 0]);
    }

    fn blank() -> Canvas {
        Canvas { rgb: vec![0; 400 * 200 * 3], w: 400, h: 200 }
    }

    #[test]
    fn editor_labels_match_literal_pixels() -> Result<()> {
        let a = Atlas::open("", "Classic", true)?;
        let values = Values::from([("HOT", 71.), ("cpu_freq", 5100.)]);
        for (input, expected) in [
            ("{gpu_hotspot}", "71°C"),
            ("{cpu_mhz}", "5100"),
            ("{cpu_freq}", "5.1 GHz"),
            ("DUEL / DUELL", "DUEL / DUELL"),
            ("{gpu_temp}", "--°C"),
        ] {
            let mut actual = blank();
            let mut reference = blank();
            let layer = format!(r##"text x=50 y=50 anchor=c w=100 size=3 color=#FFFFFF text="{input}""##);
            actual.paint(&layer, &a.font, &values, None)?;
            reference.text(&a.font, 200, 100, "c", 400, 3., expected, [255; 3], 255);
            assert!(reference.rgb.iter().any(|&p| p != 0));
            assert!(actual.rgb == reference.rgb, "label {input}");
        }
        Ok(())
    }

    #[test]
    fn canopy_label_ends_at_quote() -> Result<()> {
        let a = Atlas::open("", "Classic", true)?;
        for vertical in [true, false] {
            let (_, source) = layout("Canopy", vertical)?;
            let clock = source.lines().find(|l| l.contains("{time_short}")).unwrap();
            let fixed = clock.replace("{time_short}", "21:07");
            let mut reference = blank();
            reference.paint(&fixed, &a.font, &Values::new(), None)?;
            let mut edited = blank();
            edited.paint(&format!("{fixed} opacity=88"), &a.font, &Values::new(), None)?;
            let mut reordered = blank();
            reordered.paint(&fixed.replacen("text ", "text opacity=88 ", 1),
                            &a.font, &Values::new(), None)?;
            assert!(edited.rgb == reordered.rgb);
            assert!(edited.rgb != reference.rgb && edited.rgb.iter().any(|&v| v > 0));
            let mut hidden = blank();
            hidden.paint(&format!("{clock} opacity=0"), &a.font, &Values::new(), None)?;
            assert!(hidden.rgb.iter().all(|&v| v == 0));
        }
        Ok(())
    }

    #[test]
    fn legacy_ring_and_limits() -> Result<()> {
        let mut a = Atlas::open("", "Classic", true)?;
        let values = Values::from([("gpu", 50.)]);
        let ring = "ring x=50 y=50 w=40 h=80 value=gpu color=#65F0CD";
        let mut old = blank();
        let mut new = blank();
        old.paint(ring, &a.font, &values, None)?;
        new.paint(&format!("{ring} back=#183142 thick=10"), &a.font, &values, None)?;
        assert!(old.rgb == new.rgb);
        for color in [[0x65, 0xf0, 0xcd], [0x18, 0x31, 0x42]] {
            assert!(old.rgb.chunks_exact(3).any(|p| p == color));
        }
        assert!(old.paint(&format!("{ring} back=badcolor"), &a.font, &values, None).is_err());
        let line = "rect w=1 h=1 color=#FFFFFF\n";
        a.set_layout(&line.repeat(200))?;
        assert!(a.set_layout(&line.repeat(201)).is_err());
        assert!(a.set_layout(&"x".repeat(9001)).is_err());
        old.paint("text size=80 color=#FFFFFF", &a.font, &values, None)?;
        assert!(old.paint("text size=81 color=#FFFFFF", &a.font, &values, None).is_err());
        Ok(())
    }

    #[test]
    fn rotation_preserves_pixels_and_dimensions() {
        for (w, h) in [(462, 1920), (1920, 462)] {
            let frame = || {
                let mut rgb = vec![0u8; w * h * 3];
                for (i, p) in rgb.chunks_exact_mut(3).enumerate() {
                    p.copy_from_slice(&[i as u8, (i >> 8) as u8, (i >> 16) as u8]);
                }
                Canvas { rgb, w: w as i32, h: h as i32 }
            };
            for wire in [false, true] {
                for flip in [false, true] {
                    let (data, width, height) = frame().pixels(wire, flip);
                    assert_eq!((width, height), if wire { (1920, 462) } else { (w, h) });
                    for (i, px) in data.chunks_exact(3).enumerate() {
                        let j = if flip { w * h - 1 - i } else { i };
                        let source = if wire && w == 462 {
                            (h - 1 - j % h) * w + j / h
                        } else {
                            j
                        };
                        assert_eq!(px, &source.to_le_bytes()[..3]);
                    }
                }
            }
        }
    }

    #[test]
    fn catalog() -> Result<()> {
        let list: serde_json::Value =
            serde_json::from_str(include_str!("../../templates/atlas/catalog.json"))?;
        assert_eq!(list.as_array().unwrap().len(), 14);
        let values = Values::from([
            ("cpu", 51.),
            ("gpu", 75.),
            ("cpu_temp", 54.),
            ("gpu_temp", 62.),
            ("cpu_power", 71.),
            ("gpu_power", 242.),
            ("ram", 49.),
            ("ram_used", 15.6),
            ("cpu_freq", 5100.),
        ]);
        for entry in list.as_array().unwrap() {
            let name = entry["name"].as_str().unwrap();
            for vert in [true, false] {
                let mut a = Atlas::open("../artwork/Atlas", name, vert)?;
                assert!(a.font.has_glyph('A') && a.font.has_glyph('°'));
                let first = a.frame(Duration::ZERO, &values, Some(10.), false)?;
                let second = a.frame(Duration::from_millis(250), &values, Some(10.), false)?;
                assert_ne!(first == second, true, "static {name}");
                let wire = a.frame(Duration::from_millis(500), &Values::new(), None, true)?;
                assert!(wire.starts_with(&[255, 216]) && wire.len() <= 450000);
                if let Ok(dir) = std::env::var("ATLAS_TEST_OUTPUT") {
                    File::create_new(Path::new(&dir).join(format!("{name}-{vert}.jpg")))?
                        .write_all(&first)?
                }
            }
        }
        assert!(layout("../unknown", true).is_err());
        Ok(())
    }
}

#[test]
#[ignore = "30 s simulated USB run"]
fn endurance() -> Result<()> {
    struct Loopback;
    impl Bulk for Loopback {
        fn write(&self, data: &[u8], _: Duration) -> Result<usize> {
            Ok(data.len())
        }
        fn read(&self, data: &mut [u8], _: Duration) -> Result<usize> {
            data[0] = 3;
            data[1] = 255;
            data[8] = 1;
            data[20] = 2;
            Ok(512)
        }
    }
    Atlas::open("../artwork/Atlas", "Duel", true)?.run(&Loopback, 0x5408)?;
    Ok(())
}
