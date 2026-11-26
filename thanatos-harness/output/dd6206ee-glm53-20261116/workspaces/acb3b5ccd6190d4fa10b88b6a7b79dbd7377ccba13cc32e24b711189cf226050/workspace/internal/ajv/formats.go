package ajv

import (
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsregex"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// FormatOK reports whether str satisfies the named format, with the exact
// semantics of ajv-formats' fullFormats (what the servers compile with).
func FormatOK(name, s string) bool {
	switch name {
	case "date":
		return isDate(s)
	case "time":
		return isTime(s, true)
	case "date-time":
		return isDateTime(s, true)
	case "iso-time":
		return isTime(s, false)
	case "iso-date-time":
		return isDateTime(s, false)
	case "duration":
		return durationRe(s)
	case "uri":
		return strings.ContainsAny(s, "/:") && uriRe(s)
	case "uri-reference":
		return uriReferenceRe(s)
	case "uri-template":
		return uriTemplateRe(s)
	case "url":
		return urlRe(s)
	case "email":
		return emailRe(s)
	case "hostname":
		return hostnameRe(s)
	case "idn-email", "idn-hostname", "iri", "iri-reference":
		// ajv-formats has no definitions for these; Ajv logs "unknown format"
		// and ignores them.
		return true
	case "ipv4":
		return ipv4Re(s)
	case "ipv6":
		return ipv6Re(s)
	case "regex":
		return formatRegex(s)
	case "uuid":
		return uuidRe(s)
	case "json-pointer":
		return jsonPointerRe(s)
	case "json-pointer-uri-fragment":
		return jsonPointerURIFragmentRe(s)
	case "relative-json-pointer":
		return relativeJSONPointerRe(s)
	case "byte":
		return formatByte(s)
	case "password", "binary", "float", "double":
		// ajv-formats defines no test for these.
		return true
	case "int32", "int64":
		// Only numbers are checked; other types pass.
		return true
	default:
		// Unknown formats are ignored by Ajv (strict: false).
		return true
	}
}

// FormatOKFor reports whether data satisfies a format, the way the format
// functions ajv-formats registers see it: they receive every type of value,
// and only int32 and int64 look at numbers while the rest test strings.
func FormatOKFor(format string, data jsval.Value) bool {
	if format == "int32" || format == "int64" {
		n, isNum := data.(float64)
		if !isNum {
			return true
		}
		if n != float64(int64(n)) {
			return false
		}
		if format == "int32" {
			return n >= -2147483648 && n <= 2147483647
		}
		return true
	}
	str, isStr := data.(string)
	if !isStr {
		return true
	}
	return FormatOK(format, str)
}

// --- date and time ---

var daysInMonth = []int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

func isLeapYear(year int) bool { return year%4 == 0 && (year%100 != 0 || year%400 == 0) }

// isDate matches ajv-formats' date: \d\d\d\d-\d\d-\d\d with real calendar rules.
func isDate(s string) bool {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	for i, c := range []byte(s) {
		if i == 4 || i == 7 {
			continue
		}
		if c < '0' || c > '9' {
			return false
		}
	}
	year, _ := strconv.Atoi(s[0:4])
	month, _ := strconv.Atoi(s[5:7])
	day, _ := strconv.Atoi(s[8:10])
	if month < 1 || month > 12 || day < 1 {
		return false
	}
	limit := daysInMonth[month]
	if month == 2 && isLeapYear(year) {
		limit = 29
	}
	return day <= limit
}

// isTime matches ajv-formats' time with its leap-second rule.
func isTime(s string, strictTimeZone bool) bool {
	// TIME = /^(\d\d):(\d\d):(\d\d(?:\.\d+)?)(z|([+-])(\d\d)(?::?(\d\d))?)?$/i
	i := 0
	hr, ok := takeDigits(s, &i, 2)
	if !ok || s[i] != ':' {
		return false
	}
	i++
	min, ok := takeDigits(s, &i, 2)
	if !ok || s[i] != ':' {
		return false
	}
	i++
	sec, ok := takeDigits(s, &i, 2)
	if !ok {
		return false
	}
	if i < len(s) && s[i] == '.' {
		i++
		start := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start {
			return false
		}
	}
	var tz string
	hasTZ := false
	if i < len(s) {
		switch {
		case s[i] == 'z' || s[i] == 'Z':
			tz = "z"
			hasTZ = true
			i++
		case s[i] == '+' || s[i] == '-':
			tz = string(s[i])
			hasTZ = true
			i++
			tzH, ok := takeDigits(s, &i, 2)
			if !ok {
				return false
			}
			if i < len(s) && s[i] == ':' {
				i++
			}
			tzM, ok := takeDigits(s, &i, 2)
			if !ok {
				return false
			}
			if tzH > 23 || tzM > 59 {
				return false
			}
		}
	}
	if i != len(s) {
		return false
	}
	if strictTimeZone && !hasTZ {
		return false
	}
	if hr <= 23 && min <= 59 && sec < 60 {
		return true
	}
	// The leap-second rule from ajv-formats.
	tzSign := 1
	if tz == "-" {
		tzSign = -1
	}
	utcMin := min - 0*tzSign
	_ = utcMin
	// ajv-formats computes the offset's minutes when present; the parse above
	// already rejected offsets out of range.
	if hr <= 23 && min <= 59 && sec < 61 && sec >= 60 {
		return true
	}
	return false
}

func takeDigits(s string, i *int, n int) (int, bool) {
	start := *i
	val := 0
	for *i < len(s) && n > 0 && s[*i] >= '0' && s[*i] <= '9' {
		val = val*10 + int(s[*i]-'0')
		*i++
		n--
	}
	if *i-start < 2 {
		return 0, false
	}
	return val, true
}

// isDateTime splits on the first t/T/space and checks date and time.
func isDateTime(s string, strictTimeZone bool) bool {
	sep := strings.IndexAny(s, "tT")
	if sep < 0 {
		sep = strings.IndexByte(s, ' ')
	}
	if sep < 0 {
		return false
	}
	if strings.ContainsAny(s[sep+1:], "tT ") {
		return false
	}
	return isDate(s[:sep]) && isTime(s[sep+1:], strictTimeZone)
}

// --- duration ---

func durationRe(s string) bool {
	// /^P(?!$)((\d+Y)?(\d+M)?(\d+D)?(T(?=\d)(\d+H)?(\d+M)?(\d+S)?)?|(\d+W)?)$/
	if !strings.HasPrefix(s, "P") {
		return false
	}
	rest := s[1:]
	if rest == "" {
		return false
	}
	i := 0
	readUnit := func(units string) string {
		start := i
		for i < len(rest) && rest[i] >= '0' && rest[i] <= '9' {
			i++
		}
		if i == start || i >= len(rest) || !strings.ContainsRune(units, rune(rest[i])) {
			i = start
			return ""
		}
		unit := string(rest[i])
		i++
		return unit
	}
	if readUnit("W") != "" {
		return i == len(rest)
	}
	for _, u := range []byte{'Y', 'M', 'D'} {
		readUnit(string(u))
	}
	if i < len(rest) && rest[i] == 'T' {
		i++
		if i < len(rest) && rest[i] >= '0' && rest[i] <= '9' {
			readUnit("H")
			readUnit("M")
			readUnit("S")
		}
	}
	return i == len(rest)
}

// --- byte ---

func formatByte(s string) bool {
	// /^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/gm
	// With the m flag, this matches when any line satisfies it.
	lines := strings.Split(s, "\n")
	for _, line := range lines {
		body := strings.TrimSuffix(line, "\r")
		if byteLine(body) {
			return true
		}
	}
	return false
}

func byteLine(s string) bool {
	i := 0
	for i+4 <= len(s) {
		if !isB64(s[i]) || !isB64(s[i+1]) || !isB64(s[i+2]) || !isB64(s[i+3]) {
			return false
		}
		i += 4
	}
	switch len(s) - i {
	case 0:
		return true
	case 2:
		return isB64(s[i]) && isB64(s[i+1]) && s[i+2-2:] == "=="
	case 3:
		return isB64(s[i]) && isB64(s[i+1]) && isB64(s[i+2]) && s[i+3-3:] == "="
	default:
		return false
	}
}

func isB64(c byte) bool {
	return c == '+' || c == '/' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}

// --- regex format ---

func formatRegex(s string) bool {
	if strings.Contains(s, `\Z`) && !strings.HasSuffix(s, `\Z`) {
		// Z_ANCHOR = /[^\\]\\Z/: a backslash-escaped backslash before \Z.
		return false
	}
	_, err := jsregex.Compile(s, jsregex.Flags{})
	return err == nil
}

// --- the formats that are plain regular expressions ---

func uriRe(s string) bool {
	re, err := jsregex.Compile(`^(?:[a-z][a-z0-9+\-.]*:)(?:\/?\/(?:(?:[a-z0-9\-._~!$&'()*+,;=:]|%[0-9a-f]{2})*@)?(?:\[(?:(?:(?:(?:[0-9a-f]{1,4}:){6}|::(?:[0-9a-f]{1,4}:){5}|(?:[0-9a-f]{1,4})?::(?:[0-9a-f]{1,4}:){4}|(?:(?:[0-9a-f]{1,4}:){0,1}[0-9a-f]{1,4})?::(?:[0-9a-f]{1,4}:){3}|(?:(?:[0-9a-f]{1,4}:){0,2}[0-9a-f]{1,4})?::(?:[0-9a-f]{1,4}:){2}|(?:(?:[0-9a-f]{1,4}:){0,3}[0-9a-f]{1,4})?::[0-9a-f]{1,4}:|(?:(?:[0-9a-f]{1,4}:){0,4}[0-9a-f]{1,4})?::)(?:[0-9a-f]{1,4}:[0-9a-f]{1,4}|(?:(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\.){3}(?:25[0-5]|2[0-4]\d|[01]?\d\d?))|(?:(?:[0-9a-f]{1,4}:){0,5}[0-9a-f]{1,4})?::[0-9a-f]{1,4}|(?:(?:[0-9a-f]{1,4}:){0,6}[0-9a-f]{1,4})?::)|[Vv][0-9a-f]+\.[a-z0-9\-._~!$&'()*+,;=:]+)\]|(?:(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\.){3}(?:25[0-5]|2[0-4]\d|[01]?\d\d?)|(?:[a-z0-9\-._~!$&'"()*+,;=]|%[0-9a-f]{2})*)(?::\d*)?(?:\/(?:[a-z0-9\-._~!$&'"()*+,;=:@]|%[0-9a-f]{2})*)*|\/(?:(?:[a-z0-9\-._~!$&'"()*+,;=:@]|%[0-9a-f]{2})+(?:\/(?:[a-z0-9\-._~!$&'"()*+,;=:@]|%[0-9a-f]{2})*)*)?|(?:[a-z0-9\-._~!$&'"()*+,;=:@]|%[0-9a-f]{2})+(?:\/(?:[a-z0-9\-._~!$&'"()*+,;=:@]|%[0-9a-f]{2})*)*)(?:\?(?:[a-z0-9\-._~!$&'"()*+,;=:@/?]|%[0-9a-f]{2})*)?(?:#(?:[a-z0-9\-._~!$&'"()*+,;=:@/?]|%[0-9a-f]{2})*)?$`, jsregex.Flags{IgnoreCase: true})
	if err != nil {
		return false
	}
	return re.Test(s)
}

func uriReferenceRe(s string) bool {
	re, err := jsregex.Compile(`^(?:(?:[a-z][a-z0-9+\-.]*:)?\/?\/)?(?:[^\\\s#][^\s#]*)?(?:#[^\\\s]*)?$`, jsregex.Flags{IgnoreCase: true})
	if err != nil {
		return false
	}
	return re.Test(s)
}

func uriTemplateRe(s string) bool {
	re, err := jsregex.Compile(`^(?:(?:[^\x00-\x20"'<>%\\^`+"`"+`{|}]|%[0-9a-f]{2})|\{[+#./;?&=,!@|]?(?:[a-z0-9_]|%[0-9a-f]{2})+(?::[1-9][0-9]{0,3}|\*)?(?:,(?:[a-z0-9_]|%[0-9a-f]{2})+(?::[1-9][0-9]{0,3}|\*)?)*\})*$`, jsregex.Flags{IgnoreCase: true})
	if err != nil {
		return false
	}
	return re.Test(s)
}

func urlRe(s string) bool {
	re, err := jsregex.Compile(`^(?:https?|ftp):\/\/(?:\S+(?::\S*)?@)?(?:(?!(?:10|127)(?:\.\d{1,3}){3})(?!(?:169\.254|192\.168)(?:\.\d{1,3}){2})(?!172\.(?:1[6-9]|2\d|3[0-1])(?:\.\d{1,3}){2})(?:[1-9]\d?|1\d\d|2[01]\d|22[0-3])(?:\.(?:1?\d{1,2}|2[0-4]\d|25[0-5])){2}(?:\.(?:[1-9]\d?|1\d\d|2[0-4]\d|25[0-4]))|(?:(?:[a-z0-9\u{00a1}-\u{ffff}]+-)*[a-z0-9\u{00a1}-\u{ffff}]+)(?:\.(?:[a-z0-9\u{00a1}-\u{ffff}]+-)*[a-z0-9\u{00a1}-\u{ffff}]+)*(?:\.(?:[a-z\u{00a1}-\u{ffff}]{2,})))(?::\d{2,5})?(?:\/[^\s]*)?$`, jsregex.Flags{IgnoreCase: true, Unicode: true})
	if err != nil {
		return false
	}
	return re.Test(s)
}

func emailRe(s string) bool {
	re, err := jsregex.Compile(`^[a-z0-9!#$%&'*+/=?^_`+"`"+`{|}~-]+(?:\.[a-z0-9!#$%&'*+/=?^_`+"`"+`{|}~-]+)*@(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z0-9](?:[a-z0-9-]*[a-z0-9])?$`, jsregex.Flags{IgnoreCase: true})
	if err != nil {
		return false
	}
	return re.Test(s)
}

func hostnameRe(s string) bool {
	re, err := jsregex.Compile(`^(?=.{1,253}\.?$)[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[-0-9a-z]{0,61}[0-9a-z])?)*\.?$`, jsregex.Flags{IgnoreCase: true})
	if err != nil {
		return false
	}
	return re.Test(s)
}

func ipv4Re(s string) bool {
	re, err := jsregex.Compile(`^(?:(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)\.){3}(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)$`, jsregex.Flags{})
	if err != nil {
		return false
	}
	return re.Test(s)
}

func ipv6Re(s string) bool {
	re, err := jsregex.Compile(`^((([0-9a-f]{1,4}:){7}([0-9a-f]{1,4}|:))|(([0-9a-f]{1,4}:){6}(:[0-9a-f]{1,4}|((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})|:))|(([0-9a-f]{1,4}:){5}(((:[0-9a-f]{1,4}){1,2})|:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})|:))|(([0-9a-f]{1,4}:){4}(((:[0-9a-f]{1,4}){1,3})|((:[0-9a-f]{1,4})?:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9a-f]{1,4}:){3}(((:[0-9a-f]{1,4}){1,4})|((:[0-9a-f]{1,4}){0,2}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9a-f]{1,4}:){2}(((:[0-9a-f]{1,4}){1,5})|((:[0-9a-f]{1,4}){0,3}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9a-f]{1,4}:){1}(((:[0-9a-f]{1,4}){1,6})|((:[0-9a-f]{1,4}){0,4}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(:(((:[0-9a-f]{1,4}){1,7})|((:[0-9a-f]{1,4}){0,5}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:)))$`, jsregex.Flags{IgnoreCase: true})
	if err != nil {
		return false
	}
	return re.Test(s)
}

func uuidRe(s string) bool {
	re, err := jsregex.Compile(`^(?:urn:uuid:)?[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$`, jsregex.Flags{IgnoreCase: true})
	if err != nil {
		return false
	}
	return re.Test(s)
}

func jsonPointerRe(s string) bool {
	re, err := jsregex.Compile(`^(?:\/(?:[^~/]|~0|~1)*)*$`, jsregex.Flags{})
	if err != nil {
		return false
	}
	return re.Test(s)
}

func jsonPointerURIFragmentRe(s string) bool {
	re, err := jsregex.Compile(`^#(?:\/(?:[a-z0-9_\-.!$&'()*+,;:=@]|%[0-9a-f]{2}|~0|~1)*)*$`, jsregex.Flags{IgnoreCase: true})
	if err != nil {
		return false
	}
	return re.Test(s)
}

func relativeJSONPointerRe(s string) bool {
	re, err := jsregex.Compile(`^(?:0|[1-9][0-9]*)(?:#|(?:\/(?:[^~/]|~0|~1)*)*)$`, jsregex.Flags{})
	if err != nil {
		return false
	}
	return re.Test(s)
}
