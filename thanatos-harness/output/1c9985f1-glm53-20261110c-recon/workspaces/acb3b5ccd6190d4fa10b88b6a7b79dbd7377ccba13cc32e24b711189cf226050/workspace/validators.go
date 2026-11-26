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

import "github.com/validatorjs/validator/internal/jsvalue"

// The validators, one function for each of the library's own. Every one of
// them reports the boolean the library reports; a value the library raises
// instead of returning one — a TypeError for an input that is not a string,
// or the error of a pattern its dialect rejects — makes the validator report
// false. Call reports those values as errors, for the callers that need them.

// Equals reports whether s equals comparison, the way the library's own
// equals does.
func Equals(s, comparison string) bool {
	return callTwo("equals", jsvalue.StringValueStr(s), jsvalue.StringValueStr(comparison))
}

// Contains reports whether s contains seed, with the options the library's
// own contains takes: ignoreCase, false by default, and minOccurrences, 1.
func Contains(s, seed string, opts ...Option) bool {
	return callList("contains", []jsvalue.Value{jsvalue.StringValueStr(s), jsvalue.StringValueStr(seed), optionValue(opts)})
}

// Matches reports whether the pattern matches s, with the flags given after
// it. The pattern is parsed by the dialect the library's own regular
// expressions use; a pattern it rejects makes Matches report false.
func Matches(s, pattern string, flags ...string) bool {
	args := []jsvalue.Value{jsvalue.StringValueStr(s), jsvalue.StringValueStr(pattern)}
	if len(flags) > 0 {
		args = append(args, jsvalue.StringValueStr(flags[0]))
	}
	return callList("matches", args)
}

// IsEmail reports whether s is an email address, with the options the
// library's own isEmail takes: allow_display_name, allow_ip_domain,
// allow_underscores, allow_utf8_local_part, blacklisted_chars,
// domain_specific_validation, host_blacklist, host_whitelist,
// ignore_max_length, require_display_name and require_tld.
func IsEmail(s string, opts ...Option) bool {
	return callString("isEmail", s, opts)
}

// IsURL reports whether s is a URL, with the options the library's own isURL
// takes: allow_fragments, allow_protocol_relative_urls, allow_query_components,
// allow_trailing_dot, allow_underscores, disallow_auth, host_blacklist,
// host_whitelist, max_allowed_length, protocols, require_host, require_port,
// require_protocol, require_tld, require_valid_protocol and validate_length.
func IsURL(s string, opts ...Option) bool {
	return callString("isURL", s, opts)
}

// IsMACAddress reports whether s is a MAC address, with the options the
// library's own isMACAddress takes: eui, "48" or "64", and the deprecated
// no_colons and no_separators.
func IsMACAddress(s string, opts ...Option) bool {
	return callString("isMACAddress", s, opts)
}

// IsIP reports whether s is an IP address. The version selects the family,
// "4" or "6"; with no version the library accepts both.
func IsIP(s string, version ...string) bool {
	if len(version) == 0 {
		return callStringArg("isIP", s, "", false)
	}
	return callStringArg("isIP", s, version[0], true)
}

// IsIPRange reports whether s is an IP range in the version given, "4" or
// "6"; with no version the library accepts both.
func IsIPRange(s string, version ...string) bool {
	if len(version) == 0 {
		return callStringArg("isIPRange", s, "", false)
	}
	return callStringArg("isIPRange", s, version[0], true)
}

// IsFQDN reports whether s is a fully qualified domain name, with the options
// the library's own isFQDN takes: allow_numeric_tld, allow_trailing_dot,
// allow_underscores, allow_wildcard, ignore_max_length and require_tld.
func IsFQDN(s string, opts ...Option) bool {
	return callString("isFQDN", s, opts)
}

// IsBoolean reports whether s is a boolean: "true" and "false" strictly, and
// loosely whatever the language does not treat as false, the way the
// library's own isBoolean does.
func IsBoolean(s string, opts ...Option) bool {
	return callString("isBoolean", s, opts)
}

// IsIBAN reports whether s is an International Bank Account Number.
func IsIBAN(s string) bool {
	return callString("isIBAN", s, nil)
}

// IsBIC reports whether s is a Bank Identification Code (SWIFT).
func IsBIC(s string) bool {
	return callString("isBIC", s, nil)
}

// IsAbaRouting reports whether s is an ABA routing number.
func IsAbaRouting(s string) bool {
	return callString("isAbaRouting", s, nil)
}

// IsAlpha reports whether s has only letters, in the locale given and with
// the options the library's own isAlpha takes: ignore, the characters to
// ignore. The library's own default locale is en-US; IsAlphaLocales lists the
// locales the library knows.
func IsAlpha(s, locale string, opts ...Option) bool {
	return callLocale("isAlpha", s, locale, opts)
}

// IsAlphanumeric reports whether s has only letters and numbers, in the
// locale given and with the options the library's own isAlphanumeric takes:
// ignore, the characters to ignore. The library's own default locale is
// en-US; IsAlphanumericLocales lists the locales the library knows.
func IsAlphanumeric(s, locale string, opts ...Option) bool {
	return callLocale("isAlphanumeric", s, locale, opts)
}

// IsNumeric reports whether s has only numbers, with the options the
// library's own isNumeric takes: no_symbols and locale.
func IsNumeric(s string, opts ...Option) bool {
	return callString("isNumeric", s, opts)
}

// IsPassportNumber reports whether s is a passport number in the country
// given; PassportNumberLocales lists the countries the library knows.
func IsPassportNumber(s, countryCode string) bool {
	return callStringArg("isPassportNumber", s, countryCode, true)
}

// IsPort reports whether s is a valid port number.
func IsPort(s string) bool {
	return callString("isPort", s, nil)
}

// IsLowercase reports whether s is lowercase.
func IsLowercase(s string) bool {
	return callString("isLowercase", s, nil)
}

// IsUppercase reports whether s is uppercase.
func IsUppercase(s string) bool {
	return callString("isUppercase", s, nil)
}

// IsAscii reports whether s has only ASCII characters.
func IsAscii(s string) bool {
	return callString("isAscii", s, nil)
}

// IsFullWidth reports whether s has any full-width characters.
func IsFullWidth(s string) bool {
	return callString("isFullWidth", s, nil)
}

// IsHalfWidth reports whether s has any half-width characters.
func IsHalfWidth(s string) bool {
	return callString("isHalfWidth", s, nil)
}

// IsVariableWidth reports whether s has both full-width and half-width
// characters.
func IsVariableWidth(s string) bool {
	return callString("isVariableWidth", s, nil)
}

// IsMultibyte reports whether s has any multibyte characters.
func IsMultibyte(s string) bool {
	return callString("isMultibyte", s, nil)
}

// IsSemVer reports whether s is a semantic version number.
func IsSemVer(s string) bool {
	return callString("isSemVer", s, nil)
}

// IsSurrogatePair reports whether s has any surrogate pairs.
func IsSurrogatePair(s string) bool {
	return callString("isSurrogatePair", s, nil)
}

// IsIMEI reports whether s is an IMEI number, with the options the library's
// own isIMEI takes: allow_hyphens.
func IsIMEI(s string, opts ...Option) bool {
	return callString("isIMEI", s, opts)
}

// IsFloat reports whether s is a float, with the options the library's own
// isFloat takes: locale, and the options of isDecimal. IsFloatLocales lists
// the locales the library knows.
func IsFloat(s string, opts ...Option) bool {
	return callString("isFloat", s, opts)
}

// IsDecimal reports whether s is a decimal number, with the options the
// library's own isDecimal takes: decimal_digits, force_decimal and locale.
func IsDecimal(s string, opts ...Option) bool {
	return callString("isDecimal", s, opts)
}

// IsHexadecimal reports whether s is a hexadecimal number.
func IsHexadecimal(s string) bool {
	return callString("isHexadecimal", s, nil)
}

// IsOctal reports whether s is an octal number.
func IsOctal(s string) bool {
	return callString("isOctal", s, nil)
}

// IsDivisibleBy reports whether s is a number divisible by n.
func IsDivisibleBy(s string, n float64) bool {
	return callTwo("isDivisibleBy", jsvalue.StringValueStr(s), jsvalue.NumberValue(n))
}

// IsHexColor reports whether s is a hexadecimal color, with the options the
// library's own isHexColor takes: require_hashtag.
func IsHexColor(s string, opts ...Option) bool {
	return callString("isHexColor", s, opts)
}

// IsRgbColor reports whether s is an RGB color, with the options the
// library's own isRgbColor takes: includePercentValues.
func IsRgbColor(s string, opts ...Option) bool {
	return callString("isRgbColor", s, opts)
}

// IsHSL reports whether s is an HSL color.
func IsHSL(s string) bool {
	return callString("isHSL", s, nil)
}

// IsISRC reports whether s is an International Standard Recording Code.
func IsISRC(s string) bool {
	return callString("isISRC", s, nil)
}

// IsMD5 reports whether s is an MD5 hash.
func IsMD5(s string) bool {
	return callString("isMD5", s, nil)
}

// IsHash reports whether s is a hash of the algorithm given, among md4, md5,
// sha1, sha256, sha384, sha512, ripemd128, ripemd160, tiger128, tiger160 and
// tiger192.
func IsHash(s, algorithm string) bool {
	return callStringArg("isHash", s, algorithm, true)
}

// IsJWT reports whether s is a JSON Web Token.
func IsJWT(s string) bool {
	return callString("isJWT", s, nil)
}

// IsJSON reports whether s is valid JSON, with the options the library's own
// isJSON takes: allow_primitives and allow_any_value.
func IsJSON(s string, opts ...Option) bool {
	return callString("isJSON", s, opts)
}

// IsEmpty reports whether s is empty, with the options the library's own
// isEmpty takes: ignore_whitespace.
func IsEmpty(s string, opts ...Option) bool {
	return callString("isEmpty", s, opts)
}

// IsLength reports whether s's length is in the range the options say, with
// the options the library's own isLength takes: min and max.
func IsLength(s string, opts ...Option) bool {
	return callString("isLength", s, opts)
}

// IsLocale reports whether s is a locale.
func IsLocale(s string) bool {
	return callString("isLocale", s, nil)
}

// IsByteLength reports whether s's byte length is in the range the options
// say, with the options the library's own isByteLength takes: min and max.
func IsByteLength(s string, opts ...Option) bool {
	return callString("isByteLength", s, opts)
}

// IsULID reports whether s is a ULID.
func IsULID(s string) bool {
	return callString("isULID", s, nil)
}

// IsUUID reports whether s is a UUID of the version given, "1" to "8" or
// "all"; with no version the library accepts any version.
func IsUUID(s string, version ...string) bool {
	if len(version) == 0 {
		return callStringArg("isUUID", s, "", false)
	}
	return callStringArg("isUUID", s, version[0], true)
}

// IsMongoId reports whether s is a hex-encoded MongoDB ObjectId.
func IsMongoId(s string) bool {
	return callString("isMongoId", s, nil)
}

// IsAfter reports whether s is a date after the comparison date given, or
// after now when none is given, the way the library's own isAfter does.
func IsAfter(s string, comparisonDate ...string) bool {
	if len(comparisonDate) == 0 {
		return callStringArg("isAfter", s, "", false)
	}
	return callStringArg("isAfter", s, comparisonDate[0], true)
}

// IsBefore reports whether s is a date before the comparison date given, or
// before now when none is given, the way the library's own isBefore does.
func IsBefore(s string, comparisonDate ...string) bool {
	if len(comparisonDate) == 0 {
		return callStringArg("isBefore", s, "", false)
	}
	return callStringArg("isBefore", s, comparisonDate[0], true)
}

// IsIn reports whether s is one of the values given.
func IsIn(s string, values ...string) bool {
	items := make([]jsvalue.Value, 0, len(values))
	for _, v := range values {
		items = append(items, jsvalue.StringValueStr(v))
	}
	return callTwo("isIn", jsvalue.StringValueStr(s), jsvalue.ArrayValue(items))
}

// IsLuhnNumber reports whether s passes the Luhn algorithm.
func IsLuhnNumber(s string) bool {
	return callString("isLuhnNumber", s, nil)
}

// IsCreditCard reports whether s is a credit card number, with the options
// the library's own isCreditCard takes: provider, which names one of the
// library's card providers and makes the library raise for a provider it
// does not know.
func IsCreditCard(s string, opts ...Option) bool {
	return callString("isCreditCard", s, opts)
}

// IsIdentityCard reports whether s is an identity card number in the locale
// given, or in any locale the library knows when the locale is "any".
func IsIdentityCard(s, locale string) bool {
	return callStringArg("isIdentityCard", s, locale, true)
}

// IsEAN reports whether s is a European Article Number or an International
// Article Number.
func IsEAN(s string) bool {
	return callString("isEAN", s, nil)
}

// IsISIN reports whether s is an International Securities Identification
// Number.
func IsISIN(s string) bool {
	return callString("isISIN", s, nil)
}

// IsISBN reports whether s is an ISBN of the version given, 10 or 13; with
// no version the library accepts both.
func IsISBN(s string, version ...int) bool {
	if len(version) == 0 {
		return callTwo("isISBN", jsvalue.StringValueStr(s), UndefinedValue())
	}
	return callTwo("isISBN", jsvalue.StringValueStr(s), jsvalue.NumberValue(float64(version[0])))
}

// IsISSN reports whether s is an International Standard Serial Number, with
// the options the library's own isISSN takes: case_sensitive and
// require_hyphen.
func IsISSN(s string, opts ...Option) bool {
	return callString("isISSN", s, opts)
}

// IsMobilePhone reports whether s is a mobile phone number in the locale
// given, with the options the library's own isMobilePhone takes:
// strictMode. IsMobilePhoneLocales lists the locales the library knows.
func IsMobilePhone(s, locale string, opts ...Option) bool {
	return callLocale("isMobilePhone", s, locale, opts)
}

// IsPostalCode reports whether s is a postal code in the country given;
// IsPostalCodeLocales lists the countries the library knows.
func IsPostalCode(s, locale string) bool {
	return callStringArg("isPostalCode", s, locale, true)
}

// IsEthereumAddress reports whether s is an Ethereum address.
func IsEthereumAddress(s string) bool {
	return callString("isEthereumAddress", s, nil)
}

// IsCurrency reports whether s is a currency amount, with the options the
// library's own isCurrency takes: allow_decimal, allow_negatives,
// allow_negative_sign_placeholder, allow_space_after_digits,
// allow_space_after_symbol, decimal_separator, digits_after_decimal,
// negative_sign_after_digits, negative_sign_before_digits,
// parens_for_negatives, require_decimal, require_symbol, symbol,
// symbol_after_digits and thousands_separator.
func IsCurrency(s string, opts ...Option) bool {
	return callString("isCurrency", s, opts)
}

// IsBtcAddress reports whether s is a Bitcoin address.
func IsBtcAddress(s string) bool {
	return callString("isBtcAddress", s, nil)
}

// IsISO6346 reports whether s is an ISO 6346 container identification number.
func IsISO6346(s string) bool {
	return callString("isISO6346", s, nil)
}

// IsFreightContainerID reports whether s is an ISO 6346 freight container
// identification number; it is the library's own alias of IsISO6346.
func IsFreightContainerID(s string) bool {
	return callString("isFreightContainerID", s, nil)
}

// IsISO6391 reports whether s is a two-letter ISO 639-1 language code.
func IsISO6391(s string) bool {
	return callString("isISO6391", s, nil)
}

// IsISO8601 reports whether s is an ISO 8601 date, with the options the
// library's own isISO8601 takes: strict and strictSeparator.
func IsISO8601(s string, opts ...Option) bool {
	return callString("isISO8601", s, opts)
}

// IsRFC3339 reports whether s is an RFC 3339 date and time.
func IsRFC3339(s string) bool {
	return callString("isRFC3339", s, nil)
}

// IsISO15924 reports whether s is a four-letter ISO 15924 script code.
func IsISO15924(s string) bool {
	return callString("isISO15924", s, nil)
}

// IsISO31661Alpha2 reports whether s is a two-letter ISO 3166-1 alpha-2
// country code.
func IsISO31661Alpha2(s string) bool {
	return callString("isISO31661Alpha2", s, nil)
}

// IsISO31661Alpha3 reports whether s is a three-letter ISO 3166-1 alpha-3
// country code.
func IsISO31661Alpha3(s string) bool {
	return callString("isISO31661Alpha3", s, nil)
}

// IsISO31661Numeric reports whether s is a three-digit ISO 3166-1 numeric
// country code.
func IsISO31661Numeric(s string) bool {
	return callString("isISO31661Numeric", s, nil)
}

// IsISO4217 reports whether s is an ISO 4217 currency code.
func IsISO4217(s string) bool {
	return callString("isISO4217", s, nil)
}

// IsBase32 reports whether s is a base32 string, with the options the
// library's own isBase32 takes: crockford.
func IsBase32(s string, opts ...Option) bool {
	return callString("isBase32", s, opts)
}

// IsBase58 reports whether s is a base58 string.
func IsBase58(s string) bool {
	return callString("isBase58", s, nil)
}

// IsBase64 reports whether s is a base64 string, with the options the
// library's own isBase64 takes: padding and urlSafe.
func IsBase64(s string, opts ...Option) bool {
	return callString("isBase64", s, opts)
}

// IsDataURI reports whether s is a data URI.
func IsDataURI(s string) bool {
	return callString("isDataURI", s, nil)
}

// IsMagnetURI reports whether s is a magnet URI.
func IsMagnetURI(s string) bool {
	return callString("isMagnetURI", s, nil)
}

// IsMailtoURI reports whether s is a mailto URI, with the options the
// library's own isMailtoURI takes.
func IsMailtoURI(s string, opts ...Option) bool {
	return callString("isMailtoURI", s, opts)
}

// IsMimeType reports whether s is a MIME type.
func IsMimeType(s string) bool {
	return callString("isMimeType", s, nil)
}

// IsLatLong reports whether s is a coordinate, with the options the
// library's own isLatLong takes: checkDMS.
func IsLatLong(s string, opts ...Option) bool {
	return callString("isLatLong", s, opts)
}

// IsSlug reports whether s is a slug.
func IsSlug(s string) bool {
	return callString("isSlug", s, nil)
}

// IsStrongPassword reports whether s is a strong password, with the options
// the library's own isStrongPassword takes: minLength, minLowercase,
// minNumbers, minSymbols, minUppercase, pointsForContainingLower,
// pointsForContainingNumber, pointsForContainingSymbol,
// pointsForContainingUpper, pointsPerRepeat and pointsPerUnique. The
// library's own returnScore option makes it return a score instead of a
// boolean; PasswordScore is the form that returns the score.
func IsStrongPassword(s string, opts ...Option) bool {
	return callString("isStrongPassword", s, opts)
}

// IsTaxID reports whether s is a tax identification number in the locale
// given. The library's own default locale is en-US.
func IsTaxID(s, locale string) bool {
	return callStringArg("isTaxID", s, locale, true)
}

// IsDate reports whether s is a date, with the options the library's own
// isDate takes: format, delimiters and strictMode.
func IsDate(s string, opts ...Option) bool {
	return callString("isDate", s, opts)
}

// IsTime reports whether s is a time, with the options the library's own
// isTime takes: hourFormat and mode.
func IsTime(s string, opts ...Option) bool {
	return callString("isTime", s, opts)
}

// IsLicensePlate reports whether s is a vehicle license plate number in the
// locale given.
func IsLicensePlate(s, locale string) bool {
	return callStringArg("isLicensePlate", s, locale, true)
}

// IsVAT reports whether s is a VAT number in the country given.
func IsVAT(s, countryCode string) bool {
	return callStringArg("isVAT", s, countryCode, true)
}

// IsWhitelisted reports whether s has only the characters in chars.
func IsWhitelisted(s, chars string) bool {
	return callStringArg("isWhitelisted", s, chars, true)
}
