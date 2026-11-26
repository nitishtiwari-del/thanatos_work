package org.formulajs.js;

/**
 * A JavaScript {@code Date}: a mutable object holding a time value in milliseconds since the epoch, or NaN when the
 * date is invalid. The command runs with {@code TZ=UTC}, so local time and UTC coincide and the local time getters and
 * setters answer UTC values.
 */
public final class JSDate {
  private static final double MS_PER_DAY = 86400000;
  private static final double MAX_TIME = 8.64e15;
  private static final String[] WEEKDAYS = {"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"};
  private static final String[] MONTHS = {
    "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"
  };

  private double time;

  private JSDate(double time) {
    this.time = time;
  }

  /** {@code new Date(timeValue)}. */
  public static JSDate ofTime(double time) {
    return new JSDate(timeClip(time));
  }

  /** {@code new Date(value)} for a string or number, and a copy for another date. */
  public static JSDate of(Object value) {
    if (value instanceof JSDate date) {
      return new JSDate(date.time);
    }
    Object primitive = JS.toPrimitive(value, JS.Hint.DEFAULT);
    if (primitive instanceof String text) {
      return new JSDate(parse(text));
    }
    return new JSDate(timeClip(JS.toNumber(primitive)));
  }

  /** {@code new Date(year, month, date, hours, minutes, seconds, ms)} in local time. */
  public static JSDate ofComponents(double year, double month, double date, double hours, double minutes,
      double seconds, double ms) {
    double y = year;
    if (!Double.isNaN(y)) {
      double integer = toInteger(y);
      y = integer >= 0 && integer <= 99 ? integer + 1900 : y;
    }
    double day = makeDay(y, month, date);
    double timeInDay = makeTime(hours, minutes, seconds, ms);
    return new JSDate(timeClip(makeDate(day, timeInDay)));
  }

  public static JSDate ofComponents(double year, double month, double date) {
    return ofComponents(year, month, date, 0, 0, 0, 0);
  }

  public JSDate copy() {
    return new JSDate(time);
  }

  public double time() {
    return time;
  }

  public boolean isValid() {
    return !Double.isNaN(time);
  }

  // ---------------------------------------------------------------- getters

  public double getTime() {
    return time;
  }

  public double getFullYear() {
    return Double.isNaN(time) ? Double.NaN : yearFromTime(time);
  }

  public double getMonth() {
    return Double.isNaN(time) ? Double.NaN : monthFromTime(time);
  }

  public double getDate() {
    return Double.isNaN(time) ? Double.NaN : dateFromTime(time);
  }

  public double getDay() {
    return Double.isNaN(time) ? Double.NaN : weekDay(time);
  }

  public double getHours() {
    return Double.isNaN(time) ? Double.NaN : hourFromTime(time);
  }

  public double getMinutes() {
    return Double.isNaN(time) ? Double.NaN : minFromTime(time);
  }

  public double getSeconds() {
    return Double.isNaN(time) ? Double.NaN : secFromTime(time);
  }

  public double getMilliseconds() {
    return Double.isNaN(time) ? Double.NaN : msFromTime(time);
  }

  public double getTimezoneOffset() {
    return Double.isNaN(time) ? Double.NaN : 0;
  }

  // ---------------------------------------------------------------- setters

  public double setTime(double value) {
    time = timeClip(value);
    return time;
  }

  public double setFullYear(double year) {
    double t = Double.isNaN(time) ? 0 : time;
    double day = makeDay(year, monthFromTime(t), dateFromTime(t));
    time = timeClip(makeDate(day, timeWithinDay(t)));
    return time;
  }

  public double setMonth(double month) {
    if (Double.isNaN(time)) {
      return time;
    }
    double day = makeDay(yearFromTime(time), month, dateFromTime(time));
    time = timeClip(makeDate(day, timeWithinDay(time)));
    return time;
  }

  public double setDate(double date) {
    if (Double.isNaN(time)) {
      return time;
    }
    double day = makeDay(yearFromTime(time), monthFromTime(time), date);
    time = timeClip(makeDate(day, timeWithinDay(time)));
    return time;
  }

  public double setHours(double hours, double minutes, double seconds, double ms) {
    if (Double.isNaN(time)) {
      return time;
    }
    double timeInDay = makeTime(hours, minutes, seconds, ms);
    time = timeClip(makeDate(day(time), timeInDay));
    return time;
  }

  // ---------------------------------------------------------------- conversions

  /** {@code Date.prototype.toISOString}. */
  public String toISOString() {
    if (Double.isNaN(time)) {
      throw JSException.rangeError("Invalid time value");
    }
    double year = yearFromTime(time);
    StringBuilder out = new StringBuilder();
    if (year < 0) {
      out.append('-').append(pad((int) -year, 6));
    } else if (year > 9999) {
      out.append('+').append(pad((int) year, 6));
    } else {
      out.append(pad((int) year, 4));
    }
    out.append('-').append(pad((int) monthFromTime(time) + 1, 2));
    out.append('-').append(pad((int) dateFromTime(time), 2));
    out.append('T').append(pad((int) hourFromTime(time), 2));
    out.append(':').append(pad((int) minFromTime(time), 2));
    out.append(':').append(pad((int) secFromTime(time), 2));
    out.append('.').append(pad((int) msFromTime(time), 3));
    out.append('Z');
    return out.toString();
  }

  /** {@code Date.prototype.toJSON}, which answers null rather than throwing for an invalid date. */
  public Object toJSON() {
    return Double.isNaN(time) ? null : toISOString();
  }

  /** {@code Date.prototype.toString} as V8 writes it with TZ=UTC. */
  @Override
  public String toString() {
    if (Double.isNaN(time)) {
      return "Invalid Date";
    }
    double year = yearFromTime(time);
    String sign = year < 0 ? "-" : "";
    return WEEKDAYS[(int) weekDay(time)] + " " + MONTHS[(int) monthFromTime(time)] + " "
        + pad((int) dateFromTime(time), 2) + " " + sign + pad((int) Math.abs(year), 4) + " "
        + pad((int) hourFromTime(time), 2) + ":" + pad((int) minFromTime(time), 2) + ":"
        + pad((int) secFromTime(time), 2) + " GMT+0000 (Coordinated Universal Time)";
  }

  private static String pad(int value, int width) {
    String digits = Integer.toString(value);
    if (digits.length() >= width) {
      return digits;
    }
    return "0".repeat(width - digits.length()) + digits;
  }

  // ---------------------------------------------------------------- abstract operations

  public static double parse(String text) {
    return DateParser.parse(text);
  }

  private static double toInteger(double value) {
    return JS.toIntegerOrInfinity(value);
  }

  public static double timeClip(double value) {
    if (Double.isNaN(value) || Double.isInfinite(value) || Math.abs(value) > MAX_TIME) {
      return Double.NaN;
    }
    double integer = JS.toIntegerOrInfinity(value);
    return integer == 0 ? 0 : integer;
  }

  public static double makeTime(double hour, double min, double sec, double ms) {
    if (Double.isNaN(hour) || Double.isInfinite(hour) || Double.isNaN(min) || Double.isInfinite(min)
        || Double.isNaN(sec) || Double.isInfinite(sec) || Double.isNaN(ms) || Double.isInfinite(ms)) {
      return Double.NaN;
    }
    return toInteger(hour) * 3600000 + toInteger(min) * 60000 + toInteger(sec) * 1000 + toInteger(ms);
  }

  public static double makeDay(double year, double month, double date) {
    if (Double.isNaN(year) || Double.isInfinite(year) || Double.isNaN(month) || Double.isInfinite(month)
        || Double.isNaN(date) || Double.isInfinite(date)) {
      return Double.NaN;
    }
    double y = toInteger(year);
    double m = toInteger(month);
    double dt = toInteger(date);
    double ym = y + Math.floor(m / 12);
    if (Double.isNaN(ym) || Double.isInfinite(ym)) {
      return Double.NaN;
    }
    double mn = m - Math.floor(m / 12) * 12;
    double days = daysFromYearMonth((long) ym, (int) mn);
    return days + dt - 1;
  }

  public static double makeDate(double day, double timeInDay) {
    if (Double.isNaN(day) || Double.isInfinite(day) || Double.isNaN(timeInDay) || Double.isInfinite(timeInDay)) {
      return Double.NaN;
    }
    double value = day * MS_PER_DAY + timeInDay;
    return Double.isInfinite(value) ? Double.NaN : value;
  }

  /** The day number of the first of the given month, which may be far outside the representable range. */
  private static double daysFromYearMonth(long year, int month) {
    long y = year;
    int m = month + 1;
    // Howard Hinnant's days_from_civil, for day 1 of the month.
    long yy = m <= 2 ? y - 1 : y;
    long era = Math.floorDiv(yy, 400L);
    long yoe = yy - era * 400;
    long doy = (153 * (m + (m > 2 ? -3 : 9)) + 2) / 5;
    long doe = yoe * 365 + yoe / 4 - yoe / 100 + doy;
    return (double) (era * 146097L + doe - 719468L);
  }

  public static double day(double t) {
    return Math.floor(t / MS_PER_DAY);
  }

  public static double timeWithinDay(double t) {
    double r = t % MS_PER_DAY;
    return r < 0 ? r + MS_PER_DAY : r + 0.0;
  }

  public static double weekDay(double t) {
    double r = (day(t) + 4) % 7;
    return r < 0 ? r + 7 : r + 0.0;
  }

  public static double hourFromTime(double t) {
    double r = Math.floor(t / 3600000) % 24;
    return r < 0 ? r + 24 : r + 0.0;
  }

  public static double minFromTime(double t) {
    double r = Math.floor(t / 60000) % 60;
    return r < 0 ? r + 60 : r + 0.0;
  }

  public static double secFromTime(double t) {
    double r = Math.floor(t / 1000) % 60;
    return r < 0 ? r + 60 : r + 0.0;
  }

  public static double msFromTime(double t) {
    double r = t % 1000;
    return r < 0 ? r + 1000 : r + 0.0;
  }

  public static double yearFromTime(double t) {
    return civil(day(t))[0];
  }

  public static double monthFromTime(double t) {
    return civil(day(t))[1];
  }

  public static double dateFromTime(double t) {
    return civil(day(t))[2];
  }

  /** Year, zero based month and day of month for a day number, by Howard Hinnant's civil_from_days. */
  private static double[] civil(double dayNumber) {
    long z = (long) dayNumber + 719468L;
    long era = Math.floorDiv(z, 146097L);
    long doe = z - era * 146097L;
    long yoe = (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365;
    long y = yoe + era * 400;
    long doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    long mp = (5 * doy + 2) / 153;
    long d = doy - (153 * mp + 2) / 5 + 1;
    long m = mp + (mp < 10 ? 3 : -9);
    if (m <= 2) {
      y += 1;
    }
    return new double[] {y, m - 1, d};
  }
}
