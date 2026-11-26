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

package validator

import (
	"math"
	"time"

	"github.com/validatorjs/validator/internal/jsvalue"
)

// The sanitizers and converters, one function for each of the library's own.
// They return the value the library returns; where the library's own result is
// undefined or null — an email it cannot normalize, a date it cannot read — the
// Go function reports it with its boolean, and where it is the NaN of the
// library's own language the Go function returns it, which math.IsNaN tells
// apart from every other number.

// ToDate converts s to the date the library reads in it. The second result
// reports whether the library could read a date: the library's own toDate
// gives null for a string that is not a date.
func ToDate(s string) (time.Time, bool) {
	result, err := Call("toDate", jsvalue.StringValueStr(s))
	if err != nil || result.Kind != Date {
		return time.Time{}, false
	}
	return msToTime(result.Time), !math.IsNaN(result.Time)
}

// ToFloat converts s to the number the library reads in it, the NaN of the
// library's own language for a string that is not a float.
func ToFloat(s string) float64 {
	result, err := Call("toFloat", jsvalue.StringValueStr(s))
	if err != nil || result.Kind != Number {
		return math.NaN()
	}
	return result.Num
}

// ToInt converts s to the integer the library reads in it, in the radix given
// when there is one and in ten otherwise, the NaN of the library's own
// language for a string that holds no integer. The number the library's own
// toInt returns is the language's own Number, a double, so a value beyond
// the integers of Go is returned as it is.
func ToInt(s string, radix ...int) float64 {
	args := []jsvalue.Value{jsvalue.StringValueStr(s)}
	if len(radix) > 0 {
		args = append(args, jsvalue.NumberValue(float64(radix[0])))
	}
	result, err := Call("toInt", args...)
	if err != nil || result.Kind != Number {
		return math.NaN()
	}
	return result.Num
}

// ToBoolean converts s to a boolean: strictly, only "1" and "true" are true
// and "0" and "false" false; loosely, the way the library's own toBoolean
// does without its second argument, whatever the language does not treat as
// false.
func ToBoolean(s string, strict ...bool) bool {
	args := []jsvalue.Value{jsvalue.StringValueStr(s)}
	if len(strict) > 0 {
		args = append(args, jsvalue.BoolValue(strict[0]))
	}
	result, err := Call("toBoolean", args...)
	if err != nil {
		return false
	}
	return result.Kind == Boolean && result.Bool
}

// Trim removes the characters of chars from both ends of s, the language's
// own whitespace when no characters are given.
func Trim(s string, chars ...string) string {
	return sanitizeTrim("trim", s, chars)
}

// Ltrim removes the characters of chars from the start of s, the language's
// own whitespace when no characters are given.
func Ltrim(s string, chars ...string) string {
	return sanitizeTrim("ltrim", s, chars)
}

// Rtrim removes the characters of chars from the end of s, the language's
// own whitespace when no characters are given.
func Rtrim(s string, chars ...string) string {
	return sanitizeTrim("rtrim", s, chars)
}

// sanitizeTrim calls one of the trimming sanitizers with the characters given,
// which are undefined when the caller gave none.
func sanitizeTrim(name, s string, chars []string) string {
	args := []jsvalue.Value{jsvalue.StringValueStr(s)}
	if len(chars) > 0 {
		args = append(args, jsvalue.StringValueStr(chars[0]))
	}
	return sanitizedString(name, args)
}

// Escape replaces <, >, &, ' and " in s with the entities the library's own
// escape writes.
func Escape(s string) string {
	return sanitizedString("escape", []jsvalue.Value{jsvalue.StringValueStr(s)})
}

// Unescape replaces the entities of the library's own escape with the
// characters they stand for.
func Unescape(s string) string {
	return sanitizedString("unescape", []jsvalue.Value{jsvalue.StringValueStr(s)})
}

// StripLow removes the control characters of s, keeping the new lines and the
// carriage returns when keep is true.
func StripLow(s string, keep ...bool) string {
	args := []jsvalue.Value{jsvalue.StringValueStr(s)}
	if len(keep) > 0 {
		args = append(args, jsvalue.BoolValue(keep[0]))
	}
	return sanitizedString("stripLow", args)
}

// Whitelist removes every character of s that is not in chars.
func Whitelist(s, chars string) string {
	return sanitizedString("whitelist", []jsvalue.Value{jsvalue.StringValueStr(s), jsvalue.StringValueStr(chars)})
}

// Blacklist removes every character of s that is in chars.
func Blacklist(s, chars string) string {
	return sanitizedString("blacklist", []jsvalue.Value{jsvalue.StringValueStr(s), jsvalue.StringValueStr(chars)})
}

// NormalizeEmail normalizes s the way the library's own normalizeEmail does,
// with the options it takes: all_lowercase, gmail_convert_googlemaildotcom,
// gmail_lowercase, gmail_remove_dots, gmail_remove_subaddress,
// icloud_lowercase, icloud_remove_subaddress, outlookdotcom_lowercase,
// outlookdotcom_remove_subaddress, yahoo_lowercase, yahoo_remove_subaddress,
// yandex_convert_yandexru and yandex_lowercase. The second result reports
// whether the library could normalize the address; the library's own
// normalizeEmail gives undefined for an address it cannot.
func NormalizeEmail(s string, opts ...Option) (string, bool) {
	result, err := Call("normalizeEmail", jsvalue.StringValueStr(s), optionValue(opts))
	if err != nil || result.Kind != String {
		return "", false
	}
	return jsvalue.ToString(result.Str), true
}

// PasswordScore scores s the way the library's own isStrongPassword does with
// its returnScore option set, with the options given on top: minLength,
// minLowercase, minNumbers, minSymbols, minUppercase, pointsForContainingLower,
// pointsForContainingNumber, pointsForContainingSymbol,
// pointsForContainingUpper, pointsPerRepeat and pointsPerUnique. The result is
// the NaN of the library's own language for an input that is not a string.
func PasswordScore(s string, opts ...Option) float64 {
	all := append([]Option{SetBool("returnScore", true)}, opts...)
	result, err := Call("isStrongPassword", jsvalue.StringValueStr(s), optionValue(all))
	if err != nil || result.Kind != Number {
		return math.NaN()
	}
	return result.Num
}

// sanitizedString calls the sanitizer named name and returns the string it
// gives, or "" when it gives none.
func sanitizedString(name string, args []jsvalue.Value) string {
	result, err := Call(name, args...)
	if err != nil || result.Kind != String {
		return ""
	}
	return jsvalue.ToString(result.Str)
}

// msToTime builds the time value of the milliseconds since the epoch.
func msToTime(ms float64) time.Time {
	sec := math.Floor(ms / 1000)
	nsec := (ms - sec*1000) * float64(time.Millisecond)
	return time.Unix(int64(sec), int64(nsec)).UTC()
}

// The locale lists the library exports, in the order it exports them.

// IsAlphaLocales lists the locales isAlpha knows.
func IsAlphaLocales() []string { return localeList("isAlphaLocales") }

// IsAlphanumericLocales lists the locales isAlphanumeric knows.
func IsAlphanumericLocales() []string { return localeList("isAlphanumericLocales") }

// IsFloatLocales lists the locales isFloat knows.
func IsFloatLocales() []string { return localeList("isFloatLocales") }

// IsMobilePhoneLocales lists the locales isMobilePhone knows.
func IsMobilePhoneLocales() []string { return localeList("isMobilePhoneLocales") }

// IsPostalCodeLocales lists the locales isPostalCode knows.
func IsPostalCodeLocales() []string { return localeList("isPostalCodeLocales") }

// PassportNumberLocales lists the countries isPassportNumber knows.
func PassportNumberLocales() []string { return localeList("passportNumberLocales") }

// IBANLocales lists the countries that implement IBAN, the list the library
// exports as ibanLocales.
func IBANLocales() []string { return localeList("ibanLocales") }

// localeList reads one of the library's locale lists.
func localeList(name string) []string {
	v, err := Get(name)
	if err != nil || v.Kind != Array {
		return nil
	}
	out := make([]string, 0, len(v.Arr))
	for _, e := range v.Arr {
		out = append(out, jsvalue.ToString(e.Str))
	}
	return out
}
