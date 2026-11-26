package temporal

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// isoDate is an ISO 8601 calendar date record.
type isoDate struct {
	year, month, day int
}

// timeRecord is a time-of-day record. deltaDays is only used by the balancing
// operations that can roll over into another day.
type timeRecord struct {
	deltaDays                                                  int
	hour, minute, second, millisecond, microsecond, nanosecond int
}

// isoDateTime combines an ISO date with a time of day.
type isoDateTime struct {
	isoDate isoDate
	time    timeRecord
}

// dateDuration is the date portion of an internal duration.
type dateDuration struct {
	years, months, weeks, days float64
}

// internalDuration is the internal duration record: a date duration plus an
// exact time duration.
type internalDuration struct {
	date dateDuration
	time timeDuration
}

func combineISODateAndTimeRecord(d isoDate, t timeRecord) isoDateTime {
	return isoDateTime{isoDate: d, time: timeRecord{
		hour: t.hour, minute: t.minute, second: t.second,
		millisecond: t.millisecond, microsecond: t.microsecond, nanosecond: t.nanosecond,
	}}
}

func midnightTimeRecord() timeRecord { return timeRecord{} }

func noonTimeRecord() timeRecord { return timeRecord{hour: 12} }

func zeroDateDuration() dateDuration { return dateDuration{} }

func adjustDateDurationRecord(d dateDuration, newDays float64) dateDuration {
	return dateDuration{years: d.years, months: d.months, weeks: d.weeks, days: newDays}
}

func adjustDateDurationRecordWeeks(d dateDuration, newDays, newWeeks float64) dateDuration {
	return dateDuration{years: d.years, months: d.months, weeks: newWeeks, days: newDays}
}

func adjustDateDurationRecordMonths(d dateDuration, newDays, newWeeks, newMonths float64) dateDuration {
	return dateDuration{years: d.years, months: newMonths, weeks: newWeeks, days: newDays}
}

func dateDurationSign(d dateDuration) int {
	for _, v := range []float64{d.years, d.months, d.weeks, d.days} {
		if v != 0 {
			if v < 0 {
				return -1
			}
			return 1
		}
	}
	return 0
}

func internalDurationSign(d internalDuration) int {
	if s := dateDurationSign(d.date); s != 0 {
		return s
	}
	return d.time.sign()
}

func combineDateAndTimeDuration(d dateDuration, t timeDuration) internalDuration {
	dateSign := dateDurationSign(d)
	timeSign := t.sign()
	assert(dateSign == 0 || timeSign == 0 || dateSign == timeSign,
		"should not be able to create mixed sign duration fields here")
	return internalDuration{date: d, time: t}
}

// timeDuration is an exact duration of time, in nanoseconds.
type timeDuration struct {
	totalNs *big.Int
}

var timeDurationMax, _ = new(big.Int).SetString("9007199254740991999999999", 10)

func zeroTimeDuration() timeDuration { return timeDuration{totalNs: big.NewInt(0)} }

func newTimeDuration(totalNs *big.Int) timeDuration {
	assert(bigAbs(totalNs).Cmp(timeDurationMax) <= 0, "integer too big")
	return timeDuration{totalNs: totalNs}
}

func (td timeDuration) ns() *big.Int {
	if td.totalNs == nil {
		return bigZero
	}
	return td.totalNs
}

// sec is the whole number of seconds, truncated towards zero.
func (td timeDuration) sec() float64 {
	q, _ := bigDivMod(td.ns(), bigBillion)
	return bigToFloat(q)
}

// subsec is the sub-second part in nanoseconds, with the sign of the duration.
func (td timeDuration) subsec() int {
	_, r := bigDivMod(td.ns(), bigBillion)
	return int(r.Int64())
}

func validateNewTimeDuration(totalNs *big.Int, operation string) timeDuration {
	if bigAbs(totalNs).Cmp(timeDurationMax) > 0 {
		throwRangeError("%s of duration time units cannot exceed %s s", operation, timeDurationMax.String())
	}
	return newTimeDuration(totalNs)
}

func timeDurationFromEpochNsDiff(epochNs1, epochNs2 *big.Int) timeDuration {
	return newTimeDuration(new(big.Int).Sub(epochNs1, epochNs2))
}

func timeDurationFromComponents(h, min, s, ms, us, ns float64) timeDuration {
	total := new(big.Int).Set(bigFromFloat(ns))
	total.Add(total, new(big.Int).Mul(bigFromFloat(us), big.NewInt(1000)))
	total.Add(total, new(big.Int).Mul(bigFromFloat(ms), bigMillion))
	total.Add(total, new(big.Int).Mul(bigFromFloat(s), bigBillion))
	total.Add(total, new(big.Int).Mul(bigFromFloat(min), big.NewInt(60e9)))
	total.Add(total, new(big.Int).Mul(bigFromFloat(h), big.NewInt(3600e9)))
	return validateNewTimeDuration(total, "total")
}

func (td timeDuration) abs() timeDuration {
	return newTimeDuration(bigAbs(td.ns()))
}

func (td timeDuration) add(other timeDuration) timeDuration {
	return validateNewTimeDuration(new(big.Int).Add(td.ns(), other.ns()), "sum")
}

func (td timeDuration) add24HourDays(days float64) timeDuration {
	assert(isIntegralNumber(days), "days must be an integer")
	delta := new(big.Int).Mul(bigFromFloat(days), bigDayNs)
	return validateNewTimeDuration(new(big.Int).Add(td.ns(), delta), "sum")
}

func (td timeDuration) addToEpochNs(epochNs *big.Int) *big.Int {
	return new(big.Int).Add(epochNs, td.ns())
}

func (td timeDuration) cmp(other timeDuration) int {
	return td.ns().Cmp(other.ns())
}

func (td timeDuration) divmod(n float64) (float64, timeDuration) {
	assert(n != 0, "division by zero")
	q, r := bigDivMod(td.ns(), bigFromFloat(n))
	return bigToFloat(q), newTimeDuration(r)
}

// fdiv divides by n and returns a float64 with the long-division precision of
// the JavaScript implementation.
func (td timeDuration) fdiv(n *big.Int) float64 {
	assert(n.Sign() != 0, "division by zero")
	quotient, remainder := bigDivMod(td.ns(), n)

	const precision = 50
	var decimalDigits strings.Builder
	sign := 1.0
	if td.ns().Sign() < 0 {
		sign = -1
	}
	if n.Sign() < 0 {
		sign = -sign
	} else if n.Sign() == 0 {
		sign = 0
	}
	digits := 0
	for remainder.Sign() != 0 && digits < precision {
		remainder = new(big.Int).Mul(remainder, bigTen)
		var digit *big.Int
		digit, remainder = bigDivMod(remainder, n)
		d := digit.Int64()
		if d < 0 {
			d = -d
		}
		decimalDigits.WriteString(strconv.FormatInt(d, 10))
		digits++
	}
	text := bigAbs(quotient).String() + "." + decimalDigits.String()
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		value = math.Inf(1)
	}
	return sign * value
}

func (td timeDuration) isZero() bool { return td.ns().Sign() == 0 }

func (td timeDuration) round(increment *big.Int, mode string) timeDuration {
	if increment.Cmp(bigOne) == 0 {
		return td
	}
	quotient, remainder := bigDivMod(td.ns(), increment)
	negative := td.ns().Sign() < 0
	r1 := new(big.Int).Mul(bigAbs(quotient), increment)
	r2 := new(big.Int).Add(r1, increment)
	cmp := bigAbs(new(big.Int).Mul(remainder, bigTwo)).Cmp(increment)
	urm := getUnsignedRoundingMode(mode, negative)
	rounded := r1
	if remainder.Sign() != 0 {
		rounded = applyUnsignedRoundingModeBig(r1, r2, cmp, bigIsEven(quotient), urm)
	}
	result := new(big.Int).Set(rounded)
	if negative {
		result.Neg(result)
	}
	return validateNewTimeDuration(result, "rounding")
}

func (td timeDuration) sign() int {
	return td.ns().Sign()
}

func (td timeDuration) subtract(other timeDuration) timeDuration {
	return validateNewTimeDuration(new(big.Int).Sub(td.ns(), other.ns()), "difference")
}
