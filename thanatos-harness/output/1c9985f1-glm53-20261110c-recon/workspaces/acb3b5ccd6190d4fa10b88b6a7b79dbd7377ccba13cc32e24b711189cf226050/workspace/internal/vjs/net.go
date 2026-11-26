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
	"github.com/validatorjs/validator/internal/jsnum"
	"github.com/validatorjs/validator/internal/jsregexp"
	"github.com/validatorjs/validator/internal/jsstr"
	"github.com/validatorjs/validator/internal/jsvalue"
)

// The IP address patterns, built from the library's own segments.
const ipv4SegmentFormat = `(?:[0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5])`

var (
	reIPv4 = mustRegexp(`^(`+ipv4SegmentFormat+`[.]){3}`+ipv4SegmentFormat+`$`, "")
	// The IPv6 pattern is the library's own assembly of the segments.
	reIPv6 = mustRegexp(`^((?:`+ipv6SegmentFormat+`:){7}(?:`+ipv6SegmentFormat+`|:)|(?:`+ipv6SegmentFormat+`:){6}(?:(`+ipv4SegmentFormat+`[.]){3}`+ipv4SegmentFormat+`|:`+ipv6SegmentFormat+`|:)|(?:`+ipv6SegmentFormat+`:){5}(?::(`+ipv4SegmentFormat+`[.]){3}`+ipv4SegmentFormat+`|(:`+ipv6SegmentFormat+`){1,2}|:)|(?:`+ipv6SegmentFormat+`:){4}((:`+ipv6SegmentFormat+`){0,1}:(`+ipv4SegmentFormat+`[.]){3}`+ipv4SegmentFormat+`|(:`+ipv6SegmentFormat+`){1,3}|:)|(?:`+ipv6SegmentFormat+`:){3}((:`+ipv6SegmentFormat+`){0,2}:(`+ipv4SegmentFormat+`[.]){3}`+ipv4SegmentFormat+`|(:`+ipv6SegmentFormat+`){1,4}|:)|(?:`+ipv6SegmentFormat+`:){2}((:`+ipv6SegmentFormat+`){0,3}:(`+ipv4SegmentFormat+`[.]){3}`+ipv4SegmentFormat+`|(:`+ipv6SegmentFormat+`){1,5}|:)|(?:`+ipv6SegmentFormat+`:){1}((:`+ipv6SegmentFormat+`){0,4}:(`+ipv4SegmentFormat+`[.]){3}`+ipv4SegmentFormat+`|(:`+ipv6SegmentFormat+`){1,6}|:)|(?::((?::`+ipv6SegmentFormat+`){0,5}:(`+ipv4SegmentFormat+`[.]){3}`+ipv4SegmentFormat+`|(?::`+ipv6SegmentFormat+`){1,7}|:)))(%[0-9a-zA-Z.]{1,})?$`, "")

	reSubnetMaybe = mustRegexp(`^\d{1,3}$`, "")
)

const ipv6SegmentFormat = `(?:[0-9a-fA-F]{1,4})`

// isIP reports whether the string is an IP address of the given version.
func isIP(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isIP")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := arg(args, 1)
	if o.Kind == jsvalue.Undefined {
		o = jsvalue.ObjectValue(jsvalue.NewObject())
	}
	var versionV jsvalue.Value
	switch o.Kind {
	case jsvalue.PlainObject:
		versionV, _ = o.Obj.GetStr("version")
	case jsvalue.Null:
		return jsvalue.Value{}, readPropertyError(o, "version")
	default:
		versionV = o
	}
	version := ""
	if !versionV.IsNullOrUndefined() {
		version = jsvalue.ToString(jsStringOf(versionV))
	}
	if version == "" {
		v4, t2 := isIP([]jsvalue.Value{jsvalue.StringValue(units), jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"version": jsvalue.NumberValue(4)}))})
		if t2 != nil {
			return jsvalue.Value{}, t2
		}
		if v4.Kind == jsvalue.Boolean && v4.Bool {
			return jsvalue.True, nil
		}
		return isIP([]jsvalue.Value{jsvalue.StringValue(units), jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"version": jsvalue.NumberValue(6)}))})
	}
	if version == "4" {
		return jsvalue.BoolValue(reIPv4.Test(units)), nil
	}
	if version == "6" {
		return jsvalue.BoolValue(reIPv6.Test(units)), nil
	}
	return jsvalue.False, nil
}

// isIPRange reports whether the string is an IP address with a subnet mask.
func isIPRange(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isIPRange")
	if t != nil {
		return jsvalue.Value{}, t
	}
	versionV := arg(args, 1)
	if versionV.Kind == jsvalue.Undefined {
		versionV = jsvalue.StringValueStr("")
	}
	version := jsvalue.ToString(jsStringOf(versionV))
	parts := jsstr.SplitStr(units, jsvalue.ToUnits("/"), 0)
	if len(parts) != 2 {
		return jsvalue.False, nil
	}
	if !reSubnetMaybe.Test(parts[1]) {
		return jsvalue.False, nil
	}
	if len(parts[1]) > 1 && parts[1][0] == '0' {
		return jsvalue.False, nil
	}
	ipArg := []jsvalue.Value{jsvalue.StringValue(parts[0])}
	switch versionV.Kind {
	case jsvalue.Null, jsvalue.Undefined:
		ipArg = append(ipArg, jsvalue.UndefinedValue)
	default:
		ipArg = append(ipArg, versionV)
	}
	valid, t2 := isIP(ipArg)
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	if valid.Kind != jsvalue.Boolean || !valid.Bool {
		return jsvalue.False, nil
	}
	var expected float64
	switch version {
	case "4":
		expected = 32
	case "6":
		expected = 128
	default:
		v6, t3 := isIP([]jsvalue.Value{jsvalue.StringValue(parts[0]), jsvalue.StringValueStr("6")})
		if t3 != nil {
			return jsvalue.Value{}, t3
		}
		if v6.Kind == jsvalue.Boolean && v6.Bool {
			expected = 128
		} else {
			expected = 32
		}
	}
	maskV := jsvalue.StringValue(parts[1])
	return jsvalue.BoolValue(jsCompare(maskV, jsvalue.NumberValue(expected), "<=") &&
		jsCompare(maskV, jsvalue.NumberValue(0), ">=")), nil
}

var (
	reMAC48             = mustRegexp(`^(?:[0-9a-fA-F]{2}([-:\s]))([0-9a-fA-F]{2}\1){4}([0-9a-fA-F]{2})$`, "")
	reMAC48NoSeparators = mustRegexp(`^([0-9a-fA-F]){12}$`, "")
	reMAC48WithDots     = mustRegexp(`^([0-9a-fA-F]{4}\.){2}([0-9a-fA-F]{4})$`, "")
	reMAC64             = mustRegexp(`^(?:[0-9a-fA-F]{2}([-:\s]))([0-9a-fA-F]{2}\1){6}([0-9a-fA-F]{2})$`, "")
	reMAC64NoSeparators = mustRegexp(`^([0-9a-fA-F]){16}$`, "")
	reMAC64WithDots     = mustRegexp(`^([0-9a-fA-F]{4}\.){3}([0-9a-fA-F]{4})$`, "")
)

// isMACAddress reports whether the string is a MAC address of the given
// size.
func isMACAddress(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isMACAddress")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := arg(args, 1)
	if o.Kind == jsvalue.PlainObject {
		obj := o.Obj
		eui := ""
		if v, ok := obj.GetStr("eui"); ok && !v.IsNullOrUndefined() {
			eui = jsvalue.ToString(jsvalue.ValueToString(v))
			obj.SetStr("eui", jsvalue.StringValueStr(eui))
		}
		noSeparators := false
		if v, ok := obj.GetStr("no_colons"); ok && truthy(v) {
			noSeparators = true
		}
		if v, ok := obj.GetStr("no_separators"); ok && truthy(v) {
			noSeparators = true
		}
		if noSeparators {
			switch eui {
			case "48":
				return jsvalue.BoolValue(reMAC48NoSeparators.Test(units)), nil
			case "64":
				return jsvalue.BoolValue(reMAC64NoSeparators.Test(units)), nil
			}
			return jsvalue.BoolValue(reMAC48NoSeparators.Test(units) || reMAC64NoSeparators.Test(units)), nil
		}
		switch eui {
		case "48":
			return jsvalue.BoolValue(reMAC48.Test(units) || reMAC48WithDots.Test(units)), nil
		case "64":
			return jsvalue.BoolValue(reMAC64.Test(units) || reMAC64WithDots.Test(units)), nil
		}
		a, _ := isMACAddress([]jsvalue.Value{arg(args, 0), jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"eui": jsvalue.StringValueStr("48")}))})
		if a.Kind == jsvalue.Boolean && a.Bool {
			return jsvalue.True, nil
		}
		return isMACAddress([]jsvalue.Value{arg(args, 0), jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"eui": jsvalue.StringValueStr("64")}))})
	}
	// Without options the library recurses with both sizes.
	a, _ := isMACAddress([]jsvalue.Value{arg(args, 0), jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"eui": jsvalue.StringValueStr("48")}))})
	if a.Kind == jsvalue.Boolean && a.Bool {
		return jsvalue.True, nil
	}
	return isMACAddress([]jsvalue.Value{arg(args, 0), jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"eui": jsvalue.StringValueStr("64")}))})
}

var reBIC = mustRegexp(`^[A-Za-z]{6}[A-Za-z0-9]{2}([A-Za-z0-9]{3})?$`, "")

// isBIC reports whether the string is a business identifier code.
func isBIC(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isBIC")
	if t != nil {
		return jsvalue.Value{}, t
	}
	countryCode := jsstr.ToUpper(jsstr.Slice(units, 4, 6))
	if !iso31661Alpha2Set[jsvalue.ToString(countryCode)] && jsvalue.ToString(countryCode) != "XK" {
		return jsvalue.False, nil
	}
	return jsvalue.BoolValue(reBIC.Test(units)), nil
}

var reAbaRouting = mustRegexp(`^(?!(1[3-9])|(20)|(3[3-9])|(4[0-9])|(5[0-9])|(60)|(7[3-9])|(8[1-9])|(9[0-2])|(9[3-9]))[0-9]{9}$`, "")

// isAbaRouting reports whether the string is a routing number with a valid
// checksum.
func isAbaRouting(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isAbaRouting")
	if t != nil {
		return jsvalue.Value{}, t
	}
	if !reAbaRouting.Test(units) {
		return jsvalue.False, nil
	}
	checkSum := 0.0
	for i := 0; i < len(units); i++ {
		digit := jsnum.ToNumber(units[i : i+1])
		if i%3 == 0 {
			checkSum += digit * 3
		} else if i%3 == 1 {
			checkSum += digit * 7
		} else {
			checkSum += digit
		}
	}
	return jsvalue.BoolValue(jsRemainder(checkSum, 10) == 0), nil
}

var (
	reBase32          = mustRegexp(`^[A-Z2-7]+=*$`, "")
	reCrockfordBase32 = mustRegexp(`^[A-HJKMNP-TV-Z0-9]+$`, "")
	reBase58          = mustRegexp(`^[A-HJ-NP-Za-km-z1-9]*$`, "")
)

// isBase32 reports whether the string is base 32 encoded.
func isBase32(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isBase32")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := merge(arg(args, 1), map[string]jsvalue.Value{"crockford": jsvalue.False})
	if optBool(o, "crockford") {
		return jsvalue.BoolValue(reCrockfordBase32.Test(units)), nil
	}
	return jsvalue.BoolValue(len(units)%8 == 0 && reBase32.Test(units)), nil
}

// isBase58 reports whether the string is base 58 encoded.
func isBase58(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isBase58")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reBase58.Test(units)), nil
}

var (
	reBase64WithPadding       = mustRegexp(`^[A-Za-z0-9+/]+={0,2}$`, "")
	reBase64WithoutPadding    = mustRegexp(`^[A-Za-z0-9+/]+$`, "")
	reBase64URLWithPadding    = mustRegexp(`^[A-Za-z0-9_-]+={0,2}$`, "")
	reBase64URLWithoutPadding = mustRegexp(`^[A-Za-z0-9_-]+$`, "")
)

// isBase64 reports whether the string is base 64 encoded, with the padding
// and URL safety options the library offers.
func isBase64(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isBase64")
	if t != nil {
		return jsvalue.Value{}, t
	}
	urlSafe := false
	if o := arg(args, 1); o.Kind == jsvalue.PlainObject {
		if v, ok := o.Obj.GetStr("urlSafe"); ok {
			urlSafe = truthy(v)
		}
	}
	padding := !urlSafe
	if o := arg(args, 1); o.Kind == jsvalue.PlainObject {
		if v, ok := o.Obj.GetStr("padding"); ok {
			padding = truthy(v)
		}
	}
	if len(units) == 0 {
		return jsvalue.True, nil
	}
	if padding && len(units)%4 != 0 {
		return jsvalue.False, nil
	}
	var re *jsregexp.RegExp
	switch {
	case urlSafe && padding:
		re = reBase64URLWithPadding
	case urlSafe:
		re = reBase64URLWithoutPadding
	case padding:
		re = reBase64WithPadding
	default:
		re = reBase64WithoutPadding
	}
	return jsvalue.BoolValue((!padding || len(units)%4 == 0) && re.Test(units)), nil
}

var (
	reValidMediaType = mustRegexp(`^[a-z]+\/[a-z0-9\-\+\._]+$`, "i")
	reValidAttribute = mustRegexp(`^[a-z\-]+=[a-z0-9\-]+$`, "i")
	reValidData      = mustRegexp(`^[a-z0-9!\$&'\(\)\*\+,;=\-\._~:@\/\?%\s]*$`, "i")
	reMimeTypeSimple = mustRegexp(`^(application|audio|font|image|message|model|multipart|text|video)\/[a-zA-Z0-9\.\-\+_]{1,100}$`, "i")
	reMimeTypeText   = mustRegexp(`^text\/[a-zA-Z0-9\.\-\+]{1,100};\s?charset=("[a-zA-Z0-9\.\-\+\s]{0,70}"|[a-zA-Z0-9\.\-\+]{0,70})(\s?\([a-zA-Z0-9\.\-\+\s]{1,20}\))?$`, "i")
	reMimeTypeMulti  = mustRegexp(`^multipart\/[a-zA-Z0-9\.\-\+]{1,100}(;\s?(boundary|charset)=("[a-zA-Z0-9\.\-\+\s]{0,70}"|[a-zA-Z0-9\.\-\+]{0,70})(\s?\([a-zA-Z0-9\.\-\+\s]{1,20}\))?){0,2}$`, "i")
)

// isDataURI reports whether the string is a data URI.
func isDataURI(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isDataURI")
	if t != nil {
		return jsvalue.Value{}, t
	}
	data := jsstr.SplitStr(units, jsvalue.ToUnits(","), 0)
	if len(data) < 2 {
		return jsvalue.False, nil
	}
	attributes := jsstr.SplitStr(jsstr.Trim(data[0]), jsvalue.ToUnits(";"), 0)
	schemeAndMediaType := attributes[0]
	if !jsstr.StartsWith(schemeAndMediaType, jsvalue.ToUnits("data:")) {
		return jsvalue.False, nil
	}
	mediaType := jsstr.Slice(schemeAndMediaType, 5, len(schemeAndMediaType))
	if len(mediaType) != 0 && !reValidMediaType.Test(mediaType) {
		return jsvalue.False, nil
	}
	rest := attributes[1:]
	for i, a := range rest {
		isLastBase64 := i == len(rest)-1 && jsstr.Equal(jsstr.ToLower(a), jsvalue.ToUnits("base64"))
		if !isLastBase64 && !reValidAttribute.Test(a) {
			return jsvalue.False, nil
		}
	}
	for _, d := range data[1:] {
		if !reValidData.Test(d) {
			return jsvalue.False, nil
		}
	}
	return jsvalue.True, nil
}

// isMimeType reports whether the string is a media type.
func isMimeType(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isMimeType")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reMimeTypeSimple.Test(units) || reMimeTypeText.Test(units) || reMimeTypeMulti.Test(units)), nil
}

var (
	reLat     = mustRegexp(`^\(?[+-]?(90(\.0+)?|[1-8]?\d(\.\d+)?)$`, "")
	reLong    = mustRegexp(`^\s?[+-]?(180(\.0+)?|1[0-7]\d(\.\d+)?|\d{1,2}(\.\d+)?)\)?$`, "")
	reLatDMS  = mustRegexp(`^(([1-8]?\d)\D+([1-5]?\d|60)\D+([1-5]?\d|60)(\.\d+)?|90\D+0\D+0)\D+[NSns]?$`, "i")
	reLongDMS = mustRegexp(`^\s*([1-7]?\d{1,2}\D+([1-5]?\d|60)\D+([1-5]?\d|60)(\.\d+)?|180\D+0\D+0)\D+[EWew]?$`, "i")
)

// isLatLong reports whether the string is a coordinate pair.
func isLatLong(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isLatLong")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := merge(arg(args, 1), map[string]jsvalue.Value{"checkDMS": jsvalue.False})
	if !jsstr.Includes(units, jsvalue.ToUnits(",")) {
		return jsvalue.False, nil
	}
	pair := jsstr.SplitStr(units, jsvalue.ToUnits(","), 0)
	if (jsstr.StartsWith(pair[0], jsvalue.ToUnits("(")) && !jsstr.EndsWith(pair[1], jsvalue.ToUnits(")"))) ||
		(jsstr.EndsWith(pair[1], jsvalue.ToUnits(")")) && !jsstr.StartsWith(pair[0], jsvalue.ToUnits("("))) {
		return jsvalue.False, nil
	}
	if optBool(o, "checkDMS") {
		return jsvalue.BoolValue(reLatDMS.Test(pair[0]) && reLongDMS.Test(pair[1])), nil
	}
	return jsvalue.BoolValue(reLat.Test(pair[0]) && reLong.Test(pair[1])), nil
}

// The ISO 3166-1 alpha 2 country codes, as the library's own set holds them.
