package jsonata

import (
	"math"
	"strconv"
	"strings"
)

// This file implements the date and time functions that the expression
// language exposes, which share the picture analysis in datetime.go.

// fnFormatInteger implements $formatInteger.
func fnFormatInteger(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	picture, _ := args[1].(string)
	return formatInteger(args[0].(float64), picture)
}

// fnParseInteger implements $parseInteger.
func fnParseInteger(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	picture, _ := args[1].(string)
	return parseIntegerPicture(args[0].(string), picture)
}

// fnToMillis implements $toMillis.
func fnToMillis(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	timestamp, _ := args[0].(string)
	if len(args) < 2 || args[1] == nil {
		if !iso8601regex.MatchString(timestamp) {
			return nil, newError("D3110").withValue(timestamp)
		}
		return float64(jsDateParse(timestamp)), nil
	}
	return parseDateTimePicture(timestamp, args[1].(string), focus.Timestamp())
}

// fnFromMillis implements $fromMillis.
func fnFromMillis(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	var picture, timezone Value
	if len(args) > 1 {
		picture = args[1]
	}
	if len(args) > 2 {
		timezone = args[2]
	}
	pictureStr, _ := picture.(string)
	return formatDateTime(args[0].(float64), pictureStr, timezone)
}

// fnNow implements $now.
func fnNow(focus *Focus, args []Value) (Value, *Error) {
	var picture, timezone Value
	if len(args) > 0 {
		picture = args[0]
	}
	if len(args) > 1 {
		timezone = args[1]
	}
	pictureStr, _ := picture.(string)
	return formatDateTime(float64(focus.Timestamp()), pictureStr, timezone)
}

// fnMillis implements $millis.
func fnMillis(focus *Focus, args []Value) (Value, *Error) {
	return float64(focus.Timestamp()), nil
}

// jsDateParse parses an ISO 8601 timestamp the way JavaScript's Date.parse
// does for the forms that the language accepts.
func jsDateParse(timestamp string) int64 {
	captures := iso8601regex.FindStringSubmatch(timestamp)
	if captures == nil {
		return int64(math.NaN())
	}
	year, _ := strconv.Atoi(timestamp[:4])
	month, day, hour, minute, second, millis := 1, 1, 0, 0, 0, 0
	if captures[1] != "" {
		month, _ = strconv.Atoi(captures[1][1:])
	}
	if captures[2] != "" {
		day, _ = strconv.Atoi(captures[2][1:])
	}
	if captures[3] != "" {
		timePart := captures[3][1:]
		hour, _ = strconv.Atoi(timePart[0:2])
		minute, _ = strconv.Atoi(timePart[3:5])
		second, _ = strconv.Atoi(timePart[6:8])
	}
	if captures[4] != "" {
		millis = parseFraction(captures[4][1:])
	}
	offset := 0
	if tz := captures[5]; tz != "" {
		if tz != "Z" {
			negative := tz[0] == '-'
			rest := strings.Replace(tz[1:], ":", "", 1)
			oh, _ := strconv.Atoi(rest[:2])
			om := 0
			if len(rest) > 2 {
				om, _ = strconv.Atoi(rest[2:])
			}
			offset = oh*60 + om
			if negative {
				offset = -offset
			}
		}
	}
	result := dateUTC(year, month-1, day, hour, minute, second, millis)
	return result - int64(offset)*60*1000
}

// parseFraction converts the fractional part of a timestamp into milliseconds.
func parseFraction(fraction string) int {
	for len(fraction) < 3 {
		fraction += "0"
	}
	millis, _ := strconv.Atoi(fraction[:3])
	return millis
}
