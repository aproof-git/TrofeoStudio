mod atlas;
mod live;
mod metrics;
mod studio;
use rusb::{Context, DeviceHandle, Direction, TransferType, UsbContext};
use std::{io::Write, time::Duration};
use trofeo_display::{chart, supported, transfer, Bulk, Result};

struct Link {
    handle: DeviceHandle<Context>,
    input: u8,
    output: u8,
}
impl Bulk for Link {
    fn write(&self, data: &[u8], timeout: Duration) -> Result<usize> {
        Ok(self.handle.write_bulk(self.output, data, timeout)?)
    }
    fn read(&self, data: &mut [u8], timeout: Duration) -> Result<usize> {
        Ok(self.handle.read_bulk(self.input, data, timeout)?)
    }
}
fn renderer(name: &str) -> bool {
    matches!(
        name.to_ascii_lowercase().trim_end_matches(".exe"),
        "trofeo_lcd" | "trofeo-lcd" | "trcc"
    )
}
#[cfg(windows)]
fn busy() -> Result<bool> {
    let path = std::path::PathBuf::from(std::env::var("SystemRoot")?).join("System32/tasklist.exe");
    let list = std::process::Command::new(path)
        .args(["/NH", "/FO", "CSV"])
        .output()?;
    if !list.status.success() || !list.stdout.starts_with(b"\"") {
        return Err("tasklist failed / Prozessprüfung fehlgeschlagen".into());
    }
    Ok(String::from_utf8_lossy(&list.stdout)
        .lines()
        .any(|line| renderer(line.split('"').nth(1).unwrap_or_default())))
}
#[cfg(target_os = "linux")]
fn busy() -> Result<bool> {
    for p in std::fs::read_dir("/proc")? {
        let p = p?;
        if p.file_name().to_string_lossy().parse::<u32>().is_ok() {
            if let Ok(name) = std::fs::read_to_string(p.path().join("comm")) {
                if renderer(name.trim()) {
                    return Ok(true);
                }
            }
        }
    }
    Ok(false)
}
fn run() -> Result<()> {
    let args: Vec<_> = std::env::args().skip(1).collect();
    let args: Vec<_> = args.iter().map(String::as_str).collect();
    let mut scene = None;
    let mode=match args.as_slice(){
        ["probe"]=>None,
 ["studio","trofeo-9.16",o @ ("portrait"|"landscape"),name,root,"24"|"30","420"|"422"]=>{
 let mut a=atlas::Atlas::open(root,name,*o=="portrait")?;
 a.full_chroma_y=args[6]=="422";
 scene=Some(a);Some(*o=="portrait")},
 ["atlas","trofeo-9.16",o @ ("portrait"|"landscape"),name,root]=>{scene=Some(atlas::Atlas::open(root,name,*o=="portrait")?);Some(*o=="portrait")},
 ["studio-preview",o @ ("portrait"|"landscape"),name,root,file]=>{
    let mut a=atlas::Atlas::open(root,name,*o=="portrait")?;
    let text=std::io::read_to_string(std::io::stdin().lock())?;
    if !text.is_empty(){a.set_layout(&text)?;}
    return a.preview(file)
 },
 ["atlas-preview",o @ ("portrait"|"landscape"),name,root,file]=>return atlas::Atlas::open(root,name,*o=="portrait")?.preview(file),
        ["test"|"live","trofeo-9.16",o @ ("portrait"|"landscape")]=>Some(*o=="portrait"),
        ["preview",o @ ("portrait"|"landscape"),path]=>{
            let bytes=chart(*o=="portrait")?;
            std::fs::OpenOptions::new().write(true).create_new(true).open(path)?.write_all(&bytes)?;
            return Ok(())
        }
        _=>return Err("trofeo-display probe | preview portrait|landscape FILE.jpg | test|live trofeo-9.16 portrait|landscape | atlas trofeo-9.16 portrait|landscape NAME ROOT | atlas-preview portrait|landscape NAME ROOT FILE.jpg".into())
    };
    let mut devices = vec![];
    let context = Context::new()
        .map_err(|e| format!("USB initialization failed / USB-Start fehlgeschlagen: {e}"))?;
    for dev in context.devices()?.iter() {
        let desc = dev.device_descriptor()?;
        if supported(desc.vendor_id(), desc.product_id()) {
            println!(
                "0416:{:04x} bus={} address={}",
                desc.product_id(),
                dev.bus_number(),
                dev.address()
            );
            devices.push((dev, desc.product_id()))
        }
    }
    let Some(portrait) = mode else {
        println!("USB candidates / Kandidaten: {}", devices.len());
        return Ok(());
    };
    if devices.len() != 1 {
        return Err("Expected one candidate / Genau ein Kandidat erforderlich".into());
    }
    let (dev, pid) = devices.remove(0);
    let config = dev.active_config_descriptor()?;
    let mut pairs = vec![];
    for iface in config.interfaces() {
        for alt in iface.descriptors().filter(|a| a.setting_number() == 0) {
            let mut input = vec![];
            let mut output = vec![];
            for ep in alt
                .endpoint_descriptors()
                .filter(|ep| ep.transfer_type() == TransferType::Bulk)
            {
                match ep.direction() {
                    Direction::In => input.push(ep.address()),
                    Direction::Out => output.push(ep.address()),
                }
            }
            if !input.is_empty() && !output.is_empty() {
                if input.len() != 1 || output.len() != 1 {
                    return Err("Ambiguous endpoints / Mehrdeutige Endpunkte".into());
                }
                pairs.push((iface.number(), input[0], output[0]))
            }
        }
    }
    if pairs.len() != 1 {
        return Err("Expected one bulk pair / Genau ein Bulk-Paar erforderlich".into());
    }
    let (iface, input, output) = pairs[0];
    if busy()? {
        return Err("Stop LCD renderer and TRCC first / Erst LCD-Treiber und TRCC beenden".into());
    }
    let link = Link {
        handle: dev.open()?,
        input,
        output,
    };
    link.handle.claim_interface(iface)?;
    println!("interface={iface} IN={input:#04x} OUT={output:#04x}");
    let live = args[0] == "live";
    let result = if args[0] == "studio" {
        studio::run(&link, pid, scene.as_mut().unwrap(), args[5].parse()?)
    } else if let Some(ref mut a) = scene {
        a.run(&link, pid)
    } else if live {
        live::run(&link, pid, portrait)
    } else {
        transfer(&link, pid, portrait)
    };
    let released = link.handle.release_interface(iface);
    let n = result?;
    released?;
    if !live && scene.is_none() {
        println!("Response / Antwort: {n} bytes. Check white arrow / Weißen Pfeil prüfen.");
    }
    Ok(())
}
fn main() {
    if let Err(e) = run() {
        eprintln!("STOP: {e}");
        std::process::exit(1)
    }
}
#[test]
fn process_names() {
    assert!(renderer("Trofeo_LCD.exe"));
    assert!(renderer("trofeo_lcd"));
    assert!(!renderer("TrofeoStudio.exe"))
}
