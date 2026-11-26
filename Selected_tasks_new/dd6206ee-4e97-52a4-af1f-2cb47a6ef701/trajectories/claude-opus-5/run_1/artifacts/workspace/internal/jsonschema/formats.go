package jsonschema

import (
	"regexp"
	"strconv"
	"strings"
)

// formats holds the format checkers of the schema validator. Unknown formats are ignored,
// as they are when format definitions are missing.
var formats = map[string]func(string) bool{
	"date":                      isDate,
	"time":                      isTime,
	"date-time":                 isDateTime,
	"duration":                  isDuration,
	"uri":                       isURI,
	"uri-reference":             isURIReference,
	"uri-template":              matcher(`^([^\x00-\x20"'<>%\\^` + "`" + `{|}]|%[0-9a-f]{2}|\{[+#./;?&=,!@|]?((\w|%[0-9a-f]{2})(\.?(\w|%[0-9a-f]{2}))*(:[1-9]\d{0,3}|\*)?)(,((\w|%[0-9a-f]{2})(\.?(\w|%[0-9a-f]{2}))*(:[1-9]\d{0,3}|\*)?))*\})*$`),
	"email":                     matcher(`^[a-zA-Z0-9.!#$%&'*+\-/=?^_` + "`" + `{|}~]+@[a-zA-Z0-9](?:[a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?)*$`),
	"hostname":                  matcher(`^(?i:[a-z0-9](?:[a-z0-9\-]{0,61}[a-z0-9])?)(?:\.(?i:[a-z0-9](?:[a-z0-9\-]{0,61}[a-z0-9])?))*$`),
	"ipv4":                      isIPv4,
	"ipv6":                      isIPv6,
	"regex":                     isRegex,
	"uuid":                      matcher(`^(?i:urn:uuid:)?[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`),
	"json-pointer":              matcher(`^(?:\/(?:[^~/]|~0|~1)*)*$`),
	"relative-json-pointer":     matcher(`^(?:0|[1-9][0-9]*)(?:#|(?:\/(?:[^~/]|~0|~1)*)*)$`),
	"byte":                      isBase64,
	"password":                  always,
	"binary":                    always,
	"int32":                     isInt32,
	"int64":                     isInt64,
	"float":                     always,
	"double":                    always,
	"iri":                       isURI,
	"iri-reference":             isURIReference,
	"idn-email":                 matcher(`^[^@\s]+@[^@\s]+\.[^@\s]+$`),
	"idn-hostname":              matcher(`^[^\s.]+(\.[^\s.]+)*$`),
	"json-pointer-uri-fragment": matcher(`^#(?:\/(?:[a-z0-9_\-.!$&'()*+,;:=@]|%[0-9a-f]{2}|~0|~1)*)*$`),
}

func always(string) bool { return true }

func matcher(pattern string) func(string) bool {
	re := regexp.MustCompile(pattern)
	return re.MatchString
}

var (
	datePattern     = regexp.MustCompile(`^(\d\d\d\d)-(\d\d)-(\d\d)$`)
	timePattern     = regexp.MustCompile(`^(\d\d):(\d\d):(\d\d)(\.\d+)?(z|Z|[+-]\d\d(?::?\d\d)?)?$`)
	dateTimeSplit   = regexp.MustCompile(`[tT\s]`)
	daysInMonth     = []int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	ipv4Pattern     = regexp.MustCompile(`^(?:(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)\.){3}(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)$`)
	ipv6Pattern     = regexp.MustCompile(`^((([0-9a-fA-F]{1,4}:){7}([0-9a-fA-F]{1,4}|:))|(([0-9a-fA-F]{1,4}:){6}(:[0-9a-fA-F]{1,4}|((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})|:))|(([0-9a-fA-F]{1,4}:){5}(((:[0-9a-fA-F]{1,4}){1,2})|:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})|:))|(([0-9a-fA-F]{1,4}:){4}(((:[0-9a-fA-F]{1,4}){1,3})|((:[0-9a-fA-F]{1,4})?:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9a-fA-F]{1,4}:){3}(((:[0-9a-fA-F]{1,4}){1,4})|((:[0-9a-fA-F]{1,4}){0,2}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9a-fA-F]{1,4}:){2}(((:[0-9a-fA-F]{1,4}){1,5})|((:[0-9a-fA-F]{1,4}){0,3}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9a-fA-F]{1,4}:){1}(((:[0-9a-fA-F]{1,4}){1,6})|((:[0-9a-fA-F]{1,4}){0,4}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(:(((:[0-9a-fA-F]{1,4}){1,7})|((:[0-9a-fA-F]{1,4}){0,5}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:)))(%.+)?$`)
	uriPattern      = regexp.MustCompile(`^(?i:[a-z][a-z0-9+\-.]*:)(?://[^\s/?#]*)?[^\s?#]*(\?[^\s#]*)?(#\S*)?$`)
	uriRefPattern   = regexp.MustCompile(`^(?i:[a-z][a-z0-9+\-.]*:)?(?://[^\s/?#]*)?[^\s?#]*(\?[^\s#]*)?(#\S*)?$`)
	base64Pattern   = regexp.MustCompile(`^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$`)
	int32Pattern    = regexp.MustCompile(`^-?\d+$`)
	leapYearDivisor = 4
)

var (
	durationDate = regexp.MustCompile(`^P((\d+Y)?(\d+M)?(\d+D)?(T(\d+H)?(\d+M)?(\d+S)?)?|(\d+W)?)$`)
	durationTime = regexp.MustCompile(`T\d`)
)

// isDuration accepts an ISO 8601 duration with at least one component.
func isDuration(value string) bool {
	if value == "P" || !durationDate.MatchString(value) {
		return false
	}
	if strings.Contains(value, "T") && !durationTime.MatchString(value) {
		return false
	}
	return true
}

func isDate(value string) bool {
	m := datePattern.FindStringSubmatch(value)
	if m == nil {
		return false
	}
	year, _ := strconv.Atoi(m[1])
	month, _ := strconv.Atoi(m[2])
	day, _ := strconv.Atoi(m[3])
	if month < 1 || month > 12 {
		return false
	}
	limit := daysInMonth[month]
	if month == 2 && isLeapYear(year) {
		limit = 29
	}
	return day >= 1 && day <= limit
}

func isLeapYear(year int) bool {
	return year%leapYearDivisor == 0 && (year%100 != 0 || year%400 == 0)
}

func isTime(value string) bool {
	m := timePattern.FindStringSubmatch(value)
	if m == nil {
		return false
	}
	hour, _ := strconv.Atoi(m[1])
	minute, _ := strconv.Atoi(m[2])
	second, _ := strconv.Atoi(m[3])
	return (hour <= 23 && minute <= 59 && second <= 59) || (hour == 23 && minute == 59 && second == 60)
}

func isDateTime(value string) bool {
	parts := dateTimeSplit.Split(value, 2)
	if len(parts) != 2 {
		return false
	}
	return isDate(parts[0]) && isTime(parts[1])
}

func isIPv4(value string) bool { return ipv4Pattern.MatchString(value) }

func isIPv6(value string) bool { return ipv6Pattern.MatchString(value) }

func isURI(value string) bool { return uriPattern.MatchString(value) }

func isURIReference(value string) bool { return uriRefPattern.MatchString(value) }

func isRegex(value string) bool {
	_, err := regexp.Compile(value)
	return err == nil
}

func isBase64(value string) bool {
	return len(value)%4 == 0 && base64Pattern.MatchString(value)
}

func isInt32(value string) bool {
	if !int32Pattern.MatchString(strings.TrimSpace(value)) {
		return false
	}
	n, err := strconv.ParseInt(strings.TrimSpace(value), 10, 32)
	return err == nil && n >= -2147483648 && n <= 2147483647
}

func isInt64(value string) bool {
	_, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	return err == nil
}
