// SPDX-License-Identifier: GPL-3.0-or-later
use crate::{atlas::Atlas, metrics::Values};
use std::{
    io::{self, BufRead, Write},
    sync::mpsc,
    thread,
    time::{Duration, Instant},
};
use trofeo_display::{Bulk, Result, Stream};

// Only names supported by Studio cross the pipe. Keep automatic host
// metrics for fields that do not have a Studio sensor (e.g. RAM).
const FIELDS: &[&str] = &[
    "ram",
    "ram_used",
    "cpu_temp",
    "gpu_temp",
    "cpu",
    "gpu",
    "cpu_power",
    "gpu_power",
    "cpu_freq",
    "CCD",
    "HOT",
    "VRAM",
    "PUMP",
    "RAD",
    "REAR",
    "TOP",
    "GPU1",
    "GPU2",
    "DIMM1",
    "DIMM2",
    "SSD1",
    "SSD2",
    "DELTA",
];
fn overlay(v: &mut Values, line: &str) -> Result<()> {
    let obj: serde_json::Value = serde_json::from_str(line)?;
    let obj = obj.as_object().ok_or("Expected sensor object")?;
    for &k in FIELDS {
        if let Some(value) = obj.get(k) {
            v.remove(k);
            if let Some(n) = value.as_f64().map(|n| n as f32).filter(|n| n.is_finite()) {
                v.insert(k, n);
            }
        }
    }
    Ok(())
}

pub fn run(io: &impl Bulk, pid: u16, a: &mut Atlas, hz: u32) -> Result<usize> {
    let (tx, rx) = mpsc::sync_channel(2);
    thread::spawn(move || {
        for l in io::stdin().lock().lines() {
            let Ok(l) = l else { break };
            if l.len() > 32768 || tx.send(l).is_err() {
                break;
            }
        }
    });
    pump(io, pid, a, hz, rx)
}

fn pump(
    io: &impl Bulk,
    pid: u16,
    a: &mut Atlas,
    hz: u32,
    rx: mpsc::Receiver<String>,
) -> Result<usize> {
    if !matches!(hz, 24 | 30) {
        return Err("Expected 24/30".into());
    }
    let mut line = rx.recv_timeout(Duration::from_secs(8))?;
    if let Some(layout) = serde_json::from_str::<serde_json::Value>(&line)?["_layout"].as_str() {
        a.set_layout(layout)?;
    }
    overlay(&mut Values::new(), &line)?;
    let mut link = Stream::connect(io, pid)?;
    #[cfg(target_os = "linux")]
    let host = crate::metrics::monitor();
    let period = Duration::from_secs_f64(1. / hz as f64);
    let mut last = 0;
    thread::scope(|scope| -> Result<()> {
        let (send, frames) = mpsc::sync_channel(0);
        let start = Instant::now();
        scope.spawn(move || {
            let mut heartbeat = start;
            #[cfg(target_os = "linux")]
            let mut sample = (start, Values::new());
            loop {
                match rx.try_recv() {
                    Ok(msg) => {
                        line = msg;
                        heartbeat = Instant::now();
                    }
                    Err(mpsc::TryRecvError::Disconnected) => break,
                    Err(mpsc::TryRecvError::Empty) => {}
                }
                if heartbeat.elapsed() > Duration::from_secs(8) {
                    let _ = send.send(Err("Studio heartbeat timed out".to_string()));
                    break;
                }
                #[cfg(target_os = "linux")]
                let mut values = {
                    for v in host.try_iter() {
                        sample = v
                    }
                    if sample.0.elapsed() > Duration::from_secs(4) {
                        sample.1.clear()
                    }
                    sample.1.clone()
                };
                #[cfg(windows)]
                let mut values = Values::new();
                // A game FPS field must never display USB throughput.
                let frame = overlay(&mut values, &line)
                    .and_then(|_| a.frame(start.elapsed(), &values, None, true))
                    .map_err(|e| e.to_string());
                if send.send(frame).is_err() {
                    break;
                }
            }
        });
        let mut due = start;
        let mut count = 0;
        let mut stamp = start;
        loop {
            thread::sleep(due.saturating_duration_since(Instant::now()));
            let Ok(frame) = frames.recv() else { break };
            due = Instant::now() + period;
            last = link.send(&frame?)?;
            if last != 512 {
                return Err(format!("Short display response: {last}").into());
            }
            count += 1;
            if count == 1 && stamp == start {
                println!("READY");
                io::stdout().flush()?
            }
            if stamp.elapsed() >= Duration::from_secs(1) {
                println!("RATE {:.2}", count as f64 / stamp.elapsed().as_secs_f64());
                io::stdout().flush()?;
                stamp = Instant::now();
                count = 0;
            }
        }
        Ok(())
    })?;
    Ok(last)
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn mappings() -> Result<()> {
        let mut v = Values::from([("ram", 43.), ("cpu_temp", 33.)]);
        overlay(&mut v, r#"{"cpu_temp":null,"RAD":1250,"gpu":0}"#)?;
        assert_eq!(v, Values::from([("ram", 43.), ("RAD", 1250.), ("gpu", 0.)]));
        assert!(overlay(&mut v, "[]").is_err());
        Ok(())
    }
    #[test]
    fn shutdown() -> Result<()> {
        struct Mock;
        impl Bulk for Mock {
            fn write(&self, data: &[u8], _: Duration) -> Result<usize> {
                Ok(data.len())
            }
            fn read(&self, data: &mut [u8], _: Duration) -> Result<usize> {
                data[..2].copy_from_slice(&[3, 255]);
                data[8] = 1;
                data[20] = 2;
                Ok(512)
            }
        }
        let mut a = Atlas::open("../artwork/Atlas", "Duel", true)?;
        for (hz, full) in [(24, false), (30, true)] {
            a.full_chroma_y = full;
            let b = a.frame(Duration::ZERO, &Values::new(), None, true)?;
            let sof = b.windows(2).position(|w| w == [255, 192]).unwrap();
            assert_eq!(b[sof + 11], if full { 0x21 } else { 0x22 });
            let (tx, rx) = mpsc::channel();
            tx.send("{}".to_owned())?;
            thread::spawn(move || {
                thread::sleep(Duration::from_millis(650));
                drop(tx)
            });
            assert_eq!(pump(&Mock, 0x5408, &mut a, hz, rx)?, 512);
        }
        Ok(())
    }
}
