// SPDX-License-Identifier: GPL-3.0-or-later
//! LY wire format. Reference: haven80/trofeo-lcd-rs, linux/renderer/src/lib.rs.
//! Its protocol notes credit thermalright-trcc-linux. No renderer process needed.
use std::time::Duration;
pub type Result<T> = std::result::Result<T, Box<dyn std::error::Error>>;
const MAX: usize = 450_000;
pub fn supported(vid: u16, pid: u16) -> bool {
    vid == 0x0416 && matches!(pid, 0x5408 | 0x5409)
}
pub trait Bulk {
    fn write(&self, data: &[u8], timeout: Duration) -> Result<usize>;
    fn read(&self, data: &mut [u8], timeout: Duration) -> Result<usize>;
}

fn packetize(pid: u16, jpeg: &[u8]) -> Result<Vec<u8>> {
    if !supported(0x0416, pid) || jpeg.is_empty() || jpeg.len() > MAX {
        return Err("Invalid frame or PID / Ungültiges Bild oder Gerät".into());
    }
    // An exact multiple needs one terminal packet with length zero.
    let count = jpeg.len() / 496 + 1;
    let padded = if pid == 0x5408 {
        count.next_multiple_of(4)
    } else {
        count
    };
    let mut wire = vec![0; padded * 512];
    for (i, p) in wire.chunks_exact_mut(512).take(count).enumerate() {
        let rest = &jpeg[i * 496..];
        let n = rest.len().min(496);
        p[..2].copy_from_slice(&[1, 255]);
        p[2..6].copy_from_slice(&(jpeg.len() as u32).to_le_bytes());
        p[6..8].copy_from_slice(&(n as u16).to_le_bytes());
        p[8] = if pid == 0x5408 { 1 } else { 2 };
        p[9..11].copy_from_slice(&(count as u16).to_le_bytes());
        p[11..13].copy_from_slice(&(i as u16).to_le_bytes());
        p[16..16 + n].copy_from_slice(&rest[..n]);
    }
    Ok(wire)
}
pub fn transfer(io: &impl Bulk, pid: u16, portrait: bool) -> Result<usize> {
    let jpeg = chart(portrait)?;
    session(io, pid, || Ok(Some(jpeg.clone())), 1)
}

pub fn session(
    io: &impl Bulk,
    pid: u16,
    mut next: impl FnMut() -> Result<Option<Vec<u8>>>,
    limit: usize,
) -> Result<usize> {
    if !supported(0x0416, pid) || !(1..=300).contains(&limit) {
        return Err("Invalid session / Ungültige Sitzung".into());
    }

    let mut link = Stream::connect(io, pid)?;
    let mut last = 0;
    for _ in 0..limit {
        let Some(jpeg) = next()? else { break };
        last = link.send(&jpeg)?;
    }
    Ok(last)
}

/// One validated panel, one reply per frame. A failed transfer invalidates the stream.
pub struct Stream<'a, T: Bulk> {
    io: &'a T,
    pid: u16,
    valid: bool,
}
impl<'a, T: Bulk> Stream<'a, T> {
    pub fn connect(io: &'a T, pid: u16) -> Result<Self> {
        if !supported(0x0416, pid) {
            return Err("Unknown PID".into());
        }
        let write = |b: &[u8], secs| -> Result<()> {
            if io.write(b, Duration::from_secs(secs))? != b.len() {
                return Err("Short USB write / Unvollständige Übertragung".into());
            }
            Ok(())
        };
        let mut request = [0; 2048];
        request[..2].copy_from_slice(&[2, 255]);
        request[8] = 1;
        write(&request, 1)?;
        let mut reply = [0; 512];
        let n = io.read(&mut reply, Duration::from_secs(1))?;
        if n < 37 || reply[..2] != [3, 255] || reply[8] != 1 || !matches!(reply[20], 1..=3) {
            return Err(format!(
            "Unsupported response / Unbekannte Antwort (len={n}, model={:?}), no frame / kein Bild",
            reply[..n].get(20)
        )
            .into());
        }

        Ok(Self {
            io,
            pid,
            valid: true,
        })
    }
    pub fn send(&mut self, jpeg: &[u8]) -> Result<usize> {
        if !self.valid {
            return Err("Stream closed".into());
        }
        self.valid = false;
        let wire = packetize(self.pid, jpeg)?;
        for block in wire.chunks(4096) {
            if self.io.write(block, Duration::from_secs(5))? != block.len() {
                return Err("Short USB write / Unvollständige Übertragung".into());
            }
        }
        let mut reply = [0; 512];
        let ack = self.io.read(&mut reply, Duration::from_secs(1))?;
        if ack == 0 {
            return Err("Empty response / Leere Antwort".into());
        }
        self.valid = true;
        Ok(ack)
    }
}

pub fn chart(portrait: bool) -> Result<Vec<u8>> {
    let mut pixels = vec![0; 1920 * 462 * 3];
    let colors = [
        [0, 207, 230],
        [20, 68, 124],
        [138, 76, 237],
        [245, 64, 92],
        [252, 170, 45],
        [55, 214, 124],
    ];
    for (i, p) in pixels.chunks_exact_mut(3).enumerate() {
        let (u, v) = (i % 1920, i / 1920);
        let (x, y, w, h) = if portrait {
            (v, 1919 - u, 462, 1920)
        } else {
            (u, v, 1920, 462)
        };
        let d = x.abs_diff(w / 2);
        let c = if x.min(w - 1 - x).min(y).min(h - 1 - y) < 4
            || (y >= 36 && y < 102 && d <= y - 36)
            || ((102..164).contains(&y) && d < 16)
        {
            [255; 3]
        } else if y < h / 3 || y >= 2 * h / 3 {
            [6, 15, 31]
        } else {
            colors[x * 6 / w]
        };
        p.copy_from_slice(&c)
    }
    let mut jpeg = Vec::new();
    jpeg_encoder::Encoder::new(&mut jpeg, 92).encode(
        &pixels,
        1920,
        462,
        jpeg_encoder::ColorType::Rgb,
    )?;
    Ok(jpeg)
}
#[cfg(test)]
mod tests {
    use super::*;
    use std::cell::{Cell, RefCell};
    #[test]
    fn boundaries() {
        for pid in [0x5408, 0x5409] {
            for len in [1, 495, 496, 497, 992, 1984, 450000] {
                let payload = vec![42; len];
                let stream = packetize(pid, &payload).unwrap();
                let count = len / 496 + 1;
                let mut decoded = vec![];
                for (i, p) in stream.chunks_exact(512).take(count).enumerate() {
                    assert_eq!(&p[..2], &[1, 255]);
                    assert_eq!(&p[2..6], &(len as u32).to_le_bytes());
                    assert_eq!(p[8], if pid == 0x5408 { 1 } else { 2 });
                    assert_eq!(&p[9..11], &(count as u16).to_le_bytes());
                    assert_eq!(&p[11..13], &(i as u16).to_le_bytes());
                    let n = u16::from_le_bytes([p[6], p[7]]) as usize;
                    decoded.extend_from_slice(&p[16..16 + n]);
                }
                assert_eq!(decoded, payload);
                if pid == 0x5408 {
                    assert_eq!(stream.len() % 2048, 0)
                } else {
                    assert_eq!(stream.len(), count * 512)
                }
                assert!(stream[count * 512..].iter().all(|b| *b == 0));
            }
        }
        assert!(packetize(0x5408, &[]).is_err());
        assert!(packetize(0x5408, &vec![0; 450001]).is_err());
        assert!(!supported(0x416, 0x5302));
        assert!(!supported(1, 0x5408));
    }
    #[derive(Default)]
    struct Fake {
        writes: RefCell<Vec<usize>>,
        reads: Cell<usize>,
        model: u8,
        short: usize,
        ack: usize,
        len: usize,
    }
    impl Bulk for Fake {
        fn write(&self, data: &[u8], _: Duration) -> Result<usize> {
            let mut writes = self.writes.borrow_mut();
            if writes.is_empty() {
                assert_eq!(data.len(), 2048);
                assert_eq!(&data[..9], &[2, 255, 0, 0, 0, 0, 0, 0, 1]);
            } else {
                assert!(matches!(data.len(), 2048 | 4096))
            }
            writes.push(data.len());
            Ok(data.len() - usize::from(self.short == writes.len()))
        }
        fn read(&self, data: &mut [u8], _: Duration) -> Result<usize> {
            if self.reads.replace(self.reads.get() + 1) == 0 {
                data[0] = 3;
                data[1] = 255;
                data[8] = 1;
                data[20] = self.model;
                Ok(self.len)
            } else {
                Ok(self.ack)
            }
        }
    }
    #[test]
    fn handshake_gate() {
        for (model, len) in [(5, 512), (4, 512), (255, 512), (1, 36)] {
            let io = Fake {
                model,
                len,
                ..Default::default()
            };
            assert!(transfer(&io, 0x5408, true).is_err());
            assert_eq!(*io.writes.borrow(), [2048]);
        }
    }
    #[test]
    fn repeated_frames() {
        let io = Fake {
            model: 2,
            len: 512,
            ack: 512,
            ..Default::default()
        };
        assert_eq!(
            session(&io, 0x5408, || Ok(Some(vec![4; 200])), 300).unwrap(),
            512
        );
        assert_eq!(io.reads.get(), 301);
        assert_eq!(io.writes.borrow().len(), 301);
    }
    #[test]
    fn one_frame() {
        for (short, ack) in [(0, 1), (1, 1), (2, 1), (0, 0)] {
            let io = Fake {
                model: 2,
                len: 512,
                short,
                ack,
                ..Default::default()
            };
            assert_eq!(transfer(&io, 0x5408, false).is_ok(), short == 0 && ack > 0);
            if short > 0 {
                assert_eq!(io.writes.borrow().len(), short)
            } else {
                assert_eq!(io.reads.get(), 2)
            }
        }
    }
}
