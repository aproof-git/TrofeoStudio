// SPDX-License-Identifier: GPL-3.0-or-later
use std::{
    io::{Cursor, Read, Write},
    net::{Ipv4Addr, SocketAddrV4, TcpStream},
    sync::Arc,
    time::Duration,
};
use trofeo_display::Result;

type Decoder = gif::Decoder<Cursor<Arc<[u8]>>>;
struct Animation {
    source: Arc<[u8]>,
    reader: Decoder,
    screen: gif_dispose::Screen,
    due: Duration,
}
impl Animation {
    fn open(source: Arc<[u8]>, w: usize, h: usize) -> Result<Self> {
        let mut options = gif::DecodeOptions::new();
        options.check_frame_consistency(true);
        let reader = options.read_info(Cursor::new(source.clone()))?;
        if (reader.width() as usize, reader.height() as usize) != (w, h) || w*h > 4194304 {
            return Err("Invalid GIF dimensions".into());
        }
        let screen = gif_dispose::Screen::new_decoder(&reader);
        Ok(Self {source, reader, screen, due: Duration::ZERO})
    }
    fn advance(&mut self, now: Duration, w: usize, h: usize) -> Result<bool> {
        if self.due > now {return Ok(false)}
        for _ in 0..4 {
            if let Some(frame) = self.reader.read_next_frame()? {
                self.screen.blit_frame(frame)?;
                self.due += Duration::from_millis(frame.delay.max(2) as u64 * 10);
            } else {
                let due = self.due;
                *self = Self::open(self.source.clone(), w, h)?;
                let frame = self.reader.read_next_frame()?.ok_or("Empty GIF")?;
                self.screen.blit_frame(frame)?;
                self.due = due + Duration::from_millis(frame.delay.max(2) as u64 * 10);
            }
            if self.due > now {break}
        }
        if self.due <= now {self.due = now + Duration::from_millis(20)}
        Ok(true)
    }
}

pub(super) struct Personal {
    w: usize,
    h: usize,
    animation: Option<Animation>,
    rgb: Vec<u8>,
    x: Vec<Option<usize>>,
    y: Vec<Option<usize>>,
    cached: Vec<u8>,
}
fn axis(src: usize, dst: usize, scale: f64, anchor: u8, shift: i32) -> Vec<Option<usize>> {
    let start = (dst as f64 - src as f64 * scale) * f64::from(anchor) / 2.0 + f64::from(shift);
    (0..dst).map(|p| {
        let i = ((p as f64 + 0.5 - start) / scale).floor();
        (i >= 0.0 && i < src as f64).then_some(i as usize)
    }).collect()
}
impl Personal {
    pub(super) fn receive(vertical: bool) -> Result<Option<Self>> {
        let ticket = std::env::var("TROFEO_STUDIO_MEDIA").unwrap_or_default();
        if ticket.is_empty() {return Ok(None)}
        let (port,key) = ticket.split_once(':').ok_or("Invalid media ticket")?;
        let port = port.parse::<u16>()?;
        if port < 1024 || !(24..=64).contains(&key.len()) || !key.bytes().all(|b| b.is_ascii_alphanumeric()) {
            return Err("Invalid media ticket".into());
        }
        let addr = SocketAddrV4::new(Ipv4Addr::LOCALHOST,port);
        let mut socket = TcpStream::connect_timeout(&addr.into(),Duration::from_secs(2))?;
        socket.set_read_timeout(Some(Duration::from_secs(5)))?;
        socket.set_write_timeout(Some(Duration::from_secs(2)))?;
        socket.write_all(key.as_bytes())?;
        let mut size = [0;4];
        socket.read_exact(&mut size)?;
        let len = u32::from_be_bytes(size) as usize;
        if !(21..=67108884).contains(&len) {return Err("Invalid media length".into())}
        let mut header = [0u8;20];
        socket.read_exact(&mut header)?;
        let mut data = vec![0;len-20];
        socket.read_exact(&mut data)?;
        Ok(Some(Self::load(header,data,vertical)?))
    }
    fn load(head: [u8;20], mut rgb: Vec<u8>, vertical: bool) -> Result<Self> {
        let int = |i:usize| i32::from_be_bytes([head[i],head[i+1],head[i+2],head[i+3]]);
        let (w,h) = (int(12) as usize,int(16) as usize);
        if !(1..=8192).contains(&w) || !(1..=8192).contains(&h) || w*h>16777216 ||
            head[1]>2 || head[2]>2 || int(4).unsigned_abs()>2000 || int(8).unsigned_abs()>2000 {
            return Err("Invalid media geometry".into());
        }
        let animation = match head[3] {
            0 if rgb.len()==w*h*3 => None,
            1 => Some(Animation::open(Arc::from(std::mem::take(&mut rgb)),w,h)?),
            _ => return Err("Invalid media type".into()),
        };
        let (dw,dh) = if vertical {(462,1920)} else {(1920,462)};
        let (sx,sy) = (dw as f64 / w as f64,dh as f64 / h as f64);
        let (sx,sy) = match head[0] {
            0 => (sx.min(sy),sx.min(sy)),
            1 => (sx.max(sy),sx.max(sy)),
            2 => (sx,sy),
            3 => (1.,1.),
            _ => return Err("Invalid media fit".into()),
        };
        Ok(Self {w,h,animation,rgb,x:axis(w,dw,sx,head[1],int(4)),
            y:axis(h,dh,sy,head[2],int(8)),cached:vec![]})
    }
    pub(super) fn frame(&mut self, now: Duration, solid: [u8;3]) -> Result<Vec<u8>> {
        if let Some(a)=self.animation.as_mut() {
            if !a.advance(now,self.w,self.h)? {return Ok(self.cached.clone())}
            self.rgb.clear();
            for p in a.screen.pixels_rgba().pixels() {
                self.rgb.extend_from_slice(&if p.a==0 {solid} else {[p.r,p.g,p.b]});
            }
        } else if !self.cached.is_empty() {return Ok(self.cached.clone())}
        if self.rgb.len()!=self.w*self.h*3 {return Err("Invalid image data".into())}
        self.cached = solid.repeat(self.x.len()*self.y.len());
        for (row,sy) in self.y.iter().enumerate() {
            let Some(y)=*sy else {continue};
            for (col,sx) in self.x.iter().enumerate() {
                let Some(x)=*sx else {continue};
                let i=(y*self.w+x)*3;
                let j=(row*self.x.len()+col)*3;
                self.cached[j..j+3].copy_from_slice(&self.rgb[i..i+3]);
            }
        }
        Ok(self.cached.clone())
    }
}
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn geometry_and_static() -> Result<()> {
        assert_eq!(axis(2,4,1.,1,0),vec![None,Some(0),Some(1),None]);
        assert_eq!(axis(2,2,1.,0,1),vec![None,Some(0)]);
        let mut h=[0;20];h[0]=2;h[15]=1;h[19]=1;
        assert!(Personal::load(h,vec![1,2],true).is_err());
        for vertical in [true,false] {
            let mut pic=Personal::load(h,vec![1,2,3],vertical)?;
            assert_eq!(pic.frame(Duration::ZERO,[0;3])?,[1u8,2,3].repeat(462*1920));
        }
        Ok(())
    }
    #[test]
    fn gif_loops() -> Result<()> {
        let mut h=[0;20];h[0]=2;h[3]=1;h[15]=1;h[19]=1;
        let mut data=b"GIF89a\x01\0\x01\0\x80\0\0\xff\0\0\0\xff\0".to_vec();
        for index in [0x44,0x4c] {
            data.extend_from_slice(b"\x21\xf9\x04\0\x05\0\0\0\x2c\0\0\0\0\x01\0\x01\0\0\x02\x02");
            data.extend_from_slice(&[index,1,0]);
        }
        data.push(0x3b);
        let mut pic=Personal::load(h,data,true)?;
        for (ms,expected) in [(0,[255,0,0]),(49,[255,0,0]),(50,[0,255,0]),(100,[255,0,0])] {
            assert_eq!(&pic.frame(Duration::from_millis(ms),[0;3])?[..3],&expected);
        }
        Ok(())
    }
}
