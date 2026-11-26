//! A port of the parts of Go's `time` package that the expression language
//! exposes: `time.Time`, `time.Duration`, `*time.Location`, the reference
//! layout based formatter and parser, and the IANA time zone database reader.

use std::cell::RefCell;
use std::collections::HashMap;
use std::fmt;
use std::rc::Rc;

pub const NANOSECOND: i64 = 1;
pub const MICROSECOND: i64 = 1000;
pub const MILLISECOND: i64 = 1000 * MICROSECOND;
pub const SECOND: i64 = 1000 * MILLISECOND;
pub const MINUTE: i64 = 60 * SECOND;
pub const HOUR: i64 = 60 * MINUTE;

const SECONDS_PER_MINUTE: i64 = 60;
const SECONDS_PER_HOUR: i64 = 60 * SECONDS_PER_MINUTE;
const SECONDS_PER_DAY: i64 = 24 * SECONDS_PER_HOUR;

const DAYS_BEFORE: [i64; 13] = [0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334, 365];

const LONG_MONTH_NAMES: [&str; 12] = [
    "January",
    "February",
    "March",
    "April",
    "May",
    "June",
    "July",
    "August",
    "September",
    "October",
    "November",
    "December",
];

const LONG_DAY_NAMES: [&str; 7] = [
    "Sunday",
    "Monday",
    "Tuesday",
    "Wednesday",
    "Thursday",
    "Friday",
    "Saturday",
];

pub const RFC3339: &str = "2006-01-02T15:04:05Z07:00";
pub const RFC822: &str = "02 Jan 06 15:04 MST";
pub const RFC850: &str = "Monday, 02-Jan-06 15:04:05 MST";
pub const RFC1123: &str = "Mon, 02 Jan 2006 15:04:05 MST";

/// `time.Month`. Stored as the Go value (1..=12 for valid months).
pub fn month_name(m: i64) -> String {
    if (1..=12).contains(&m) {
        LONG_MONTH_NAMES[(m - 1) as usize].to_string()
    } else {
        format!("%!Month({m})")
    }
}

/// `time.Weekday`.
pub fn weekday_name(d: i64) -> String {
    if (0..=6).contains(&d) {
        LONG_DAY_NAMES[d as usize].to_string()
    } else {
        format!("%!Weekday({d})")
    }
}

// ---------------------------------------------------------------------------
// Durations
// ---------------------------------------------------------------------------

/// Formats a duration like `time.Duration.String`.
pub fn duration_string(d: i64) -> String {
    let neg = d < 0;
    let mut u = d.unsigned_abs();
    let mut out: Vec<u8> = Vec::with_capacity(32);

    if u < SECOND as u64 {
        if u == 0 {
            return "0s".to_string();
        }
        let prec;
        let unit: &str;
        if u < MICROSECOND as u64 {
            prec = 0;
            unit = "ns";
        } else if u < MILLISECOND as u64 {
            prec = 3;
            unit = "\u{b5}s";
        } else {
            prec = 6;
            unit = "ms";
        }
        let frac = fmt_frac(&mut out, u, prec);
        u = frac;
        let mut head = u.to_string().into_bytes();
        head.extend_from_slice(&out);
        out = head;
        out.extend_from_slice(unit.as_bytes());
    } else {
        let frac = fmt_frac(&mut out, u, 9);
        u = frac;
        let mut head = (u % 60).to_string().into_bytes();
        head.extend_from_slice(&out);
        out = head;
        out.push(b's');
        u /= 60;
        if u > 0 {
            let mut head = (u % 60).to_string().into_bytes();
            head.push(b'm');
            head.extend_from_slice(&out);
            out = head;
            u /= 60;
            if u > 0 {
                let mut head = u.to_string().into_bytes();
                head.push(b'h');
                head.extend_from_slice(&out);
                out = head;
            }
        }
    }

    let mut s = String::from_utf8(out).unwrap_or_default();
    if neg {
        s.insert(0, '-');
    }
    s
}

/// Writes the fractional part of `u` with `prec` digits into `out`, omitting
/// trailing zeros, and returns the remaining integer part.
fn fmt_frac(out: &mut Vec<u8>, mut u: u64, prec: u32) -> u64 {
    let mut digits: Vec<u8> = Vec::new();
    let mut print = false;
    for _ in 0..prec {
        let digit = u % 10;
        print = print || digit != 0;
        if print {
            digits.push(b'0' + digit as u8);
        }
        u /= 10;
    }
    if print {
        digits.push(b'.');
    }
    digits.reverse();
    let mut rest = std::mem::take(out);
    digits.extend_from_slice(&rest);
    rest = digits;
    *out = rest;
    u
}

/// Ports `time.ParseDuration`.
pub fn parse_duration(s: &str) -> Result<i64, String> {
    let orig = s;
    let invalid = || format!("time: invalid duration {}", quote(orig));
    let mut s = s;
    let mut d: i64 = 0;
    let mut neg = false;

    if let Some(rest) = s.strip_prefix('-') {
        neg = true;
        s = rest;
    } else if let Some(rest) = s.strip_prefix('+') {
        s = rest;
    }
    if s == "0" {
        return Ok(0);
    }
    if s.is_empty() {
        return Err(invalid());
    }
    while !s.is_empty() {
        // The next character must be [0-9.]
        if !(s.starts_with('.') || s.starts_with(|c: char| c.is_ascii_digit())) {
            return Err(invalid());
        }
        let before = s.len();
        let (mut v, rest) = leading_int(s).ok_or_else(invalid)?;
        let pre = before != rest.len();
        s = rest;

        let mut f: i64 = 0;
        let mut scale: f64 = 1.0;
        let mut post = false;
        if let Some(rest) = s.strip_prefix('.') {
            let before = rest.len();
            let (frac, fscale, rest) = leading_fraction(rest);
            f = frac;
            scale = fscale;
            post = before != rest.len();
            s = rest;
        }
        if !pre && !post {
            return Err(invalid());
        }

        // Consume the unit.
        let mut i = 0usize;
        for (idx, c) in s.char_indices() {
            if c == '.' || c.is_ascii_digit() {
                break;
            }
            i = idx + c.len_utf8();
        }
        if i == 0 {
            return Err(format!("time: missing unit in duration {}", quote(orig)));
        }
        let unit_str = &s[..i];
        s = &s[i..];
        let unit = match unit_str {
            "ns" => NANOSECOND,
            "us" | "\u{b5}s" | "\u{3bc}s" => MICROSECOND,
            "ms" => MILLISECOND,
            "s" => SECOND,
            "m" => MINUTE,
            "h" => HOUR,
            _ => {
                return Err(format!(
                    "time: unknown unit {} in duration {}",
                    quote(unit_str),
                    quote(orig)
                ))
            }
        };
        if v > i64::MAX / unit {
            return Err(invalid());
        }
        v *= unit;
        if f > 0 {
            v += (f as f64 * (unit as f64 / scale)) as i64;
            if v < 0 {
                return Err(invalid());
            }
        }
        d = d.checked_add(v).ok_or_else(invalid)?;
        if d < 0 {
            return Err(invalid());
        }
    }
    if neg {
        return Ok(-d);
    }
    Ok(d)
}

fn leading_int(s: &str) -> Option<(i64, &str)> {
    let bytes = s.as_bytes();
    let mut i = 0usize;
    let mut x: i64 = 0;
    while i < bytes.len() && bytes[i].is_ascii_digit() {
        if x > i64::MAX / 10 {
            return None;
        }
        x = x * 10 + (bytes[i] - b'0') as i64;
        if x < 0 {
            return None;
        }
        i += 1;
    }
    Some((x, &s[i..]))
}

fn leading_fraction(s: &str) -> (i64, f64, &str) {
    let bytes = s.as_bytes();
    let mut i = 0usize;
    let mut x: i64 = 0;
    let mut scale = 1.0f64;
    let mut overflow = false;
    while i < bytes.len() && bytes[i].is_ascii_digit() {
        if overflow {
            i += 1;
            continue;
        }
        if x > i64::MAX / 10 {
            overflow = true;
            i += 1;
            continue;
        }
        let y = x * 10 + (bytes[i] - b'0') as i64;
        if y < 0 {
            overflow = true;
            i += 1;
            continue;
        }
        x = y;
        scale *= 10.0;
        i += 1;
    }
    (x, scale, &s[i..])
}

fn quote(s: &str) -> String {
    crate::govalue::quote_go_string(s)
}

// ---------------------------------------------------------------------------
// Locations
// ---------------------------------------------------------------------------

#[derive(Clone, Debug, PartialEq, Eq)]
struct Zone {
    name: String,
    offset: i32,
    is_dst: bool,
}

#[derive(Clone, Debug, PartialEq, Eq)]
struct ZoneTrans {
    when: i64,
    index: usize,
    is_std: bool,
    is_utc: bool,
}

/// `time.Location`.
#[derive(Debug)]
pub struct Location {
    name: String,
    zone: Vec<Zone>,
    tx: Vec<ZoneTrans>,
    /// The `TZ` style rule that extends the zone past its last transition.
    extend: String,
}

impl PartialEq for Location {
    fn eq(&self, other: &Self) -> bool {
        self.name == other.name
            && self.zone == other.zone
            && self.tx == other.tx
            && self.extend == other.extend
    }
}

impl Eq for Location {}

impl Location {
    pub fn name(&self) -> &str {
        &self.name
    }

    /// `(*Location).String`
    pub fn to_go_string(&self) -> String {
        self.name.clone()
    }

    /// How `fmt` prints the dereferenced `time.Location` struct.
    pub fn to_struct_string(&self) -> String {
        let zones: Vec<String> = self
            .zone
            .iter()
            .map(|z| format!("{{{} {} {}}}", z.name, z.offset, z.is_dst))
            .collect();
        let transitions: Vec<String> = self
            .tx
            .iter()
            .map(|t| format!("{{{} {} {} {}}}", t.when, t.index, t.is_std, t.is_utc))
            .collect();
        format!(
            "{{{} [{}] [{}]  0 0 <nil>}}",
            self.name,
            zones.join(" "),
            transitions.join(" ")
        )
    }

    fn fixed(name: &str, offset: i32) -> Location {
        Location {
            name: name.to_string(),
            zone: vec![Zone {
                name: name.to_string(),
                offset,
                is_dst: false,
            }],
            tx: Vec::new(),
            extend: String::new(),
        }
    }

    /// Returns the zone name, offset, the half-open interval during which the
    /// zone is in effect and whether it is daylight saving time, like
    /// `(*Location).lookup`.
    fn lookup(&self, sec: i64) -> ZoneInfo {
        if self.zone.is_empty() {
            return ZoneInfo {
                name: "UTC".to_string(),
                offset: 0,
                start: i64::MIN,
                end: i64::MAX,
                is_dst: false,
            };
        }
        if self.tx.is_empty() || sec < self.tx[0].when {
            let z = &self.zone[self.lookup_first_zone()];
            let end = self.tx.first().map_or(i64::MAX, |t| t.when);
            return ZoneInfo {
                name: z.name.clone(),
                offset: z.offset,
                start: i64::MIN,
                end,
                is_dst: z.is_dst,
            };
        }
        // Binary search for the last transition at or before sec.
        let mut lo = 0usize;
        let mut hi = self.tx.len();
        let mut end = i64::MAX;
        while hi - lo > 1 {
            let m = lo + (hi - lo) / 2;
            if sec < self.tx[m].when {
                end = self.tx[m].when;
                hi = m;
            } else {
                lo = m;
            }
        }
        // Past the last known transition the rule of the `TZ` style
        // extension string applies.
        if lo == self.tx.len() - 1 && !self.extend.is_empty() {
            if let Some(info) = tzset(&self.extend, self.tx[lo].when, sec) {
                return info;
            }
        }
        let z = &self.zone[self.tx[lo].index];
        ZoneInfo {
            name: z.name.clone(),
            offset: z.offset,
            start: self.tx[lo].when,
            end,
            is_dst: z.is_dst,
        }
    }

    fn lookup_first_zone(&self) -> usize {
        // Case 1: the first zone is unused.
        if !self.tx.iter().any(|t| t.index == 0) {
            return 0;
        }
        // Case 2: the first transition is to daylight saving time; find the
        // standard zone that precedes it.
        if let Some(first) = self.tx.first() {
            if self.zone[first.index].is_dst {
                for zi in (0..first.index).rev() {
                    if !self.zone[zi].is_dst {
                        return zi;
                    }
                }
            }
        }
        // Case 3: the first standard zone.
        for (i, z) in self.zone.iter().enumerate() {
            if !z.is_dst {
                return i;
            }
        }
        // Case 4: give up.
        0
    }

    /// Looks up a zone by abbreviation, like `(*Location).lookupName`.
    fn lookup_name(&self, name: &str, unix: i64) -> Option<i32> {
        // First try for a zone with the given name that is in effect at some
        // point near the given time.
        for z in &self.zone {
            if z.name == name {
                let info = self.lookup(unix - z.offset as i64);
                if info.name == z.name {
                    return Some(info.offset);
                }
            }
        }
        // Otherwise fall back to any zone with that name.
        self.zone.iter().find(|z| z.name == name).map(|z| z.offset)
    }
}

/// The result of a zone lookup.
struct ZoneInfo {
    name: String,
    offset: i32,
    start: i64,
    end: i64,
    is_dst: bool,
}

thread_local! {
    static LOCATION_CACHE: RefCell<HashMap<String, Option<Rc<Location>>>> =
        RefCell::new(HashMap::new());
    static LOCAL: RefCell<Option<Rc<Location>>> = const { RefCell::new(None) };
}

pub fn utc() -> Rc<Location> {
    thread_local! {
        static UTC: Rc<Location> = Rc::new(Location {
            name: "UTC".to_string(),
            zone: Vec::new(),
            tx: Vec::new(),
            extend: String::new(),
        });
    }
    UTC.with(|l| l.clone())
}

pub fn fixed_zone(name: &str, offset: i32) -> Rc<Location> {
    Rc::new(Location::fixed(name, offset))
}

/// `time.Local`, resolved from the `TZ` environment variable like Go does.
pub fn local() -> Rc<Location> {
    if let Some(loc) = LOCAL.with(|l| l.borrow().clone()) {
        return loc;
    }
    let loc = resolve_local();
    LOCAL.with(|l| *l.borrow_mut() = Some(loc.clone()));
    loc
}

fn resolve_local() -> Rc<Location> {
    match std::env::var("TZ") {
        Err(_) => load_tzfile_path("/etc/localtime", "Local").unwrap_or_else(utc),
        Ok(tz) if tz.is_empty() => utc(),
        Ok(tz) => {
            let name = tz.strip_prefix(':').unwrap_or(&tz);
            if name == "UTC" || name.is_empty() {
                return utc();
            }
            match load_location(name) {
                Ok(loc) => {
                    let renamed = Location {
                        name: loc.name.clone(),
                        zone: loc.zone.clone(),
                        tx: loc.tx.clone(),
                        extend: loc.extend.clone(),
                    };
                    Rc::new(renamed)
                }
                Err(_) => utc(),
            }
        }
    }
}

/// `time.LoadLocation`.
pub fn load_location(name: &str) -> Result<Rc<Location>, String> {
    if name.is_empty() || name == "UTC" {
        return Ok(utc());
    }
    if name == "Local" {
        return Ok(local());
    }
    if name.contains("..") || name.starts_with('/') || name.starts_with('\\') {
        return Err(format!("unknown time zone {name}"));
    }
    if let Some(cached) = LOCATION_CACHE.with(|c| c.borrow().get(name).cloned()) {
        return cached.ok_or_else(|| format!("unknown time zone {name}"));
    }
    let path = format!("/usr/share/zoneinfo/{name}");
    let result = load_tzfile_path(&path, name);
    LOCATION_CACHE.with(|c| {
        c.borrow_mut().insert(name.to_string(), result.clone());
    });
    result.ok_or_else(|| format!("unknown time zone {name}"))
}

fn load_tzfile_path(path: &str, name: &str) -> Option<Rc<Location>> {
    let data = std::fs::read(path).ok()?;
    parse_tzfile(&data, name).map(Rc::new)
}

struct Reader<'a> {
    data: &'a [u8],
    pos: usize,
}

impl<'a> Reader<'a> {
    fn new(data: &'a [u8]) -> Self {
        Reader { data, pos: 0 }
    }

    fn take(&mut self, n: usize) -> Option<&'a [u8]> {
        if self.pos + n > self.data.len() {
            return None;
        }
        let out = &self.data[self.pos..self.pos + n];
        self.pos += n;
        Some(out)
    }

    fn big4(&mut self) -> Option<u32> {
        let b = self.take(4)?;
        Some(u32::from_be_bytes([b[0], b[1], b[2], b[3]]))
    }

    fn big8(&mut self) -> Option<i64> {
        let b = self.take(8)?;
        Some(i64::from_be_bytes([
            b[0], b[1], b[2], b[3], b[4], b[5], b[6], b[7],
        ]))
    }
}

/// Parses a TZif file, like `time.LoadLocationFromTZData`.
fn parse_tzfile(data: &[u8], name: &str) -> Option<Location> {
    let mut r = Reader::new(data);
    if r.take(4)? != b"TZif" {
        return None;
    }
    let header = r.take(16)?;
    let version = header[0];
    if version != 0 && !(b'2'..=b'4').contains(&version) {
        return None;
    }
    // Six big-endian 32-bit counts: isutcnt, isstdcnt, leapcnt, timecnt,
    // typecnt and charcnt.
    let mut counts = [0u32; 6];
    for count in counts.iter_mut() {
        *count = r.big4()?;
    }
    let mut time_size = 4usize;
    if version > b'1' {
        // Versions above 1 repeat the data with 64-bit times; skip the 32-bit
        // block and the header that follows it, then re-read the counts.
        let skip = counts[3] as usize * 4
            + counts[3] as usize
            + counts[4] as usize * 6
            + counts[5] as usize
            + counts[2] as usize * 8
            + counts[1] as usize
            + counts[0] as usize
            + 4
            + 16;
        r.take(skip)?;
        for count in counts.iter_mut() {
            *count = r.big4()?;
        }
        time_size = 8;
    }
    build_location(
        name,
        &data[r.pos..],
        counts[0],
        counts[1],
        counts[2],
        counts[3],
        counts[4],
        counts[5],
        time_size,
    )
}

#[allow(clippy::too_many_arguments)]
fn build_location(
    name: &str,
    body: &[u8],
    isutcnt: u32,
    isstdcnt: u32,
    leapcnt: u32,
    timecnt: u32,
    typecnt: u32,
    charcnt: u32,
    time_size: usize,
) -> Option<Location> {
    let mut r = Reader::new(body);

    let mut times: Vec<i64> = Vec::with_capacity(timecnt as usize);
    for _ in 0..timecnt {
        let v = if time_size == 4 {
            r.big4()? as i32 as i64
        } else {
            r.big8()?
        };
        times.push(v);
    }
    let txzones = r.take(timecnt as usize)?.to_vec();

    let mut zone_defs: Vec<(i32, bool, usize)> = Vec::with_capacity(typecnt as usize);
    for _ in 0..typecnt {
        let off = r.big4()? as i32;
        let b = r.take(2)?;
        zone_defs.push((off, b[0] != 0, b[1] as usize));
    }
    let abbrev = r.take(charcnt as usize)?.to_vec();
    // Leap seconds, standard/wall and UT/local indicators are not needed.
    r.take(leapcnt as usize * (time_size + 4))?;
    r.take(isstdcnt as usize)?;
    r.take(isutcnt as usize)?;

    let mut zone = Vec::with_capacity(zone_defs.len());
    for (offset, is_dst, name_index) in zone_defs {
        let zname = abbrev
            .get(name_index..)
            .and_then(|s| s.iter().position(|&c| c == 0).map(|e| &s[..e]))
            .unwrap_or(&[]);
        zone.push(Zone {
            name: String::from_utf8_lossy(zname).to_string(),
            offset,
            is_dst,
        });
    }
    if zone.is_empty() {
        return None;
    }

    let mut tx = Vec::with_capacity(times.len());
    for (i, when) in times.iter().enumerate() {
        let index = *txzones.get(i)? as usize;
        if index >= zone.len() {
            return None;
        }
        tx.push(ZoneTrans {
            when: *when,
            index,
            is_std: false,
            is_utc: false,
        });
    }

    // Everything that is left is the `TZ` style extension string.
    let rest = &body[r.pos..];
    let extend = if rest.len() > 2 && rest[0] == b'\n' && rest[rest.len() - 1] == b'\n' {
        String::from_utf8_lossy(&rest[1..rest.len() - 1]).into_owned()
    } else {
        String::new()
    };

    Some(Location {
        name: name.to_string(),
        zone,
        tx,
        extend,
    })
}

/// Which day a daylight saving transition rule names.
enum RuleKind {
    /// `Jn`: the n-th day of the year, counting February 29 only in leap
    /// years.
    Julian,
    /// `n`: the n-th day of the year, zero based, counting February 29.
    DayOfYear,
    /// `Mm.w.d`: the d-th weekday of the w-th week of month m.
    MonthWeekDay,
}

/// One rule of a `TZ` style extension string.
struct Rule {
    kind: RuleKind,
    day: i64,
    week: i64,
    month: i64,
    /// The local time of day at which the rule takes effect.
    time: i64,
}

/// Evaluates a `TZ` style extension string, like `time.tzset`.
fn tzset(spec: &str, last_tx_sec: i64, sec: i64) -> Option<ZoneInfo> {
    let (mut std_name, rest) = tzset_name(spec)?;
    let (std_offset, rest) = tzset_offset(rest)?;
    // The numbers of a `TZ` string are added to local time to get UTC, the
    // other way round from the offsets used here.
    let mut std_offset = -std_offset;

    if rest.is_empty() || rest.starts_with(',') {
        // There is no daylight saving time.
        return Some(ZoneInfo {
            name: std_name,
            offset: std_offset as i32,
            start: last_tx_sec,
            end: i64::MAX,
            is_dst: false,
        });
    }

    let (mut dst_name, rest) = tzset_name(rest)?;
    let (mut dst_offset, rest) = if rest.is_empty() || rest.starts_with(',') {
        (std_offset + SECONDS_PER_HOUR, rest)
    } else {
        let (offset, rest) = tzset_offset(rest)?;
        (-offset, rest)
    };

    // The rules default to the ones of the United States.
    let rest = if rest.is_empty() {
        ",M3.2.0,M11.1.0"
    } else {
        rest
    };
    // A `TZ` string uses a comma, but the reference implementation also
    // accepts a semicolon.
    if !rest.starts_with(',') && !rest.starts_with(';') {
        return None;
    }
    let (start_rule, rest) = tzset_rule(&rest[1..])?;
    if !rest.starts_with(',') {
        return None;
    }
    let (end_rule, rest) = tzset_rule(&rest[1..])?;
    if !rest.is_empty() {
        return None;
    }

    // The seconds elapsed in the year of `sec`.
    let days = sec.div_euclid(SECONDS_PER_DAY);
    let (year, _, _) = civil_from_days(days);
    let yday = days - days_from_civil(year, 1, 1) + 1;
    let ysec = (yday - 1) * SECONDS_PER_DAY + sec % SECONDS_PER_DAY;
    let ystart = sec - ysec;

    let mut start_sec = tzrule_time(year, &start_rule, std_offset);
    let mut end_sec = tzrule_time(year, &end_rule, dst_offset);
    let mut std_is_dst = false;
    let mut dst_is_dst = true;
    // In the southern hemisphere the daylight saving period wraps the year,
    // which swaps the roles of the two zones.
    if end_sec < start_sec {
        std::mem::swap(&mut start_sec, &mut end_sec);
        std::mem::swap(&mut std_name, &mut dst_name);
        std::mem::swap(&mut std_offset, &mut dst_offset);
        std::mem::swap(&mut std_is_dst, &mut dst_is_dst);
    }

    // The interval returned is accurate around a transition and valid for the
    // whole year otherwise.
    if ysec < start_sec {
        Some(ZoneInfo {
            name: std_name,
            offset: std_offset as i32,
            start: ystart,
            end: start_sec + ystart,
            is_dst: std_is_dst,
        })
    } else if ysec >= end_sec {
        Some(ZoneInfo {
            name: std_name,
            offset: std_offset as i32,
            start: end_sec + ystart,
            end: ystart + 365 * SECONDS_PER_DAY,
            is_dst: std_is_dst,
        })
    } else {
        Some(ZoneInfo {
            name: dst_name,
            offset: dst_offset as i32,
            start: start_sec + ystart,
            end: end_sec + ystart,
            is_dst: dst_is_dst,
        })
    }
}

/// `time.tzsetName`
fn tzset_name(spec: &str) -> Option<(String, &str)> {
    if spec.is_empty() {
        return None;
    }
    if !spec.starts_with('<') {
        for (i, c) in spec.char_indices() {
            if c.is_ascii_digit() || c == ',' || c == '-' || c == '+' {
                if i < 3 {
                    return None;
                }
                return Some((spec[..i].to_string(), &spec[i..]));
            }
        }
        if spec.len() < 3 {
            return None;
        }
        return Some((spec.to_string(), ""));
    }
    let end = spec.find('>')?;
    Some((spec[1..end].to_string(), &spec[end + 1..]))
}

/// `time.tzsetOffset`, in seconds.
fn tzset_offset(spec: &str) -> Option<(i64, &str)> {
    if spec.is_empty() {
        return None;
    }
    let (neg, spec) = match spec.as_bytes()[0] {
        b'+' => (false, &spec[1..]),
        b'-' => (true, &spec[1..]),
        _ => (false, spec),
    };
    // The reference implementation permits more than POSIX does here.
    let (hours, spec) = tzset_num(spec, 0, 24 * 7)?;
    let mut offset = hours * SECONDS_PER_HOUR;
    let sign = if neg { -1 } else { 1 };
    if !spec.starts_with(':') {
        return Some((sign * offset, spec));
    }
    let (minutes, spec) = tzset_num(&spec[1..], 0, 59)?;
    offset += minutes * SECONDS_PER_MINUTE;
    if !spec.starts_with(':') {
        return Some((sign * offset, spec));
    }
    let (seconds, spec) = tzset_num(&spec[1..], 0, 59)?;
    offset += seconds;
    Some((sign * offset, spec))
}

/// `time.tzsetRule`
fn tzset_rule(spec: &str) -> Option<(Rule, &str)> {
    if spec.is_empty() {
        return None;
    }
    let (mut rule, spec) = if let Some(rest) = spec.strip_prefix('J') {
        let (day, spec) = tzset_num(rest, 1, 365)?;
        (
            Rule {
                kind: RuleKind::Julian,
                day,
                week: 0,
                month: 0,
                time: 0,
            },
            spec,
        )
    } else if let Some(rest) = spec.strip_prefix('M') {
        let (month, spec) = tzset_num(rest, 1, 12)?;
        if !spec.starts_with('.') {
            return None;
        }
        let (week, spec) = tzset_num(&spec[1..], 1, 5)?;
        if !spec.starts_with('.') {
            return None;
        }
        let (day, spec) = tzset_num(&spec[1..], 0, 6)?;
        (
            Rule {
                kind: RuleKind::MonthWeekDay,
                day,
                week,
                month,
                time: 0,
            },
            spec,
        )
    } else {
        let (day, spec) = tzset_num(spec, 0, 365)?;
        (
            Rule {
                kind: RuleKind::DayOfYear,
                day,
                week: 0,
                month: 0,
                time: 0,
            },
            spec,
        )
    };

    if !spec.starts_with('/') {
        // The default is two in the morning.
        rule.time = 2 * SECONDS_PER_HOUR;
        return Some((rule, spec));
    }
    let (offset, spec) = tzset_offset(&spec[1..])?;
    rule.time = offset;
    Some((rule, spec))
}

/// `time.tzsetNum`
fn tzset_num(spec: &str, min: i64, max: i64) -> Option<(i64, &str)> {
    if spec.is_empty() {
        return None;
    }
    let mut num = 0i64;
    for (i, c) in spec.char_indices() {
        if !c.is_ascii_digit() {
            if i == 0 || num < min {
                return None;
            }
            return Some((num, &spec[i..]));
        }
        num = num * 10 + (c as i64 - '0' as i64);
        if num > max {
            return None;
        }
    }
    if num < min {
        return None;
    }
    Some((num, ""))
}

/// `time.tzruleTime`: the seconds from the start of the year at which a rule
/// takes effect.
fn tzrule_time(year: i64, rule: &Rule, offset: i64) -> i64 {
    let seconds = match rule.kind {
        RuleKind::Julian => {
            let mut s = (rule.day - 1) * SECONDS_PER_DAY;
            if is_leap(year) && rule.day >= 60 {
                s += SECONDS_PER_DAY;
            }
            s
        }
        RuleKind::DayOfYear => rule.day * SECONDS_PER_DAY,
        RuleKind::MonthWeekDay => {
            // Zeller's congruence gives the weekday of the first of the
            // month, with Sunday as zero.
            let m1 = (rule.month + 9) % 12 + 1;
            let yy0 = if rule.month <= 2 { year - 1 } else { year };
            let yy1 = yy0.div_euclid(100);
            let yy2 = yy0.rem_euclid(100);
            let mut dow =
                ((26 * m1 - 2) / 10 + 1 + yy2 + yy2 / 4 + yy1 / 4 + 5 * yy1).rem_euclid(7);
            if dow < 0 {
                dow += 7;
            }
            // The day of the month of the first matching weekday.
            let mut d = rule.day - dow;
            if d < 0 {
                d += 7;
            }
            for _ in 1..rule.week {
                if d + 7 >= days_in_month(year, rule.month) {
                    break;
                }
                d += 7;
            }
            d += DAYS_BEFORE[(rule.month - 1) as usize];
            if is_leap(year) && rule.month > 2 {
                d += 1;
            }
            d * SECONDS_PER_DAY
        }
    };
    seconds + rule.time - offset
}

// ---------------------------------------------------------------------------
// Time
// ---------------------------------------------------------------------------

/// `time.Time`, stored as a Unix second count plus nanoseconds and a location.
#[derive(Clone, Debug)]
pub struct Time {
    sec: i64,
    nsec: i32,
    loc: Rc<Location>,
}

impl PartialEq for Time {
    fn eq(&self, other: &Self) -> bool {
        // Go's == on time.Time compares all fields; expressions always use
        // Equal, which compares instants only. DeepEqual semantics are only
        // needed for identical values, so compare instant and location name.
        self.sec == other.sec
            && self.nsec == other.nsec
            && self.loc.name == other.loc.name
            && self.loc.zone == other.loc.zone
    }
}

impl Eq for Time {}

impl Time {
    pub fn from_unix(sec: i64, nsec: i64, loc: Rc<Location>) -> Time {
        let mut sec = sec;
        let mut nsec = nsec;
        if !(0..1_000_000_000).contains(&nsec) {
            let n = nsec.div_euclid(1_000_000_000);
            sec += n;
            nsec -= n * 1_000_000_000;
        }
        Time {
            sec,
            nsec: nsec as i32,
            loc,
        }
    }

    pub fn zero() -> Time {
        // The zero time is January 1, year 1, 00:00:00 UTC.
        Time {
            sec: -62_135_596_800,
            nsec: 0,
            loc: utc(),
        }
    }

    #[allow(clippy::too_many_arguments)]
    pub fn date(
        year: i64,
        month: i64,
        day: i64,
        hour: i64,
        min: i64,
        sec: i64,
        nsec: i64,
        loc: Rc<Location>,
    ) -> Time {
        let (year, m) = norm(year, month - 1, 12);
        let month = m + 1;
        let (min, sec) = norm(min, sec, 60);
        let (hour, min) = norm(hour, min, 60);
        let (day, hour) = norm(day, hour, 24);
        let (sec, nsec) = norm(sec, nsec, 1_000_000_000);

        let mut d = days_from_civil(year, 1, 1);
        d += DAYS_BEFORE[(month - 1) as usize];
        if is_leap(year) && month >= 3 {
            d += 1;
        }
        d += day - 1;
        let mut unix =
            d * SECONDS_PER_DAY + hour * SECONDS_PER_HOUR + min * SECONDS_PER_MINUTE + sec;

        let info = loc.lookup(unix);
        if info.offset != 0 {
            let utc_candidate = unix - info.offset as i64;
            let offset = if utc_candidate < info.start {
                loc.lookup(info.start - 1).offset
            } else if utc_candidate >= info.end {
                loc.lookup(info.end).offset
            } else {
                info.offset
            };
            unix -= offset as i64;
        }
        Time::from_unix(unix, nsec, loc)
    }

    pub fn unix(&self) -> i64 {
        self.sec
    }

    pub fn unix_nano(&self) -> i64 {
        self.sec
            .wrapping_mul(1_000_000_000)
            .wrapping_add(self.nsec as i64)
    }

    pub fn unix_micro(&self) -> i64 {
        self.unix_nano().div_euclid(1000)
    }

    pub fn unix_milli(&self) -> i64 {
        self.unix_nano().div_euclid(1_000_000)
    }

    pub fn nanosecond(&self) -> i64 {
        self.nsec as i64
    }

    pub fn location(&self) -> Rc<Location> {
        self.loc.clone()
    }

    pub fn is_zero(&self) -> bool {
        self.sec == -62_135_596_800 && self.nsec == 0
    }

    pub fn in_location(&self, loc: Rc<Location>) -> Time {
        Time {
            sec: self.sec,
            nsec: self.nsec,
            loc,
        }
    }

    pub fn utc(&self) -> Time {
        self.in_location(utc())
    }

    pub fn local(&self) -> Time {
        self.in_location(local())
    }

    /// The zone name and offset in seconds in effect at this instant.
    pub fn zone(&self) -> (String, i32) {
        let info = self.loc.lookup(self.sec);
        (info.name, info.offset)
    }

    pub fn zone_bounds(&self) -> (Option<Time>, Option<Time>) {
        let info = self.loc.lookup(self.sec);
        let bound = |sec: i64| Time {
            sec,
            nsec: 0,
            loc: self.loc.clone(),
        };
        (
            (info.start != i64::MIN).then(|| bound(info.start)),
            (info.end != i64::MAX).then(|| bound(info.end)),
        )
    }

    pub fn is_dst(&self) -> bool {
        self.loc.lookup(self.sec).is_dst
    }

    /// Local wall clock seconds, used to derive calendar fields.
    fn abs(&self) -> i64 {
        self.sec + self.loc.lookup(self.sec).offset as i64
    }

    pub fn ymd(&self) -> (i64, i64, i64) {
        let abs = self.abs();
        let days = abs.div_euclid(SECONDS_PER_DAY);
        civil_from_days(days)
    }

    pub fn clock(&self) -> (i64, i64, i64) {
        let abs = self.abs();
        let mut secs = abs.rem_euclid(SECONDS_PER_DAY);
        let hour = secs / SECONDS_PER_HOUR;
        secs -= hour * SECONDS_PER_HOUR;
        let min = secs / SECONDS_PER_MINUTE;
        secs -= min * SECONDS_PER_MINUTE;
        (hour, min, secs)
    }

    pub fn year(&self) -> i64 {
        self.ymd().0
    }

    pub fn month(&self) -> i64 {
        self.ymd().1
    }

    pub fn day(&self) -> i64 {
        self.ymd().2
    }

    pub fn hour(&self) -> i64 {
        self.clock().0
    }

    pub fn minute(&self) -> i64 {
        self.clock().1
    }

    pub fn second(&self) -> i64 {
        self.clock().2
    }

    pub fn weekday(&self) -> i64 {
        let days = self.abs().div_euclid(SECONDS_PER_DAY);
        (days + 4).rem_euclid(7)
    }

    pub fn year_day(&self) -> i64 {
        let (y, _, _) = self.ymd();
        let days = self.abs().div_euclid(SECONDS_PER_DAY);
        days - days_from_civil(y, 1, 1) + 1
    }

    /// `time.Time.ISOWeek`: the ISO 8601 year and week number.
    pub fn iso_week(&self) -> (i64, i64) {
        // Shift to the Thursday of the same ISO week; the year of that
        // Thursday is the ISO year.
        let mut delta = 4 - self.weekday();
        if delta == 4 {
            delta = -3; // Sunday
        }
        let thursday = self.add_seconds(delta * SECONDS_PER_DAY);
        let (year, _, _) = thursday.ymd();
        let yday = thursday.year_day() - 1;
        (year, yday / 7 + 1)
    }

    fn add_seconds(&self, secs: i64) -> Time {
        Time {
            sec: self.sec + secs,
            nsec: self.nsec,
            loc: self.loc.clone(),
        }
    }

    pub fn add(&self, d: i64) -> Time {
        let total = self.nsec as i64 + d % 1_000_000_000;
        let mut sec = self.sec + d / 1_000_000_000;
        let mut nsec = total;
        if nsec >= 1_000_000_000 {
            sec += 1;
            nsec -= 1_000_000_000;
        } else if nsec < 0 {
            sec -= 1;
            nsec += 1_000_000_000;
        }
        Time {
            sec,
            nsec: nsec as i32,
            loc: self.loc.clone(),
        }
    }

    pub fn add_date(&self, years: i64, months: i64, days: i64) -> Time {
        let (y, m, d) = self.ymd();
        let (hh, mm, ss) = self.clock();
        Time::date(
            y + years,
            m + months,
            d + days,
            hh,
            mm,
            ss,
            self.nsec as i64,
            self.loc.clone(),
        )
    }

    pub fn sub(&self, other: &Time) -> i64 {
        let secs = self.sec - other.sec;
        let nsecs = self.nsec as i64 - other.nsec as i64;
        match secs
            .checked_mul(1_000_000_000)
            .and_then(|v| v.checked_add(nsecs))
        {
            Some(d) => d,
            None if self.cmp_instant(other) == std::cmp::Ordering::Less => i64::MIN,
            None => i64::MAX,
        }
    }

    pub fn cmp_instant(&self, other: &Time) -> std::cmp::Ordering {
        self.sec
            .cmp(&other.sec)
            .then_with(|| self.nsec.cmp(&other.nsec))
    }

    pub fn equal(&self, other: &Time) -> bool {
        self.cmp_instant(other) == std::cmp::Ordering::Equal
    }

    pub fn before(&self, other: &Time) -> bool {
        self.cmp_instant(other) == std::cmp::Ordering::Less
    }

    pub fn after(&self, other: &Time) -> bool {
        self.cmp_instant(other) == std::cmp::Ordering::Greater
    }

    pub fn truncate(&self, d: i64) -> Time {
        if d <= 0 {
            return self.clone();
        }
        let r = self.div_mod(d);
        self.add(-r)
    }

    pub fn round(&self, d: i64) -> Time {
        if d <= 0 {
            return self.clone();
        }
        let r = self.div_mod(d);
        if r + r < d {
            self.add(-r)
        } else {
            self.add(d - r)
        }
    }

    /// The remainder of the time since the zero time divided by `d`.
    fn div_mod(&self, d: i64) -> i64 {
        let nsec_total =
            (self.sec as i128 + 62_135_596_800i128) * 1_000_000_000i128 + self.nsec as i128;
        (nsec_total.rem_euclid(d as i128)) as i64
    }

    /// `time.Time.String`
    pub fn to_go_string(&self) -> String {
        self.format("2006-01-02 15:04:05.999999999 -0700 MST")
    }

    /// `time.Time.GoString`
    pub fn go_syntax(&self) -> String {
        let (y, m, d) = self.ymd();
        let (hh, mm, ss) = self.clock();
        let loc = match self.loc.name.as_str() {
            "UTC" | "" => "time.UTC".to_string(),
            "Local" => "time.Local".to_string(),
            other => format!("time.Location({})", quote(other)),
        };
        format!(
            "time.Date({}, time.{}, {}, {}, {}, {}, {}, {})",
            y,
            month_name(m),
            d,
            hh,
            mm,
            ss,
            self.nsec,
            loc
        )
    }
}

fn norm(hi: i64, lo: i64, base: i64) -> (i64, i64) {
    let mut hi = hi;
    let mut lo = lo;
    if lo < 0 {
        let n = (-lo - 1) / base + 1;
        hi -= n;
        lo += n * base;
    }
    if lo >= base {
        let n = lo / base;
        hi += n;
        lo -= n * base;
    }
    (hi, lo)
}

pub fn is_leap(year: i64) -> bool {
    year % 4 == 0 && (year % 100 != 0 || year % 400 == 0)
}

/// Days since 1970-01-01 for a proleptic Gregorian date.
pub fn days_from_civil(y: i64, m: i64, d: i64) -> i64 {
    let y = if m <= 2 { y - 1 } else { y };
    let era = if y >= 0 { y } else { y - 399 } / 400;
    let yoe = y - era * 400;
    let mp = if m > 2 { m - 3 } else { m + 9 };
    let doy = (153 * mp + 2) / 5 + d - 1;
    let doe = yoe * 365 + yoe / 4 - yoe / 100 + doy;
    era * 146097 + doe - 719468
}

/// The inverse of [`days_from_civil`].
pub fn civil_from_days(z: i64) -> (i64, i64, i64) {
    let z = z + 719468;
    let era = if z >= 0 { z } else { z - 146096 } / 146097;
    let doe = z - era * 146097;
    let yoe = (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365;
    let y = yoe + era * 400;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let d = doy - (153 * mp + 2) / 5 + 1;
    let m = if mp < 10 { mp + 3 } else { mp - 9 };
    (if m <= 2 { y + 1 } else { y }, m, d)
}

// ---------------------------------------------------------------------------
// Layouts
// ---------------------------------------------------------------------------

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum Std {
    LongMonth,
    Month,
    NumMonth,
    ZeroMonth,
    LongWeekDay,
    WeekDay,
    Day,
    UnderDay,
    ZeroDay,
    UnderYearDay,
    ZeroYearDay,
    Hour,
    Hour12,
    ZeroHour12,
    Minute,
    ZeroMinute,
    Second,
    ZeroSecond,
    LongYear,
    Year,
    Pm,
    LowerPm,
    Tz,
    Iso8601Tz,
    Iso8601SecondsTz,
    Iso8601ShortTz,
    Iso8601ColonTz,
    Iso8601ColonSecondsTz,
    NumTz,
    NumSecondsTz,
    NumShortTz,
    NumColonTz,
    NumColonSecondsTz,
    /// Fractional seconds; `n` digits, `trim` for the `.9` form.
    FracSecond {
        digits: usize,
        trim: bool,
        comma: bool,
    },
}

/// Splits a layout into a prefix, the next std chunk and the suffix, like
/// `time.nextStdChunk`.
fn next_std_chunk(layout: &str) -> (&str, Option<Std>, &str) {
    let b = layout.as_bytes();
    let mut i = 0usize;
    while i < b.len() {
        match b[i] {
            b'J' => {
                if b.len() >= i + 3 && &b[i..i + 3] == b"Jan" {
                    if b.len() >= i + 7 && &b[i..i + 7] == b"January" {
                        return (&layout[..i], Some(Std::LongMonth), &layout[i + 7..]);
                    }
                    if !is_lower_after(b, i + 3) {
                        return (&layout[..i], Some(Std::Month), &layout[i + 3..]);
                    }
                }
            }
            b'M' => {
                if b.len() >= i + 3 {
                    if &b[i..i + 3] == b"Mon" {
                        if b.len() >= i + 6 && &b[i..i + 6] == b"Monday" {
                            return (&layout[..i], Some(Std::LongWeekDay), &layout[i + 6..]);
                        }
                        if !is_lower_after(b, i + 3) {
                            return (&layout[..i], Some(Std::WeekDay), &layout[i + 3..]);
                        }
                    }
                    if &b[i..i + 3] == b"MST" {
                        return (&layout[..i], Some(Std::Tz), &layout[i + 3..]);
                    }
                }
            }
            b'0' => {
                if b.len() >= i + 2 && (b'1'..=b'6').contains(&b[i + 1]) {
                    let std = match b[i + 1] {
                        b'1' => Std::ZeroMonth,
                        b'2' => Std::ZeroDay,
                        b'3' => Std::ZeroHour12,
                        b'4' => Std::ZeroMinute,
                        b'5' => Std::ZeroSecond,
                        _ => Std::Year,
                    };
                    return (&layout[..i], Some(std), &layout[i + 2..]);
                }
                if b.len() >= i + 3 && &b[i..i + 3] == b"002" {
                    return (&layout[..i], Some(Std::ZeroYearDay), &layout[i + 3..]);
                }
            }
            b'1' => {
                if b.len() >= i + 2 && b[i + 1] == b'5' {
                    return (&layout[..i], Some(Std::Hour), &layout[i + 2..]);
                }
                return (&layout[..i], Some(Std::NumMonth), &layout[i + 1..]);
            }
            b'2' => {
                if b.len() >= i + 4 && &b[i..i + 4] == b"2006" {
                    return (&layout[..i], Some(Std::LongYear), &layout[i + 4..]);
                }
                return (&layout[..i], Some(Std::Day), &layout[i + 1..]);
            }
            b'_' => {
                if b.len() >= i + 2 && b[i + 1] == b'2' {
                    if b.len() >= i + 5 && &b[i + 1..i + 5] == b"2006" {
                        return (&layout[..i + 1], Some(Std::LongYear), &layout[i + 5..]);
                    }
                    return (&layout[..i], Some(Std::UnderDay), &layout[i + 2..]);
                }
                if b.len() >= i + 3 && b[i + 1] == b'_' && b[i + 2] == b'2' {
                    return (&layout[..i], Some(Std::UnderYearDay), &layout[i + 3..]);
                }
            }
            b'3' => return (&layout[..i], Some(Std::Hour12), &layout[i + 1..]),
            b'4' => return (&layout[..i], Some(Std::Minute), &layout[i + 1..]),
            b'5' => return (&layout[..i], Some(Std::Second), &layout[i + 1..]),
            b'P' => {
                if b.len() >= i + 2 && b[i + 1] == b'M' {
                    return (&layout[..i], Some(Std::Pm), &layout[i + 2..]);
                }
            }
            b'p' => {
                if b.len() >= i + 2 && b[i + 1] == b'm' {
                    return (&layout[..i], Some(Std::LowerPm), &layout[i + 2..]);
                }
            }
            b'-' => {
                if b.len() >= i + 7 && &b[i..i + 7] == b"-070000" {
                    return (&layout[..i], Some(Std::NumSecondsTz), &layout[i + 7..]);
                }
                if b.len() >= i + 9 && &b[i..i + 9] == b"-07:00:00" {
                    return (&layout[..i], Some(Std::NumColonSecondsTz), &layout[i + 9..]);
                }
                if b.len() >= i + 5 && &b[i..i + 5] == b"-0700" {
                    return (&layout[..i], Some(Std::NumTz), &layout[i + 5..]);
                }
                if b.len() >= i + 6 && &b[i..i + 6] == b"-07:00" {
                    return (&layout[..i], Some(Std::NumColonTz), &layout[i + 6..]);
                }
                if b.len() >= i + 3 && &b[i..i + 3] == b"-07" {
                    return (&layout[..i], Some(Std::NumShortTz), &layout[i + 3..]);
                }
            }
            b'Z' => {
                if b.len() >= i + 7 && &b[i..i + 7] == b"Z070000" {
                    return (&layout[..i], Some(Std::Iso8601SecondsTz), &layout[i + 7..]);
                }
                if b.len() >= i + 9 && &b[i..i + 9] == b"Z07:00:00" {
                    return (
                        &layout[..i],
                        Some(Std::Iso8601ColonSecondsTz),
                        &layout[i + 9..],
                    );
                }
                if b.len() >= i + 5 && &b[i..i + 5] == b"Z0700" {
                    return (&layout[..i], Some(Std::Iso8601Tz), &layout[i + 5..]);
                }
                if b.len() >= i + 6 && &b[i..i + 6] == b"Z07:00" {
                    return (&layout[..i], Some(Std::Iso8601ColonTz), &layout[i + 6..]);
                }
                if b.len() >= i + 3 && &b[i..i + 3] == b"Z07" {
                    return (&layout[..i], Some(Std::Iso8601ShortTz), &layout[i + 3..]);
                }
            }
            b'.' | b',' => {
                if i + 1 < b.len() && (b[i + 1] == b'0' || b[i + 1] == b'9') {
                    let repeat = b[i + 1];
                    let mut j = i + 1;
                    while j < b.len() && b[j] == repeat {
                        j += 1;
                    }
                    if !is_digit(b, j) {
                        let std = Std::FracSecond {
                            digits: j - (i + 1),
                            trim: repeat == b'9',
                            comma: b[i] == b',',
                        };
                        return (&layout[..i], Some(std), &layout[j..]);
                    }
                }
            }
            _ => {}
        }
        i += 1;
    }
    (layout, None, "")
}

fn is_lower_after(b: &[u8], i: usize) -> bool {
    i < b.len() && b[i].is_ascii_lowercase()
}

fn is_digit(b: &[u8], i: usize) -> bool {
    i < b.len() && b[i].is_ascii_digit()
}

fn pad2(n: i64) -> String {
    if (0..10).contains(&n) {
        format!("0{n}")
    } else {
        n.to_string()
    }
}

fn pad3(n: i64) -> String {
    if (0..10).contains(&n) {
        format!("00{n}")
    } else if (10..100).contains(&n) {
        format!("0{n}")
    } else {
        n.to_string()
    }
}

fn pad_space2(n: i64) -> String {
    if (0..10).contains(&n) {
        format!(" {n}")
    } else {
        n.to_string()
    }
}

fn pad_space3(n: i64) -> String {
    if (0..10).contains(&n) {
        format!("  {n}")
    } else if (10..100).contains(&n) {
        format!(" {n}")
    } else {
        n.to_string()
    }
}

fn format_zone_offset(offset: i32, std: Std) -> String {
    let mut z = offset;
    let sign = if z < 0 {
        z = -z;
        '-'
    } else {
        '+'
    };
    let hours = z / 3600;
    let mins = (z / 60) % 60;
    let secs = z % 60;
    match std {
        Std::Iso8601ShortTz | Std::NumShortTz => format!("{sign}{:02}", hours),
        Std::Iso8601ColonTz | Std::NumColonTz => format!("{sign}{:02}:{:02}", hours, mins),
        Std::Iso8601SecondsTz | Std::NumSecondsTz => {
            format!("{sign}{:02}{:02}{:02}", hours, mins, secs)
        }
        Std::Iso8601ColonSecondsTz | Std::NumColonSecondsTz => {
            format!("{sign}{:02}:{:02}:{:02}", hours, mins, secs)
        }
        _ => format!("{sign}{:02}{:02}", hours, mins),
    }
}

impl Time {
    /// `time.Time.Format`
    pub fn format(&self, layout: &str) -> String {
        let (year, month, day) = self.ymd();
        let (hour, minute, second) = self.clock();
        let (zone_name, zone_offset) = self.zone();
        let mut out = String::new();
        let mut layout = layout;
        loop {
            let (prefix, std, suffix) = next_std_chunk(layout);
            out.push_str(prefix);
            let std = match std {
                Some(s) => s,
                None => break,
            };
            layout = suffix;
            match std {
                Std::LongMonth => out.push_str(&month_name(month)),
                Std::Month => out.push_str(&month_name(month)[..3]),
                Std::NumMonth => out.push_str(&month.to_string()),
                Std::ZeroMonth => out.push_str(&pad2(month)),
                Std::LongWeekDay => out.push_str(&weekday_name(self.weekday())),
                Std::WeekDay => out.push_str(&weekday_name(self.weekday())[..3]),
                Std::Day => out.push_str(&day.to_string()),
                Std::UnderDay => out.push_str(&pad_space2(day)),
                Std::ZeroDay => out.push_str(&pad2(day)),
                Std::UnderYearDay => out.push_str(&pad_space3(self.year_day())),
                Std::ZeroYearDay => out.push_str(&pad3(self.year_day())),
                Std::Hour => out.push_str(&pad2(hour)),
                Std::Hour12 => {
                    let mut h = hour % 12;
                    if h == 0 {
                        h = 12;
                    }
                    out.push_str(&h.to_string());
                }
                Std::ZeroHour12 => {
                    let mut h = hour % 12;
                    if h == 0 {
                        h = 12;
                    }
                    out.push_str(&pad2(h));
                }
                Std::Minute => out.push_str(&minute.to_string()),
                Std::ZeroMinute => out.push_str(&pad2(minute)),
                Std::Second => out.push_str(&second.to_string()),
                Std::ZeroSecond => out.push_str(&pad2(second)),
                Std::LongYear => {
                    if (0..10000).contains(&year) {
                        out.push_str(&format!("{:04}", year));
                    } else {
                        out.push_str(&year.to_string());
                    }
                }
                Std::Year => {
                    let y = year.rem_euclid(100);
                    out.push_str(&pad2(y));
                }
                Std::Pm => out.push_str(if hour >= 12 { "PM" } else { "AM" }),
                Std::LowerPm => out.push_str(if hour >= 12 { "pm" } else { "am" }),
                Std::Tz => {
                    if !zone_name.is_empty() {
                        out.push_str(&zone_name);
                    } else {
                        out.push_str(&format_zone_offset(zone_offset, Std::NumTz));
                    }
                }
                Std::Iso8601Tz
                | Std::Iso8601ShortTz
                | Std::Iso8601ColonTz
                | Std::Iso8601SecondsTz
                | Std::Iso8601ColonSecondsTz => {
                    if zone_offset == 0 {
                        out.push('Z');
                    } else {
                        out.push_str(&format_zone_offset(zone_offset, std));
                    }
                }
                Std::NumTz
                | Std::NumShortTz
                | Std::NumColonTz
                | Std::NumSecondsTz
                | Std::NumColonSecondsTz => {
                    out.push_str(&format_zone_offset(zone_offset, std));
                }
                Std::FracSecond {
                    digits,
                    trim,
                    comma,
                } => {
                    let sep = if comma { ',' } else { '.' };
                    let mut frac = format!("{:09}", self.nsec);
                    frac.truncate(digits.min(9));
                    while frac.len() < digits {
                        frac.push('0');
                    }
                    if trim {
                        while frac.ends_with('0') {
                            frac.pop();
                        }
                        if !frac.is_empty() {
                            out.push(sep);
                            out.push_str(&frac);
                        }
                    } else {
                        out.push(sep);
                        out.push_str(&frac);
                    }
                }
            }
        }
        out
    }
}

struct ParseState {
    year: i64,
    month: i64,
    day: i64,
    yday: i64,
    hour: i64,
    min: i64,
    sec: i64,
    nsec: i64,
    /// A location fixed by the value, such as the `Z` of RFC 3339.
    z: Option<Rc<Location>>,
    z_offset: Option<i32>,
    zone_name: String,
    pm_set: bool,
    am_set: bool,
}

impl ParseState {
    fn new() -> Self {
        ParseState {
            year: 0,
            month: -1,
            day: -1,
            yday: -1,
            hour: 0,
            min: 0,
            sec: 0,
            nsec: 0,
            z: None,
            z_offset: None,
            zone_name: String::new(),
            pm_set: false,
            am_set: false,
        }
    }
}

/// The `cannot parse` form of `time.ParseError.Error`.
fn parse_error(layout: &str, value: &str, element: &str, value_elem: &str) -> String {
    format!(
        "parsing time {} as {}: cannot parse {} as {}",
        quote(value),
        quote(layout),
        quote(value_elem),
        quote(element)
    )
}

fn get_num(s: &str, fixed: bool) -> Result<(i64, &str), ()> {
    let b = s.as_bytes();
    if b.is_empty() || !b[0].is_ascii_digit() {
        return Err(());
    }
    if b.len() < 2 || !b[1].is_ascii_digit() {
        if fixed {
            return Err(());
        }
        return Ok(((b[0] - b'0') as i64, &s[1..]));
    }
    let v = ((b[0] - b'0') as i64) * 10 + (b[1] - b'0') as i64;
    Ok((v, &s[2..]))
}

fn get_num3(s: &str, fixed: bool) -> Result<(i64, &str), ()> {
    let b = s.as_bytes();
    let mut n = 0i64;
    let mut i = 0usize;
    while i < 3 && i < b.len() && b[i].is_ascii_digit() {
        n = n * 10 + (b[i] - b'0') as i64;
        i += 1;
    }
    if i == 0 || (fixed && i != 3) {
        return Err(());
    }
    Ok((n, &s[i..]))
}

fn lookup_name_in(table: &[&str], value: &str) -> Option<(usize, usize)> {
    for (i, name) in table.iter().enumerate() {
        if value.len() >= name.len() && value[..name.len()].eq_ignore_ascii_case(name) {
            return Some((i, name.len()));
        }
    }
    None
}

/// `time.Parse`
pub fn parse(layout: &str, value: &str) -> Result<Time, String> {
    parse_in_location(layout, value, None)
}

/// `time.ParseInLocation`
pub fn parse_in_location(
    layout: &str,
    value: &str,
    default_location: Option<Rc<Location>>,
) -> Result<Time, String> {
    let orig_layout = layout;
    let orig_value = value;
    let mut layout = layout;
    let mut value = value;
    let mut st = ParseState::new();

    macro_rules! fail {
        ($element:expr) => {
            return Err(parse_error(orig_layout, orig_value, $element, value))
        };
    }

    loop {
        let (prefix, std, suffix) = next_std_chunk(layout);
        if !prefix.is_empty() {
            if value.len() < prefix.len() || !value.starts_with(prefix) {
                // Go's skip() allows flexible spaces; replicate the simple case.
                match skip_prefix(value, prefix) {
                    Some(rest) => value = rest,
                    None => {
                        return Err(parse_error(orig_layout, orig_value, prefix, value));
                    }
                }
            } else {
                value = &value[prefix.len()..];
            }
        }
        let std = match std {
            Some(s) => s,
            None => {
                if !value.is_empty() {
                    return Err(format!(
                        "parsing time {}: extra text: {}",
                        quote(orig_value),
                        quote(value)
                    ));
                }
                break;
            }
        };
        layout = suffix;
        match std {
            Std::LongYear => {
                if value.len() < 4 {
                    fail!("2006");
                }
                let (digits, rest) = value.split_at(4);
                match digits.parse::<i64>() {
                    Ok(v) if digits.bytes().all(|c| c.is_ascii_digit()) => st.year = v,
                    _ => fail!("2006"),
                }
                value = rest;
            }
            Std::Year => {
                if value.len() < 2 {
                    fail!("06");
                }
                let (digits, rest) = value.split_at(2);
                match digits.parse::<i64>() {
                    Ok(v) if digits.bytes().all(|c| c.is_ascii_digit()) => {
                        st.year = if v >= 69 { 1900 + v } else { 2000 + v };
                    }
                    _ => fail!("06"),
                }
                value = rest;
            }
            Std::Month | Std::LongMonth => {
                let table: &[&str] = if std == Std::LongMonth {
                    &LONG_MONTH_NAMES
                } else {
                    &[
                        "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct",
                        "Nov", "Dec",
                    ]
                };
                match lookup_name_in(table, value) {
                    Some((i, n)) => {
                        st.month = i as i64 + 1;
                        value = &value[n..];
                    }
                    None => fail!(if std == Std::LongMonth {
                        "January"
                    } else {
                        "Jan"
                    }),
                }
            }
            Std::NumMonth | Std::ZeroMonth => match get_num(value, std == Std::ZeroMonth) {
                Ok((v, rest)) => {
                    st.month = v;
                    value = rest;
                }
                Err(_) => fail!(if std == Std::ZeroMonth { "01" } else { "1" }),
            },
            Std::WeekDay | Std::LongWeekDay => {
                let table: &[&str] = if std == Std::LongWeekDay {
                    &LONG_DAY_NAMES
                } else {
                    &["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"]
                };
                match lookup_name_in(table, value) {
                    Some((_, n)) => value = &value[n..],
                    None => fail!(if std == Std::LongWeekDay {
                        "Monday"
                    } else {
                        "Mon"
                    }),
                }
            }
            Std::Day | Std::UnderDay | Std::ZeroDay => {
                if std == Std::UnderDay && value.starts_with(' ') {
                    value = &value[1..];
                }
                match get_num(value, std == Std::ZeroDay) {
                    Ok((v, rest)) => {
                        st.day = v;
                        value = rest;
                    }
                    Err(_) => fail!(match std {
                        Std::ZeroDay => "02",
                        Std::UnderDay => "_2",
                        _ => "2",
                    }),
                }
            }
            Std::UnderYearDay | Std::ZeroYearDay => {
                if std == Std::UnderYearDay {
                    while value.starts_with(' ') {
                        value = &value[1..];
                    }
                }
                match get_num3(value, std == Std::ZeroYearDay) {
                    Ok((v, rest)) => {
                        st.yday = v;
                        value = rest;
                    }
                    Err(_) => fail!(if std == Std::ZeroYearDay {
                        "002"
                    } else {
                        "__2"
                    }),
                }
            }
            Std::Hour => match get_num(value, false) {
                Ok((v, rest)) => {
                    st.hour = v;
                    value = rest;
                    if !(0..24).contains(&st.hour) {
                        return Err(format!(
                            "parsing time {}: hour out of range",
                            quote(orig_value)
                        ));
                    }
                }
                Err(_) => fail!("15"),
            },
            Std::Hour12 | Std::ZeroHour12 => match get_num(value, std == Std::ZeroHour12) {
                Ok((v, rest)) => {
                    st.hour = v;
                    value = rest;
                    if !(0..=12).contains(&st.hour) {
                        return Err(format!(
                            "parsing time {}: hour out of range",
                            quote(orig_value)
                        ));
                    }
                }
                Err(_) => fail!(if std == Std::ZeroHour12 { "03" } else { "3" }),
            },
            Std::Minute | Std::ZeroMinute => match get_num(value, std == Std::ZeroMinute) {
                Ok((v, rest)) => {
                    st.min = v;
                    value = rest;
                    if !(0..60).contains(&st.min) {
                        return Err(format!(
                            "parsing time {}: minute out of range",
                            quote(orig_value)
                        ));
                    }
                }
                Err(_) => fail!(if std == Std::ZeroMinute { "04" } else { "4" }),
            },
            Std::Second | Std::ZeroSecond => {
                match get_num(value, std == Std::ZeroSecond) {
                    Ok((v, rest)) => {
                        st.sec = v;
                        value = rest;
                        if !(0..60).contains(&st.sec) {
                            return Err(format!(
                                "parsing time {}: second out of range",
                                quote(orig_value)
                            ));
                        }
                    }
                    Err(_) => fail!(if std == Std::ZeroSecond { "05" } else { "5" }),
                }
                // Special case: do we have a fractional second but no
                // fractional second in the format?
                if value.starts_with('.') || value.starts_with(',') {
                    let rest = &value[1..];
                    let digits = rest.bytes().take_while(|c| c.is_ascii_digit()).count();
                    if digits > 0
                        && !matches!(next_std_chunk(layout).1, Some(Std::FracSecond { .. }))
                    {
                        let frac = &rest[..digits];
                        st.nsec = parse_nanoseconds(frac);
                        value = &rest[digits..];
                    }
                }
            }
            Std::Pm => {
                if value.len() < 2 {
                    fail!("PM");
                }
                match &value[..2] {
                    "PM" => st.pm_set = true,
                    "AM" => st.am_set = true,
                    _ => fail!("PM"),
                }
                value = &value[2..];
            }
            Std::LowerPm => {
                if value.len() < 2 {
                    fail!("pm");
                }
                match &value[..2] {
                    "pm" => st.pm_set = true,
                    "am" => st.am_set = true,
                    _ => fail!("pm"),
                }
                value = &value[2..];
            }
            Std::FracSecond {
                digits,
                trim,
                comma,
            } => {
                let sep = if comma { ',' } else { '.' };
                if trim {
                    if value.starts_with(sep) {
                        let rest = &value[1..];
                        let n = rest.bytes().take_while(|c| c.is_ascii_digit()).count();
                        if n > 0 {
                            st.nsec = parse_nanoseconds(&rest[..n]);
                            value = &rest[n..];
                        }
                    }
                } else {
                    if value.len() < digits + 1 || !value.starts_with(sep) {
                        fail!(&format!("{sep}{}", "0".repeat(digits)));
                    }
                    let frac = &value[1..digits + 1];
                    if !frac.bytes().all(|c| c.is_ascii_digit()) {
                        fail!(&format!("{sep}{}", "0".repeat(digits)));
                    }
                    st.nsec = parse_nanoseconds(frac);
                    value = &value[digits + 1..];
                }
            }
            Std::Tz => {
                // Parse a zone abbreviation: uppercase letters, possibly with
                // a GMT offset.
                if value.len() >= 3 && &value[..3] == "UTC" {
                    st.z = Some(utc());
                    value = &value[3..];
                } else {
                    match parse_timezone(value) {
                        Some(n) => {
                            st.zone_name = value[..n].to_string();
                            value = &value[n..];
                        }
                        None => fail!("MST"),
                    }
                }
            }
            Std::Iso8601Tz
            | Std::Iso8601ShortTz
            | Std::Iso8601ColonTz
            | Std::Iso8601SecondsTz
            | Std::Iso8601ColonSecondsTz => {
                if value.starts_with('Z') {
                    value = &value[1..];
                    st.z = Some(utc());
                } else {
                    match parse_numeric_zone(value, std) {
                        Ok((offset, rest)) => {
                            st.z_offset = Some(offset);
                            value = rest;
                        }
                        Err(_) => fail!(numeric_zone_layout(std)),
                    }
                }
            }
            Std::NumTz
            | Std::NumShortTz
            | Std::NumColonTz
            | Std::NumSecondsTz
            | Std::NumColonSecondsTz => match parse_numeric_zone(value, std) {
                Ok((offset, rest)) => {
                    st.z_offset = Some(offset);
                    value = rest;
                }
                Err(_) => fail!(numeric_zone_layout(std)),
            },
        }
    }

    if st.pm_set && st.hour < 12 {
        st.hour += 12;
    } else if st.am_set && st.hour == 12 {
        st.hour = 0;
    }

    let mut year = st.year;
    let mut month = if st.month == -1 { 1 } else { st.month };
    let mut day = if st.day == -1 { 1 } else { st.day };
    if st.yday >= 0 {
        if st.yday < 1 || st.yday > if is_leap(year) { 366 } else { 365 } {
            return Err(format!(
                "parsing time {}: day-of-year out of range",
                quote(orig_value)
            ));
        }
        let d = days_from_civil(year, 1, 1) + st.yday - 1;
        let (y2, m2, d2) = civil_from_days(d);
        year = y2;
        month = m2;
        day = d2;
    } else {
        let max_day = days_in_month(year, month);
        if !(1..=12).contains(&month) {
            return Err(format!(
                "parsing time {}: month out of range",
                quote(orig_value)
            ));
        }
        if day < 1 || day > max_day {
            return Err(format!(
                "parsing time {}: day out of range",
                quote(orig_value)
            ));
        }
    }

    let default_loc = default_location.clone().unwrap_or_else(utc);

    if let Some(z) = st.z {
        return Ok(Time::date(
            year, month, day, st.hour, st.min, st.sec, st.nsec, z,
        ));
    }

    if let Some(offset) = st.z_offset {
        let t = Time::date(year, month, day, st.hour, st.min, st.sec, st.nsec, utc());
        let t = Time::from_unix(t.unix() - offset as i64, t.nanosecond(), utc());
        // Look for a local zone with the given offset.
        let info = default_loc.lookup(t.unix());
        let (name, local_offset) = (info.name, info.offset);
        if local_offset == offset && (st.zone_name.is_empty() || name == st.zone_name) {
            return Ok(t.in_location(default_loc));
        }
        // Otherwise record the offset in a zone with the parsed name, which
        // may be empty.
        return Ok(t.in_location(fixed_zone(&st.zone_name, offset)));
    }

    if !st.zone_name.is_empty() {
        let t = Time::date(year, month, day, st.hour, st.min, st.sec, st.nsec, utc());
        if let Some(offset) = default_loc.lookup_name(&st.zone_name, t.unix()) {
            let t = Time::from_unix(
                t.unix() - offset as i64,
                t.nanosecond(),
                default_loc.clone(),
            );
            return Ok(t);
        }
        // Fabricate a location with the abbreviation and a zero offset.
        return Ok(t.in_location(fixed_zone(&st.zone_name, 0)));
    }

    Ok(Time::date(
        year,
        month,
        day,
        st.hour,
        st.min,
        st.sec,
        st.nsec,
        default_loc,
    ))
}

fn days_in_month(year: i64, month: i64) -> i64 {
    if !(1..=12).contains(&month) {
        return 31;
    }
    if month == 2 && is_leap(year) {
        return 29;
    }
    DAYS_BEFORE[month as usize] - DAYS_BEFORE[(month - 1) as usize]
}

fn parse_nanoseconds(digits: &str) -> i64 {
    let mut s = digits.to_string();
    s.truncate(9);
    let mut v: i64 = s.parse().unwrap_or(0);
    for _ in s.len()..9 {
        v *= 10;
    }
    v
}

fn numeric_zone_layout(std: Std) -> &'static str {
    match std {
        Std::Iso8601Tz => "Z0700",
        Std::Iso8601ShortTz => "Z07",
        Std::Iso8601ColonTz => "Z07:00",
        Std::Iso8601SecondsTz => "Z070000",
        Std::Iso8601ColonSecondsTz => "Z07:00:00",
        Std::NumTz => "-0700",
        Std::NumShortTz => "-07",
        Std::NumColonTz => "-07:00",
        Std::NumSecondsTz => "-070000",
        Std::NumColonSecondsTz => "-07:00:00",
        _ => "-0700",
    }
}

fn parse_numeric_zone(value: &str, std: Std) -> Result<(i32, &str), ()> {
    let (colon, seconds, short) = match std {
        Std::Iso8601ColonTz | Std::NumColonTz => (true, false, false),
        Std::Iso8601SecondsTz | Std::NumSecondsTz => (false, true, false),
        Std::Iso8601ColonSecondsTz | Std::NumColonSecondsTz => (true, true, false),
        Std::Iso8601ShortTz | Std::NumShortTz => (false, false, true),
        _ => (false, false, false),
    };
    let b = value.as_bytes();
    let need = if short {
        3
    } else if colon && seconds {
        9
    } else if colon {
        6
    } else if seconds {
        7
    } else {
        5
    };
    if b.len() < need {
        return Err(());
    }
    let sign = match b[0] {
        b'+' => 1i32,
        b'-' => -1i32,
        _ => return Err(()),
    };
    let digits = |i: usize| -> Result<i32, ()> {
        if b[i].is_ascii_digit() && b[i + 1].is_ascii_digit() {
            Ok(((b[i] - b'0') * 10 + (b[i + 1] - b'0')) as i32)
        } else {
            Err(())
        }
    };
    let hh = digits(1)?;
    let (mm, ss) = if short {
        (0, 0)
    } else if colon {
        if b[3] != b':' {
            return Err(());
        }
        let mm = digits(4)?;
        if seconds {
            if b[6] != b':' {
                return Err(());
            }
            (mm, digits(7)?)
        } else {
            (mm, 0)
        }
    } else {
        let mm = digits(3)?;
        if seconds {
            (mm, digits(5)?)
        } else {
            (mm, 0)
        }
    };
    let offset = sign * (hh * 3600 + mm * 60 + ss);
    Ok((offset, &value[need..]))
}

/// Ports `time.parseTimeZone` for the common abbreviation forms.
fn parse_timezone(value: &str) -> Option<usize> {
    let b = value.as_bytes();
    if b.len() < 3 {
        return None;
    }
    if b.len() >= 4 && (&b[..4] == b"ChST" || &b[..4] == b"MeST") {
        return Some(4);
    }
    if &b[..3] == b"GMT" {
        return Some(3 + parse_gmt(&value[3..]));
    }
    if b.len() >= 5 && &b[..5] == b"Local" {
        return Some(5);
    }
    // Special case: 1 or 2 letter abbreviations followed by a letter.
    let mut nupper = 0usize;
    while nupper < 6 && nupper < b.len() {
        if nupper == 0 && !b[nupper].is_ascii_uppercase() {
            break;
        }
        if nupper > 0 && !b[nupper].is_ascii_uppercase() {
            break;
        }
        nupper += 1;
    }
    match nupper {
        0 | 1 | 2 | 6 => None,
        _ => Some(nupper),
    }
}

fn parse_gmt(value: &str) -> usize {
    if value.is_empty() {
        return 0;
    }
    let b = value.as_bytes();
    let sign_len = if b[0] == b'+' || b[0] == b'-' { 1 } else { 0 };
    if sign_len == 0 {
        return 0;
    }
    let mut i = sign_len;
    let mut digits = 0usize;
    while i < b.len() && b[i].is_ascii_digit() && digits < 2 {
        i += 1;
        digits += 1;
    }
    if digits == 0 {
        return 0;
    }
    i
}

fn skip_prefix<'a>(value: &'a str, prefix: &str) -> Option<&'a str> {
    // Go's skip() treats a space in the layout as "one or more spaces" and
    // tolerates a missing space before a non-space value.
    let mut value = value;
    let mut prefix = prefix;
    while !prefix.is_empty() {
        let pc = prefix.as_bytes()[0];
        if pc == b' ' {
            if !value.is_empty() && value.as_bytes()[0] != b' ' {
                return None;
            }
            while !value.is_empty() && value.as_bytes()[0] == b' ' {
                value = &value[1..];
            }
            while !prefix.is_empty() && prefix.as_bytes()[0] == b' ' {
                prefix = &prefix[1..];
            }
            continue;
        }
        if value.is_empty() || value.as_bytes()[0] != pc {
            return None;
        }
        value = &value[1..];
        prefix = &prefix[1..];
    }
    Some(value)
}

impl fmt::Display for Time {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.to_go_string())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn duration_strings_match_go() {
        assert_eq!(duration_string(0), "0s");
        assert_eq!(duration_string(1), "1ns");
        assert_eq!(duration_string(1500), "1.5\u{b5}s");
        assert_eq!(duration_string(SECOND), "1s");
        assert_eq!(duration_string(90 * SECOND), "1m30s");
        assert_eq!(duration_string(3661 * SECOND), "1h1m1s");
        assert_eq!(duration_string(-90 * SECOND), "-1m30s");
        assert_eq!(duration_string(1500 * MILLISECOND), "1.5s");
    }

    #[test]
    fn parse_duration_matches_go() {
        assert_eq!(parse_duration("1h30m"), Ok(90 * MINUTE));
        assert_eq!(parse_duration("1.5s"), Ok(1500 * MILLISECOND));
        assert_eq!(parse_duration("0"), Ok(0));
        assert!(parse_duration("foo").is_err());
    }

    #[test]
    fn format_and_parse_round_trip() {
        let t = parse("2006-01-02", "2024-03-05").expect("parse");
        assert_eq!(t.format("2006-01-02"), "2024-03-05");
        assert_eq!(t.weekday(), 2); // Tuesday
        assert_eq!(t.to_go_string(), "2024-03-05 00:00:00 +0000 UTC");
    }

    #[test]
    fn zones_apply_their_extension_rule() {
        let berlin = load_location("Europe/Berlin").expect("Europe/Berlin");
        // Inside the stored transitions.
        let summer = parse("2006-01-02", "2024-07-01").expect("parse");
        assert_eq!(
            summer.in_location(berlin.clone()).zone(),
            ("CEST".to_string(), 7200)
        );
        // Past them, where the `TZ` style extension string applies.
        let far = parse("2006-01-02", "2050-07-01").expect("parse");
        assert_eq!(
            far.in_location(berlin.clone()).zone(),
            ("CEST".to_string(), 7200)
        );
        let far_winter = parse("2006-01-02", "2050-01-01").expect("parse");
        assert_eq!(
            far_winter.in_location(berlin.clone()).zone(),
            ("CET".to_string(), 3600)
        );
        assert!(far.in_location(berlin.clone()).is_dst());
        assert!(!far_winter.in_location(berlin).is_dst());
    }

    #[test]
    fn civil_conversions_are_inverse() {
        for &(y, m, d) in &[(1970, 1, 1), (2000, 2, 29), (1, 1, 1), (2024, 12, 31)] {
            let days = days_from_civil(y, m, d);
            assert_eq!(civil_from_days(days), (y, m, d));
        }
    }
}
