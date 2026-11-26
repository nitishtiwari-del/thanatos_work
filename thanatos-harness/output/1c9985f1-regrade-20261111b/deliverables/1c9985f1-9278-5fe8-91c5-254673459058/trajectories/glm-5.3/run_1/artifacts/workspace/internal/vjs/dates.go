// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package vjs

import (
	"github.com/validatorjs/validator/internal/jsdate"
	"github.com/validatorjs/validator/internal/jsnum"
	"github.com/validatorjs/validator/internal/jsregexp"
	"github.com/validatorjs/validator/internal/jsstr"
	"github.com/validatorjs/validator/internal/jsvalue"
)

var defaultDateOptions = map[string]jsvalue.Value{
	"format":     jsvalue.StringValueStr("YYYY/MM/DD"),
	"delimiters": jsvalue.ArrayValue([]jsvalue.Value{jsvalue.StringValueStr("/"), jsvalue.StringValueStr("-")}),
	"strictMode": jsvalue.False,
}

var defaultTimeOptions = map[string]jsvalue.Value{
	"hourFormat": jsvalue.StringValueStr("hour24"),
	"mode":       jsvalue.StringValueStr("default"),
}

// reValidFormat reports the formats the library's isDate accepts.
// The library's own format test reads a fresh pattern of its own on every
// call, so the pattern's state never carries over from one call to the next.
const validFormatSrc = `(^(y{4}|y{2})[.\/-](m{1,2})[.\/-](d{1,2})$)|(^(m{1,2})[.\/-](d{1,2})[.\/-]((y{4}|y{2})$))|(^(d{1,2})[.\/-](m{1,2})[.\/-]((y{4}|y{2})$))`
const validFormatFlags = "gi"

// isDate reports whether the input names a date in the format the options
// give, which may also be written as a plain string for compatibility.
func isDate(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	input := arg(args, 0)
	options := arg(args, 1)
	var o *jsvalue.Object
	if options.Kind == jsvalue.String {
		o = merge(jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"format": options})), defaultDateOptions)
	} else {
		o = merge(options, defaultDateOptions)
	}
	if input.Kind == jsvalue.String {
		format, _ := o.GetStr("format")
		formatStr := ""
		if format.Kind == jsvalue.String {
			formatStr = jsvalue.ToString(format.Str)
		} else if !format.IsNullOrUndefined() {
			formatStr = jsvalue.ToString(jsStringOf(format))
		}
		validFormat, err := jsregexp.New(jsvalue.ToUnits(validFormatSrc), validFormatFlags)
		if err != nil {
			return jsvalue.Value{}, thrownFromRegexpError(err)
		}
		if validFormat.Test(jsvalue.ToUnits(formatStr)) {
			strictMode, _ := o.GetStr("strictMode")
			strict := truthy(strictMode)
			if strict && len(input.Str) != len(formatStr) {
				return jsvalue.False, nil
			}
			delimiters, _ := o.GetStr("delimiters")
			var delimList []jsvalue.Value
			if delimiters.Kind == jsvalue.Array {
				delimList = delimiters.Arr
			}
			formatDelimiterV, found := findDelimiter(delimList, jsvalue.ToUnits(formatStr))
			if !found {
				return jsvalue.Value{}, notAFunctionText("options.delimiters.find")
			}
			formatDelimiter := formatDelimiterV
			var dateDelimiter []uint16
			if strict {
				dateDelimiter = formatDelimiter
			} else {
				ddv, found2 := findDelimiter(delimList, input.Str)
				if !found2 {
					// The language splits on the string of an undefined
					// separator, which leaves the input whole.
					dateDelimiter = jsvalue.ToUnits("undefined")
				} else {
					dateDelimiter = ddv
				}
			}
			dateParts := jsstr.SplitStr(input.Str, dateDelimiter, 0)
			formatParts := jsstr.SplitStr(jsstr.ToLower(jsvalue.ToUnits(formatStr)), formatDelimiter, 0)
			dateObj := map[string][]uint16{}
			n := len(dateParts)
			if len(formatParts) > n {
				n = len(formatParts)
			}
			for i := 0; i < n; i++ {
				var dateWord, formatWord []uint16
				if i < len(dateParts) {
					dateWord = dateParts[i]
				}
				if i < len(formatParts) {
					formatWord = formatParts[i]
				}
				if len(dateWord) == 0 || len(formatWord) == 0 || len(dateWord) != len(formatWord) {
					return jsvalue.False, nil
				}
				if len(formatWord) > 0 {
					dateObj[jsvalue.ToString(formatWord[0:1])] = dateWord
				}
			}
			fullYear, hasYear := dateObj["y"]
			if !hasYear {
				fullYear = nil
			}
			if len(fullYear) > 0 && fullYear[0] == '-' {
				return jsvalue.False, nil
			}
			if len(fullYear) == 2 {
				parsedYear := jsnum.ParseInt(fullYear, 10)
				if jsIsNaN(parsedYear) {
					return jsvalue.False, nil
				}
				currentYearLastTwo := jsdateNowYear() % 100
				if parsedYear < float64(currentYearLastTwo) {
					fullYear = jsstr.Concat(jsvalue.ToUnits("20"), fullYear)
				} else {
					fullYear = jsstr.Concat(jsvalue.ToUnits("19"), fullYear)
				}
			}
			month := dateObj["m"]
			if len(month) == 1 {
				month = jsstr.Concat(jsvalue.ToUnits("0"), month)
			}
			day := dateObj["d"]
			if len(day) == 1 {
				day = jsstr.Concat(jsvalue.ToUnits("0"), day)
			}
			dateUnits := jsstr.Concat(jsstr.Concat(jsstr.Concat(jsstr.Concat(
				fullYear, jsvalue.ToUnits("-")), month), jsvalue.ToUnits("-")), day)
			dateUnits = jsstr.Concat(dateUnits, jsvalue.ToUnits("T00:00:00.000Z"))
			t, ok := jsdate.Parse(dateUnits)
			if !ok {
				return jsvalue.False, nil
			}
			_, _, utcDay, _, _, _, _ := jsdate.Parts(t)
			return jsvalue.BoolValue(float64(utcDay) == jsnum.ToNumber(dateObj["d"])), nil
		}
	}
	strictMode, _ := o.GetStr("strictMode")
	if !truthy(strictMode) {
		if input.Kind == jsvalue.Date {
			return jsvalue.BoolValue(!jsIsNaN(input.Num)), nil
		}
		return jsvalue.False, nil
	}
	return jsvalue.False, nil
}

// findDelimiter reads the first delimiter of the list the string holds.
func findDelimiter(list []jsvalue.Value, s []uint16) ([]uint16, bool) {
	for _, d := range list {
		if d.Kind != jsvalue.String {
			continue
		}
		if jsstr.IndexOf(s, d.Str, 0) >= 0 {
			return d.Str, true
		}
	}
	return nil, false
}

// jsIsNaN reports whether a number is not a number.
func jsIsNaN(f float64) bool { return f != f }

// isTime reports whether the input names a time of the hour format and mode
// the options give.
func isTime(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	input := arg(args, 0)
	o := merge(arg(args, 1), defaultTimeOptions)
	if input.Kind != jsvalue.String {
		return jsvalue.False, nil
	}
	hourFormat, _ := o.GetStr("hourFormat")
	mode, _ := o.GetStr("mode")
	if _, ok := timeFormats[jsvalue.ToString(jsStringOf(hourFormat))]; !ok {
		return jsvalue.Value{}, readPropertyError(jsvalue.UndefinedValue, jsvalue.ToString(jsStringOf(mode)))
	}
	modes := timeFormats[jsvalue.ToString(jsStringOf(hourFormat))]
	p, ok := modes[jsvalue.ToString(jsStringOf(mode))]
	if !ok {
		return jsvalue.Value{}, readPropertyError(jsvalue.UndefinedValue, "test")
	}
	return jsvalue.BoolValue(p.Test(input.Str)), nil
}

var timeFormats = map[string]map[string]*jsregexp.RegExp{
	"hour24": {
		"default":             mustRegexp(`^([01]?[0-9]|2[0-3]):([0-5][0-9])$`, ""),
		"withSeconds":         mustRegexp(`^([01]?[0-9]|2[0-3]):([0-5][0-9]):([0-5][0-9])$`, ""),
		"withOptionalSeconds": mustRegexp(`^([01]?[0-9]|2[0-3]):([0-5][0-9])(?::([0-5][0-9]))?$`, ""),
	},
	"hour12": {
		"default":             mustRegexp(`^(0?[1-9]|1[0-2]):([0-5][0-9]) (A|P)M$`, ""),
		"withSeconds":         mustRegexp(`^(0?[1-9]|1[0-2]):([0-5][0-9]):([0-5][0-9]) (A|P)M$`, ""),
		"withOptionalSeconds": mustRegexp(`^(0?[1-9]|1[0-2]):([0-5][0-9])(?::([0-5][0-9]))? (A|P)M$`, ""),
	},
}

// isISO8601 reports whether the string is an ISO 8601 date, in strict form
// and with the strict separator when the options ask.
func isISO8601(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISO8601")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := arg(args, 1)
	if o.Kind == jsvalue.Undefined {
		o = jsvalue.ObjectValue(jsvalue.NewObject())
	}
	strictSep := false
	strict := false
	if o.Kind == jsvalue.PlainObject {
		if v, has := o.Obj.GetStr("strictSeparator"); has {
			strictSep = truthy(v)
		}
		if v, has := o.Obj.GetStr("strict"); has {
			strict = truthy(v)
		}
	} else if o.Kind == jsvalue.Null {
		return jsvalue.Value{}, readPropertyError(o, "strictSeparator")
	} else {
		if v, has := propOf(o, "strictSeparator"); has {
			strictSep = truthy(v)
		}
		if v, has := propOf(o, "strict"); has {
			strict = truthy(v)
		}
	}
	p := reISO8601
	if strictSep {
		p = reISO8601Strict
	}
	check := p.Test(units)
	if check && strict {
		return jsvalue.BoolValue(iso8601ValidDate(units)), nil
	}
	return jsvalue.BoolValue(check), nil
}

var (
	reISO8601       = mustRegexp(`^([\+-]?\d{4}(?!\d{2}\b))((-?)((0[1-9]|1[0-2])(\3([12]\d|0[1-9]|3[01]))?|W([0-4]\d|5[0-3])(-?[1-7])?|(00[1-9]|0[1-9]\d|[12]\d{2}|3([0-5]\d|6[1-6])))([T\s]((([01]\d|2[0-3])((:?)[0-5]\d)?|24:?00)([\.,]\d+(?!:))?)?(\17[0-5]\d([\.,]\d+)?)?([zZ]|([\+-])([01]\d|2[0-3]):?([0-5]\d)?)?)?)?$`, "")
	reISO8601Strict = mustRegexp(`^([\+-]?\d{4}(?!\d{2}\b))((-?)((0[1-9]|1[0-2])(\3([12]\d|0[1-9]|3[01]))?|W([0-4]\d|5[0-3])(-?[1-7])?|(00[1-9]|0[1-9]\d|[12]\d{2}|3([0-5]\d|6[1-6])))([T]((([01]\d|2[0-3])((:?)[0-5]\d)?|24:?00)([\.,]\d+(?!:))?)?(\17[0-5]\d([\.,]\d+)?)?([zZ]|([\+-])([01]\d|2[0-3]):?([0-5]\d)?)?)?)?$`, "")
)

// iso8601ValidDate checks a string the ISO 8601 check already accepted for a
// real calendar date.
func iso8601ValidDate(units []uint16) bool {
	m := reISOOrdinalDate.Exec(units)
	if m != nil {
		oYear := jsnum.ToNumber(capture(units, m, 1))
		oDay := jsnum.ToNumber(capture(units, m, 2))
		if (int(oYear)%4 == 0 && int(oYear)%100 != 0) || int(oYear)%400 == 0 {
			return oDay <= 366
		}
		return oDay <= 365
	}
	mm := reISOYMDDate.Exec(units)
	if mm == nil {
		return false
	}
	year := jsnum.ToNumber(capture(units, mm, 1))
	month := jsnum.ToNumber(capture(units, mm, 2))
	day := jsnum.ToNumber(capture(units, mm, 3))
	monthString := ""
	if month != 0 {
		monthString = padLeft2(jsnum.ToString(month))
	}
	dayString := ""
	if day != 0 {
		dayString = padLeft2(jsnum.ToString(day))
	}
	if monthString == "" {
		monthString = "01"
	}
	if dayString == "" {
		dayString = "01"
	}
	t, ok := jsdate.Parse(jsvalue.ToUnits(jsnum.ToString(year) + "-" + monthString + "-" + dayString))
	if !ok {
		return false
	}
	if month != 0 && day != 0 {
		y, mo, d, _, _, _, _ := jsdate.Parts(t)
		return float64(y) == year && float64(mo) == month && float64(d) == day
	}
	return true
}

var (
	reISOOrdinalDate = mustRegexp(`^(\d{4})-?(\d{3})([ T]{1}\.*|$)`, "")
	reISOYMDDate     = mustRegexp(`(\d{4})-?(\d{0,2})-?(\d*)`, "")
)

// isRFC3339 reports whether the string is an RFC 3339 date and time.
func isRFC3339(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isRFC3339")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reRFC3339.Test(units)), nil
}

var reRFC3339 = mustRegexp(`^[0-9]{4}-(0[1-9]|1[0-2])-([12]\d|0[1-9]|3[01])[ tT]([01][0-9]|2[0-3]):[0-5][0-9]:([0-5][0-9]|60)(\.[0-9]+)?([zZ]|[-+]([01][0-9]|2[0-3]):[0-5][0-9])$`, "")

// isAfter reports whether the date is after the comparison date, which
// defaults to now and may be given as a plain string for compatibility.
func isAfter(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	return afterOrBefore(args, ">")
}

// isBefore reports whether the date is before the comparison date, which
// defaults to now and may be given as a plain string for compatibility.
func isBefore(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	return afterOrBefore(args, "<")
}

// afterOrBefore is the shared body of the library's isAfter and isBefore.
func afterOrBefore(args []jsvalue.Value, op string) (jsvalue.Value, *jsvalue.Thrown) {
	options := arg(args, 1)
	var comparisonDateV jsvalue.Value
	switch options.Kind {
	case jsvalue.Null:
		return jsvalue.Value{}, readPropertyError(options, "comparisonDate")
	case jsvalue.PlainObject, jsvalue.Array, jsvalue.Date, jsvalue.RegExp, jsvalue.Err, jsvalue.Function, jsvalue.BigInt, jsvalue.Symbol:
		v, _ := propOf(options, "comparisonDate")
		comparisonDateV = v
	default:
		comparisonDateV = options
	}
	if comparisonDateV.IsNullOrUndefined() || comparisonDateV.Kind == jsvalue.Number && !jsIsNaN(comparisonDateV.Num) && comparisonDateV.Num == 0 {
		comparisonDateV = jsvalue.StringValueStr(jsdate.NowString())
	}
	if comparisonDateV.IsNullOrUndefined() {
		comparisonDateV = jsvalue.StringValueStr(jsdate.NowString())
	}
	comparison, t := toDate([]jsvalue.Value{comparisonDateV})
	if t != nil {
		return jsvalue.Value{}, t
	}
	original, t2 := toDate([]jsvalue.Value{arg(args, 0)})
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	if comparison.IsNull() || original.IsNull() {
		return jsvalue.False, nil
	}
	if op == ">" {
		return jsvalue.BoolValue(original.Time > comparison.Time), nil
	}
	return jsvalue.BoolValue(original.Time < comparison.Time), nil
}

// isISO6346 reports whether the string is a freight container identifier.
func isISO6346(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISO6346")
	if t != nil {
		return jsvalue.Value{}, t
	}
	str := jsstr.ToUpper(units)
	if !reISO6346Str.Test(str) {
		return jsvalue.False, nil
	}
	if len(str) == 11 {
		sum := 0
		for i := 0; i < len(str)-1; i++ {
			c := str[i]
			if !reSingleDigit.Test(str[i : i+1]) {
				letterCode := int(c) - 55
				var convertedCode int
				switch {
				case letterCode < 11:
					convertedCode = letterCode
				case letterCode >= 11 && letterCode <= 20:
					convertedCode = 12 + (letterCode % 11)
				case letterCode >= 21 && letterCode <= 30:
					convertedCode = 23 + (letterCode % 21)
				default:
					convertedCode = 34 + (letterCode % 31)
				}
				sum += convertedCode * (1 << i)
			} else {
				sum += (int(c) - '0') * (1 << i)
			}
		}
		checkSumDigit := sum % 11
		if checkSumDigit == 10 {
			checkSumDigit = 0
		}
		return jsvalue.BoolValue(float64(int(str[len(str)-1])-'0') == float64(checkSumDigit)), nil
	}
	return jsvalue.True, nil
}

var (
	reISO6346Str  = mustRegexp(`^[A-Z]{3}(U[0-9]{7})|([J,Z][0-9]{6,7})$`, "")
	reSingleDigit = mustRegexp(`^[0-9]$`, "")
)
