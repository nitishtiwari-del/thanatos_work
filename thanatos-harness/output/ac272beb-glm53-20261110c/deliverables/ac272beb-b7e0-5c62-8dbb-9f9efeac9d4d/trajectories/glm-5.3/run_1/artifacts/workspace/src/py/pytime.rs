//! `datetime` and `time` behaviour the tools rely on.
//!
//! Every value derived from the clock is masked when the port is compared
//! against the original, but the shape it is printed in is not, so the formats
//! here match `datetime.strftime` and `isoformat` exactly.  Times are UTC: the
//! tools run with `TZ=UTC`, and the naive `now()` calls are local time.

use std::time::{SystemTime, UNIX_EPOCH};

/// A wall-clock instant with microsecond resolution.
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
pub struct DateTime {
    pub year: i64,
    pub month: u32,
    pub day: u32,
    pub hour: u32,
    pub minute: u32,
    pub second: u32,
    pub microsecond: u32,
}

impl DateTime {
    /// `datetime.now()` (local time, which is UTC here).
    pub fn now() -> DateTime {
        let unix = unix_now();
        from_unix(unix.0, unix.1)
    }

    /// `time.time()` in seconds since the epoch.
    pub fn unix_now() -> f64 {
        let now = SystemTime::now().duration_since(UNIX_EPOCH).unwrap_or_default();
        now.as_secs_f64()
    }

    /// `datetime.fromtimestamp(secs)`.
    pub fn from_timestamp(secs: f64) -> DateTime {
        let whole = secs.floor() as i64;
        let micros = ((secs - whole as f64) * 1e6).round() as u32;
        from_unix(whole, micros % 1_000_000)
    }

    /// `datetime.strftime(fmt)` for the formats the toolbox uses.
    ///
    /// Unsupported directives are returned as-is, which is how `strftime`
    /// treats text it does not recognise.
    pub fn strftime(&self, fmt: &str) -> String {
        let mut out = String::new();
        let mut chars = fmt.chars().peekable();
        while let Some(c) = chars.next() {
            if c != '%' {
                out.push(c);
                continue;
            }
            match chars.next() {
                Some('Y') => out.push_str(&format!("{:04}", self.year)),
                Some('m') => out.push_str(&format!("{:02}", self.month)),
                Some('d') => out.push_str(&format!("{:02}", self.day)),
                Some('H') => out.push_str(&format!("{:02}", self.hour)),
                Some('M') => out.push_str(&format!("{:02}", self.minute)),
                Some('S') => out.push_str(&format!("{:02}", self.second)),
                Some('f') => out.push_str(&format!("{:06}", self.microsecond)),
                Some('b') => out.push_str(month_name(self.month)),
                Some('%') => out.push('%'),
                Some(other) => {
                    out.push('%');
                    out.push(other);
                }
                None => out.push('%'),
            }
        }
        out
    }

    /// `datetime.isoformat()` with `timespec='auto'`: microseconds are
    /// omitted when they are zero, and a `+00:00` offset is appended for
    /// aware datetimes.
    pub fn isoformat(&self, with_offset: bool) -> String {
        let mut s = format!(
            "{:04}-{:02}-{:02}T{:02}:{:02}:{:02}",
            self.year, self.month, self.day, self.hour, self.minute, self.second
        );
        if self.microsecond != 0 {
            s.push_str(&format!(".{:06}", self.microsecond));
        }
        if with_offset {
            s.push_str("+00:00");
        }
        s
    }
}

/// The names `%b` produces for the C locale.
fn month_name(month: u32) -> &'static str {
    [
        "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
    ][(month.max(1).min(12) - 1) as usize]
}

/// `(seconds, microseconds)` since the epoch.
fn unix_now() -> (i64, u32) {
    let now = SystemTime::now().duration_since(UNIX_EPOCH).unwrap_or_default();
    (now.as_secs() as i64, now.subsec_micros())
}

/// Civil-from-days conversion (Howard Hinnant's algorithm).
fn from_unix(secs: i64, micros: u32) -> DateTime {
    let days = secs.div_euclid(86_400);
    let rem = secs.rem_euclid(86_400);
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let doe = z.rem_euclid(146_097);
    let yoe = (doe - doe / 1460 + doe / 36_524 - doe / 146_096) / 365;
    let y = yoe + era * 400;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let d = doy - (153 * mp + 2) / 5 + 1;
    let m = if mp < 10 { mp + 3 } else { mp - 9 };
    DateTime {
        year: if m <= 2 { y + 1 } else { y },
        month: m as u32,
        day: d as u32,
        hour: (rem / 3600) as u32,
        minute: ((rem % 3600) / 60) as u32,
        second: (rem % 60) as u32,
        microsecond: micros,
    }
}
