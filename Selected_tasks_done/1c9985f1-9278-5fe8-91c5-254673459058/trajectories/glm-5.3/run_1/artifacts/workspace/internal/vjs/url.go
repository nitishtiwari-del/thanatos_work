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
	"github.com/validatorjs/validator/internal/jsregexp"
	"github.com/validatorjs/validator/internal/jsstr"
	"github.com/validatorjs/validator/internal/jsvalue"
)

var fqdnDefaults = map[string]jsvalue.Value{
	"require_tld":        jsvalue.True,
	"allow_underscores":  jsvalue.False,
	"allow_trailing_dot": jsvalue.False,
	"allow_numeric_tld":  jsvalue.False,
	"allow_wildcard":     jsvalue.False,
	"ignore_max_length":  jsvalue.False,
}

// isFQDN reports whether the string is a fully qualified domain name.
func isFQDN(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isFQDN")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := merge(arg(args, 1), fqdnDefaults)
	if truthy(opt(o, "allow_trailing_dot")) && len(units) > 0 && units[len(units)-1] == '.' {
		units = units[:len(units)-1]
	}
	if strictEquals(opt(o, "allow_wildcard"), jsvalue.True) {
		if jsstr.StartsWith(units, jsvalue.ToUnits("*.")) {
			units = jsstr.Slice(units, 2, len(units))
		}
	}
	parts := jsstr.SplitStr(units, jsvalue.ToUnits("."), 0)
	tld := parts[len(parts)-1]
	requireTld := truthy(opt(o, "require_tld"))
	allowNumericTld := truthy(opt(o, "allow_numeric_tld"))
	if requireTld {
		if len(parts) < 2 {
			return jsvalue.False, nil
		}
		if !allowNumericTld && !reFqdnTld.Test(tld) {
			return jsvalue.False, nil
		}
		if reAnySpace.Test(tld) {
			return jsvalue.False, nil
		}
	}
	if !allowNumericTld && reAllDigits.Test(tld) {
		return jsvalue.False, nil
	}
	ignoreMaxLength := truthy(opt(o, "ignore_max_length"))
	allowUnderscores := truthy(opt(o, "allow_underscores"))
	for _, part := range parts {
		if len(part) > 63 && !ignoreMaxLength {
			return jsvalue.False, nil
		}
		if !reFqdnPart.Test(part) {
			return jsvalue.False, nil
		}
		if reFullWidthChars.Test(part) {
			return jsvalue.False, nil
		}
		if reLeadingTrailingHyphen.Test(part) {
			return jsvalue.False, nil
		}
		if !allowUnderscores && reUnderscore.Test(part) {
			return jsvalue.False, nil
		}
	}
	return jsvalue.True, nil
}

var (
	reFqdnTld               = mustRegexp(`^([a-z\u00A1-\u00A8\u00AA-\uD7FF\uF900-\uFDCF\uFDF0-\uFFEF]{2,}|xn[a-z0-9-]{2,})$`, "i")
	reAnySpace              = mustRegexp(`\s`, "")
	reAllDigits             = mustRegexp(`^\d+$`, "")
	reFqdnPart              = mustRegexp(`^[a-z_\u00a1-\uffff0-9-]+$`, "i")
	reFullWidthChars        = mustRegexp(`[\uff01-\uff5e]`, "")
	reLeadingTrailingHyphen = mustRegexp(`^-|-$`, "")
	reUnderscore            = mustRegexp(`_`, "")
)

var emailDefaults = map[string]jsvalue.Value{
	"allow_display_name":    jsvalue.False,
	"allow_underscores":     jsvalue.False,
	"require_display_name":  jsvalue.False,
	"allow_utf8_local_part": jsvalue.True,
	"require_tld":           jsvalue.True,
	"blacklisted_chars":     jsvalue.StringValueStr(""),
	"ignore_max_length":     jsvalue.False,
	"host_blacklist":        jsvalue.ArrayValue(nil),
	"host_whitelist":        jsvalue.ArrayValue(nil),
}

// isEmail reports whether the string is an email address, with the display
// name, domain and character rules the options give.
func isEmail(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isEmail")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := merge(arg(args, 1), emailDefaults)
	requireDisplayName := truthy(opt(o, "require_display_name"))
	allowDisplayName := truthy(opt(o, "allow_display_name"))
	if requireDisplayName || allowDisplayName {
		m := reSplitNameAddress.Exec(units)
		if m != nil {
			displayName := capture(units, m, 1)
			replaced := replaceFirst(units, displayName, nil)
			units = reAngleBrackets.Replace(replaced, nil)
			if jsstr.EndsWith(displayName, jsvalue.ToUnits(" ")) {
				displayName = jsstr.Slice(displayName, 0, len(displayName)-1)
			}
			if !validateDisplayName(displayName) {
				return jsvalue.False, nil
			}
		} else if requireDisplayName {
			return jsvalue.False, nil
		}
	}
	ignoreMaxLength := truthy(opt(o, "ignore_max_length"))
	if !ignoreMaxLength && len(units) > 254 {
		return jsvalue.False, nil
	}
	parts := jsstr.SplitStr(units, jsvalue.ToUnits("@"), 0)
	domain := parts[len(parts)-1]
	parts = parts[:len(parts)-1]
	lowerDomain := jsstr.ToLower(domain)
	if n := listLength(opt(o, "host_blacklist")); n > 0 && checkHostValue(lowerDomain, opt(o, "host_blacklist")) {
		return jsvalue.False, nil
	}
	if n := listLength(opt(o, "host_whitelist")); n > 0 && !checkHostValue(lowerDomain, opt(o, "host_whitelist")) {
		return jsvalue.False, nil
	}
	user := jsstr.Join(parts, jsvalue.ToUnits("@"))
	if truthy(opt(o, "domain_specific_validation")) &&
		(jsstr.Equal(lowerDomain, jsvalue.ToUnits("gmail.com")) || jsstr.Equal(lowerDomain, jsvalue.ToUnits("googlemail.com"))) {
		user = jsstr.ToLower(user)
		username := jsstr.SplitStr(user, jsvalue.ToUnits("+"), 0)[0]
		v, t2 := isByteLength([]jsvalue.Value{jsvalue.StringValue(reDots.Replace(username, nil)), gmailBounds})
		if t2 != nil {
			return jsvalue.Value{}, t2
		}
		if v.Kind != jsvalue.Boolean || !v.Bool {
			return jsvalue.False, nil
		}
		userParts := jsstr.SplitStr(username, jsvalue.ToUnits("."), 0)
		for _, p := range userParts {
			if !reGmailUserPart.Test(p) {
				return jsvalue.False, nil
			}
		}
	}
	if opt(o, "ignore_max_length").Kind == jsvalue.Boolean && !opt(o, "ignore_max_length").Bool {
		v, t2 := isByteLength([]jsvalue.Value{jsvalue.StringValue(user), userBounds})
		if t2 != nil {
			return jsvalue.Value{}, t2
		}
		if v.Kind != jsvalue.Boolean || !v.Bool {
			return jsvalue.False, nil
		}
		v2, t3 := isByteLength([]jsvalue.Value{jsvalue.StringValue(domain), domainBounds})
		if t3 != nil {
			return jsvalue.Value{}, t3
		}
		if v2.Kind != jsvalue.Boolean || !v2.Bool {
			return jsvalue.False, nil
		}
	}
	fqdnOptions := jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{
		"require_tld":       opt(o, "require_tld"),
		"ignore_max_length": opt(o, "ignore_max_length"),
		"allow_underscores": opt(o, "allow_underscores"),
	}))
	v, t2 := isFQDN([]jsvalue.Value{jsvalue.StringValue(domain), fqdnOptions})
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	if v.Kind != jsvalue.Boolean || !v.Bool {
		if !truthy(opt(o, "allow_ip_domain")) {
			return jsvalue.False, nil
		}
		ipV, t3 := isIP([]jsvalue.Value{jsvalue.StringValue(domain)})
		if t3 != nil {
			return jsvalue.Value{}, t3
		}
		if ipV.Kind != jsvalue.Boolean || !ipV.Bool {
			if !jsstr.StartsWith(domain, jsvalue.ToUnits("[")) || !jsstr.EndsWith(domain, jsvalue.ToUnits("]")) {
				return jsvalue.False, nil
			}
			noBracket := jsstr.Slice(domain, 1, len(domain)-1)
			if len(noBracket) == 0 {
				return jsvalue.False, nil
			}
			ipv6V, t4 := isIP([]jsvalue.Value{jsvalue.StringValue(noBracket)})
			if t4 != nil {
				return jsvalue.Value{}, t4
			}
			if ipv6V.Kind != jsvalue.Boolean || !ipv6V.Bool {
				return jsvalue.False, nil
			}
		}
	}
	if blacklisted := opt(o, "blacklisted_chars"); truthy(blacklisted) {
		p, err := jsregexp.New(rawClassPattern(jsStringOf(blacklisted)), "g")
		if err != nil {
			return jsvalue.Value{}, thrownFromRegexpError(err)
		}
		if jsstr.SearchRegExp(user, p) != -1 {
			return jsvalue.False, nil
		}
	}
	if len(user) > 0 && user[0] == '"' && user[len(user)-1] == '"' {
		quoted := jsstr.Slice(user, 1, len(user)-1)
		if truthy(opt(o, "allow_utf8_local_part")) {
			return jsvalue.BoolValue(reQuotedEmailUserUtf8.Test(quoted)), nil
		}
		return jsvalue.BoolValue(reQuotedEmailUser.Test(quoted)), nil
	}
	pattern := reEmailUserPart
	if truthy(opt(o, "allow_utf8_local_part")) {
		pattern = reEmailUserUtf8Part
	}
	userParts := jsstr.SplitStr(user, jsvalue.ToUnits("."), 0)
	for _, p := range userParts {
		if !pattern.Test(p) {
			return jsvalue.False, nil
		}
	}
	return jsvalue.True, nil
}

// gmailBounds is the length range the gmail username check uses.
var gmailBounds = jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{
	"min": jsvalue.NumberValue(6),
	"max": jsvalue.NumberValue(30),
}))

var userBounds = jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"max": jsvalue.NumberValue(64)}))
var domainBounds = jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"max": jsvalue.NumberValue(254)}))

// rawClassPattern builds the library's "[chars]+" pattern from the characters
// as they come.
func rawClassPattern(chars []uint16) []uint16 {
	out := []uint16{'['}
	out = append(out, chars...)
	return append(out, ']', '+')
}

// replaceFirst replaces the first occurrence of a search string, as the
// library's own replace with a string pattern does.
func replaceFirst(units, search, replacement []uint16) []uint16 {
	i := jsstr.IndexOf(units, search, 0)
	if i == -1 {
		return units
	}
	out := make([]uint16, 0, len(units)-len(search)+len(replacement))
	out = append(out, units[:i]...)
	out = append(out, replacement...)
	out = append(out, units[i+len(search):]...)
	return out
}

// listLength reads the length of a list option the way the language reads it,
// taking the not-a-number value for anything else.
func listLength(v jsvalue.Value) float64 {
	if v.Kind == jsvalue.Array {
		return float64(len(v.Arr))
	}
	if v.Kind == jsvalue.String {
		return float64(len(v.Str))
	}
	return nan64()
}

// validateDisplayName reports whether a display name is a valid one, as the
// library checks it.
func validateDisplayName(displayName []uint16) bool {
	withoutQuotes := reDisplayNameQuotes.Replace(displayName, jsvalue.ToUnits("$1"))
	if len(jsstr.Trim(withoutQuotes)) == 0 {
		return false
	}
	if reDisplayNameIllegal.Test(withoutQuotes) {
		if jsstr.Equal(withoutQuotes, displayName) {
			return false
		}
		quoteCount := len(jsstr.SplitStr(withoutQuotes, jsvalue.ToUnits("\""), 0))
		escapedCount := len(jsstr.SplitStr(withoutQuotes, jsvalue.ToUnits("\\\""), 0))
		if quoteCount != escapedCount {
			return false
		}
	}
	return true
}

var (
	reSplitNameAddress    = mustRegexp(`^([^\x00-\x1F\x7F-\x9F\cX]+)<`, "i")
	reAngleBrackets       = mustRegexp(`(^<|>$)`, "g")
	reGmailUserPart       = mustRegexp(`^[a-z\d]+$`, "")
	reDots                = mustRegexp(`\.`, "g")
	reQuotedEmailUser     = mustRegexp(`^([\s\x01-\x08\x0b\x0c\x0e-\x1f\x7f\x21\x23-\x5b\x5d-\x7e]|(\\[\x01-\x09\x0b\x0c\x0d-\x7f]))*$`, "i")
	reQuotedEmailUserUtf8 = mustRegexp(`^([\s\x01-\x08\x0b\x0c\x0e-\x1f\x7f\x21\x23-\x5b\x5d-\x7e\u00A0-\uD7FF\uF900-\uFDCF\uFDF0-\uFFEF]|(\\[\x01-\x09\x0b\x0c\x0d-\x7f\u00A0-\uD7FF\uF900-\uFDCF\uFDF0-\uFFEF]))*$`, "i")
	reEmailUserPart       = mustRegexp(`^[a-z\d!#\$%&'\*\+\-\/=\?\^_\`+"`"+`{\|}~]+$`, "i")
	reEmailUserUtf8Part   = mustRegexp(`^[a-z\d!#\$%&'\*\+\-\/=\?\^_\`+"`"+`{\|}~\u00A1-\uD7FF\uF900-\uFDCF\uFDF0-\uFFEF]+$`, "i")
	reDisplayNameQuotes   = mustRegexp(`^"(.+)"$`, "")
	reDisplayNameIllegal  = mustRegexp(`[\.";<>]`, "")
)

var urlDefaults = map[string]jsvalue.Value{
	"protocols":                    jsvalue.ArrayValue([]jsvalue.Value{jsvalue.StringValueStr("http"), jsvalue.StringValueStr("https"), jsvalue.StringValueStr("ftp")}),
	"require_tld":                  jsvalue.True,
	"require_protocol":             jsvalue.False,
	"require_host":                 jsvalue.True,
	"require_port":                 jsvalue.False,
	"require_valid_protocol":       jsvalue.True,
	"allow_underscores":            jsvalue.False,
	"allow_trailing_dot":           jsvalue.False,
	"allow_protocol_relative_urls": jsvalue.False,
	"allow_fragments":              jsvalue.True,
	"allow_query_components":       jsvalue.True,
	"validate_length":              jsvalue.True,
	"max_allowed_length":           jsvalue.NumberValue(2084),
}

// isURL reports whether the string is a URL, with the protocol, host and
// length rules the options give.
func isURL(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isURL")
	if t != nil {
		return jsvalue.Value{}, t
	}
	if len(units) == 0 || reUrlForbidden.Test(units) {
		return jsvalue.False, nil
	}
	if jsstr.StartsWith(units, jsvalue.ToUnits("mailto:")) {
		return jsvalue.False, nil
	}
	o := merge(arg(args, 1), urlDefaults)
	if truthy(opt(o, "validate_length")) {
		maxLen := opt(o, "max_allowed_length")
		if !jsCompare(jsvalue.NumberValue(float64(len(units))), maxLen, "<=") {
			return jsvalue.False, nil
		}
	}
	if !truthy(opt(o, "allow_fragments")) && jsstr.IndexOf(units, jsvalue.ToUnits("#"), 0) != -1 {
		return jsvalue.False, nil
	}
	if !truthy(opt(o, "allow_query_components")) &&
		(jsstr.IndexOf(units, jsvalue.ToUnits("?"), 0) != -1 || jsstr.IndexOf(units, jsvalue.ToUnits("&"), 0) != -1) {
		return jsvalue.False, nil
	}

	url := units
	split := jsstr.SplitStr(url, jsvalue.ToUnits("#"), 0)
	if len(split) > 0 {
		url = split[0]
	}
	split = jsstr.SplitStr(url, jsvalue.ToUnits("?"), 0)
	if len(split) > 0 {
		url = split[0]
	}

	protocolMatch := reUrlProtocol.Exec(url)
	hadExplicitProtocol := false
	protocol := jsvalue.ToUnits("")

	cleanUpProtocol := func(potential []uint16) ([]uint16, bool) {
		hadExplicitProtocol = true
		protocol = jsstr.ToLower(potential)
		if truthy(opt(o, "require_valid_protocol")) {
			protocols := opt(o, "protocols")
			if !protocolInList(protocols, protocol) {
				return nil, false
			}
		}
		return jsstr.Slice(url, len(fullMatch(url, protocolMatch)), len(url)), true
	}

	if protocolMatch != nil {
		potentialProtocol := capture(url, protocolMatch, 1)
		afterColon := jsstr.Slice(url, len(fullMatch(url, protocolMatch)), len(url))
		startsWithSlashes := jsstr.Equal(jsstr.Slice(afterColon, 0, 2), jsvalue.ToUnits("//"))
		if !startsWithSlashes {
			firstSlash := jsstr.IndexOf(afterColon, jsvalue.ToUnits("/"), 0)
			beforeSlash := afterColon
			if firstSlash != -1 {
				beforeSlash = jsstr.Slice(afterColon, 0, firstSlash)
			}
			atPosition := jsstr.IndexOf(beforeSlash, jsvalue.ToUnits("@"), 0)
			if atPosition != -1 {
				beforeAt := jsstr.Slice(beforeSlash, 0, atPosition)
				isValidAuth := reUrlAuthChars.Test(beforeAt)
				hasEncodedContent := reUrlEncodedContent.Test(beforeAt)
				if isValidAuth && !hasEncodedContent {
					if truthy(opt(o, "require_protocol")) {
						return jsvalue.False, nil
					}
				} else {
					next, ok := cleanUpProtocol(potentialProtocol)
					if !ok {
						return jsvalue.False, nil
					}
					url = next
				}
			} else {
				looksLikePort := reUrlStartsWithDigit.Test(afterColon)
				if looksLikePort {
					if truthy(opt(o, "require_protocol")) {
						return jsvalue.False, nil
					}
				} else {
					next, ok := cleanUpProtocol(potentialProtocol)
					if !ok {
						return jsvalue.False, nil
					}
					url = next
				}
			}
		} else {
			next, ok := cleanUpProtocol(potentialProtocol)
			if !ok {
				return jsvalue.False, nil
			}
			url = next
		}
	} else if truthy(opt(o, "require_protocol")) {
		return jsvalue.False, nil
	}

	if jsstr.Equal(jsstr.Slice(url, 0, 2), jsvalue.ToUnits("//")) {
		if !hadExplicitProtocol && !truthy(opt(o, "allow_protocol_relative_urls")) {
			return jsvalue.False, nil
		}
		url = jsstr.Slice(url, 2, len(url))
	}
	if len(url) == 0 {
		return jsvalue.False, nil
	}

	split = jsstr.SplitStr(url, jsvalue.ToUnits("/"), 0)
	url = split[0]
	if len(url) == 0 && !truthy(opt(o, "require_host")) {
		return jsvalue.True, nil
	}

	split = jsstr.SplitStr(url, jsvalue.ToUnits("@"), 0)
	if len(split) > 1 {
		if truthy(opt(o, "disallow_auth")) {
			return jsvalue.False, nil
		}
		if len(split[0]) == 0 {
			return jsvalue.False, nil
		}
		auth := split[0]
		if jsstr.IndexOf(auth, jsvalue.ToUnits(":"), 0) >= 0 &&
			len(jsstr.SplitStr(auth, jsvalue.ToUnits(":"), 0)) > 2 {
			return jsvalue.False, nil
		}
		authParts := jsstr.SplitStr(auth, jsvalue.ToUnits(":"), 0)
		if len(authParts) > 1 && len(authParts[0]) == 0 && len(authParts[1]) == 0 {
			return jsvalue.False, nil
		}
		split = split[1:]
	}
	hostname := jsstr.Join(split, jsvalue.ToUnits("@"))

	portStr := jsvalue.UndefinedValue
	ipv6 := jsvalue.UndefinedValue
	host := jsvalue.UndefinedValue
	ipv6Match := reWrappedIPv6.Exec(hostname)
	if ipv6Match != nil {
		host = jsvalue.StringValueStr("")
		ipv6 = jsvalue.StringValue(capture(hostname, ipv6Match, 1))
		if p := capture(hostname, ipv6Match, 2); len(p) > 0 {
			portStr = jsvalue.StringValue(p)
		}
	} else {
		colonSplit := jsstr.SplitStr(hostname, jsvalue.ToUnits(":"), 0)
		host = jsvalue.StringValue(colonSplit[0])
		if len(colonSplit) > 1 {
			portStr = jsvalue.StringValue(jsstr.Join(colonSplit[1:], jsvalue.ToUnits(":")))
		}
	}

	if portStr.Kind == jsvalue.String && len(portStr.Str) > 0 {
		port := jsnumParseInt(portStr.Str)
		if !reDigitsOnly.Test(portStr.Str) || !(port > 0) || !(port <= 65535) {
			return jsvalue.False, nil
		}
	} else if truthy(opt(o, "require_port")) {
		return jsvalue.False, nil
	}

	if truthy(opt(o, "host_whitelist")) {
		return jsvalue.BoolValue(checkHostValue(jsStringOf(host), opt(o, "host_whitelist"))), nil
	}

	if host.Kind == jsvalue.String && len(host.Str) == 0 && !truthy(opt(o, "require_host")) {
		return jsvalue.True, nil
	}

	hostStr := jsvalue.ToString(jsStringOf(host))
	ipV, t2 := isIP([]jsvalue.Value{jsvalue.StringValueStr(hostStr)})
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	// The original hands its own merged options to isFQDN, so the host
	// options - allow_trailing_dot among them - apply here too.
	fqdnV, t3 := isFQDN([]jsvalue.Value{jsvalue.StringValueStr(hostStr), jsvalue.ObjectValue(o)})
	if t3 != nil {
		return jsvalue.Value{}, t3
	}
	ipv6Ok := false
	if ipv6.Kind == jsvalue.String {
		v, t4 := isIP([]jsvalue.Value{ipv6, jsvalue.StringValueStr("6")})
		if t4 != nil {
			return jsvalue.Value{}, t4
		}
		ipv6Ok = v.Kind == jsvalue.Boolean && v.Bool
	}
	if !(ipV.Kind == jsvalue.Boolean && ipV.Bool) &&
		!(fqdnV.Kind == jsvalue.Boolean && fqdnV.Bool) &&
		!ipv6Ok {
		return jsvalue.False, nil
	}

	host2 := hostStr
	if host2 == "" {
		host2 = jsvalue.ToString(jsStringOf(ipv6))
	}

	if truthy(opt(o, "host_blacklist")) && checkHostValue(jsvalue.ToUnits(host2), opt(o, "host_blacklist")) {
		return jsvalue.False, nil
	}
	return jsvalue.True, nil
}

// protocolInList reports whether the protocol is in the list, the way the
// language's own indexOf does: it compares with === element by element.
func protocolInList(list jsvalue.Value, protocol []uint16) bool {
	switch list.Kind {
	case jsvalue.Array:
		for _, e := range list.Arr {
			if e.Kind == jsvalue.String && jsstr.Equal(e.Str, protocol) {
				return true
			}
		}
		return false
	case jsvalue.String:
		for _, e := range list.Str {
			if len(protocol) == 1 && protocol[0] == e {
				return true
			}
		}
		return false
	}
	return false
}

var (
	reUrlForbidden       = mustRegexp(`[\s<>]`, "")
	reUrlProtocol        = mustRegexp(`^([a-z][a-z0-9+\-.]*):`, "i")
	reUrlAuthChars       = mustRegexp(`^[a-zA-Z0-9\-_.%:]*$`, "")
	reUrlEncodedContent  = mustRegexp(`%[0-9a-fA-F]{2}`, "")
	reUrlStartsWithDigit = mustRegexp(`^[0-9]`, "")
	reWrappedIPv6        = mustRegexp(`^\[([^\]]+)\](?::([0-9]+))?$`, "")
	reDigitsOnly         = mustRegexp(`^[0-9]+$`, "")
)
