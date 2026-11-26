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

import "github.com/validatorjs/validator/internal/jsvalue"

// register fills the registry with the library's own properties, in the order
// the library exports them.
func init() {
	str("version", Version)

	fn("toDate", toDate)
	fn("toFloat", toFloat)
	fn("toInt", toInt)
	fn("toBoolean", toBoolean)

	fn("equals", equals)
	fn("contains", contains)
	fn("matches", matches)

	fn("isEmail", isEmail)
	fn("isURL", isURL)
	fn("isMACAddress", isMACAddress)
	fn("isIP", isIP)
	fn("isIPRange", isIPRange)
	fn("isFQDN", isFQDN)

	fn("isBoolean", isBoolean)
	fn("isIBAN", isIBAN)
	fn("isBIC", isBIC)
	fn("isAbaRouting", isAbaRouting)

	fn("isAlpha", isAlpha)
	list("isAlphaLocales", alphaOrder)
	fn("isAlphanumeric", isAlphanumeric)
	list("isAlphanumericLocales", alphanumericOrder)

	fn("isNumeric", isNumeric)
	fn("isPassportNumber", isPassportNumber)
	list("passportNumberLocales", passportOrder)
	fn("isPort", isPort)
	fn("isLowercase", isLowercase)
	fn("isUppercase", isUppercase)
	fn("isAscii", isAscii)
	fn("isFullWidth", isFullWidth)
	fn("isHalfWidth", isHalfWidth)
	fn("isVariableWidth", isVariableWidth)
	fn("isMultibyte", isMultibyte)
	fn("isSemVer", isSemVer)
	fn("isSurrogatePair", isSurrogatePair)

	fn("isInt", isInt)
	fn("isIMEI", isIMEI)
	fn("isFloat", isFloat)
	list("isFloatLocales", decimalOrder)
	fn("isDecimal", isDecimal)
	fn("isHexadecimal", isHexadecimal)
	fn("isOctal", isOctal)
	fn("isDivisibleBy", isDivisibleBy)
	fn("isHexColor", isHexColor)
	fn("isRgbColor", isRgbColor)
	fn("isHSL", isHSL)
	fn("isISRC", isISRC)
	fn("isMD5", isMD5)
	fn("isHash", isHash)

	fn("isJWT", isJWT)
	fn("isJSON", isJSON)
	fn("isEmpty", isEmpty)
	fn("isLength", isLength)
	fn("isLocale", isLocale)
	fn("isByteLength", isByteLength)
	fn("isULID", isULID)
	fn("isUUID", isUUID)
	fn("isMongoId", isMongoId)
	fn("isAfter", isAfter)
	fn("isBefore", isBefore)
	fn("isIn", isIn)
	fn("isLuhnNumber", isLuhnNumberFn)
	fn("isCreditCard", isCreditCard)
	fn("isIdentityCard", isIdentityCard)
	fn("isEAN", isEAN)
	fn("isISIN", isISIN)
	fn("isISBN", isISBNFn)
	fn("isISSN", isISSNFn)

	fn("isMobilePhone", isMobilePhone)
	list("isMobilePhoneLocales", mobilePhoneOrder)
	fn("isPostalCode", isPostalCode)
	list("isPostalCodeLocales", postalCodeOrder)
	fn("isEthereumAddress", isEthereumAddress)
	fn("isCurrency", isCurrency)
	fn("isBtcAddress", isBtcAddress)
	fn("isISO6346", isISO6346)
	alias("isFreightContainerID", "isISO6346")
	fn("isISO6391", isISO6391)
	fn("isISO8601", isISO8601)
	fn("isISO15924", isISO15924)
	fn("isRFC3339", isRFC3339)
	fn("isISO31661Alpha2", isISO31661Alpha2)
	fn("isISO31661Alpha3", isISO31661Alpha3)
	fn("isISO31661Numeric", isISO31661Numeric)
	fn("isISO4217", isISO4217)
	fn("isBase32", isBase32)
	fn("isBase58", isBase58)
	fn("isBase64", isBase64)
	fn("isDataURI", isDataURI)
	fn("isMagnetURI", isMagnetURI)
	fn("isMailtoURI", isMailtoURI)
	fn("isMimeType", isMimeType)
	fn("isLatLong", isLatLong)

	fn("ltrim", ltrimFn)
	fn("rtrim", rtrimFn)
	fn("trim", trimFn)
	fn("escape", escapeFn)
	fn("unescape", unescapeFn)
	fn("stripLow", stripLow)
	fn("whitelist", whitelistFn)
	fn("blacklist", blacklistFn)
	fn("isWhitelisted", isWhitelistedFn)
	fn("normalizeEmail", normalizeEmail)
	fn("toString", toStringFn)
	fn("isSlug", isSlug)
	fn("isStrongPassword", isStrongPassword)
	fn("isTaxID", isTaxID)
	fn("isDate", isDate)
	fn("isTime", isTime)
	fn("isLicensePlate", isLicensePlate)
	fn("isVAT", isVAT)
	list("ibanLocales", ibanOrder)
}

// toStringFn is the library's own toString property: the language's own
// Object.prototype.toString, called without a receiver, which names the type
// of the value it is given.
func toStringFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	return jsvalue.StringValueStr("[object Undefined]"), nil
}
