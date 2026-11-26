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

var normalizeEmailDefaults = map[string]jsvalue.Value{
	"all_lowercase":                   jsvalue.True,
	"gmail_lowercase":                 jsvalue.True,
	"gmail_remove_dots":               jsvalue.True,
	"gmail_remove_subaddress":         jsvalue.True,
	"gmail_convert_googlemaildotcom":  jsvalue.True,
	"outlookdotcom_lowercase":         jsvalue.True,
	"outlookdotcom_remove_subaddress": jsvalue.True,
	"yahoo_lowercase":                 jsvalue.True,
	"yahoo_remove_subaddress":         jsvalue.True,
	"yandex_lowercase":                jsvalue.True,
	"yandex_convert_yandexru":         jsvalue.True,
	"icloud_lowercase":                jsvalue.True,
	"icloud_remove_subaddress":        jsvalue.True,
}

// normalizeEmail canonicalizes an email address, giving false when the
// address has no local part left after the rules the options give.
func normalizeEmail(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	email := arg(args, 0)
	if email.Kind != jsvalue.String {
		return jsvalue.Value{}, notAFunctionText("email.split")
	}
	o := merge(arg(args, 1), normalizeEmailDefaults)
	rawParts := jsstr.SplitStr(email.Str, jsvalue.ToUnits("@"), 0)
	domain := rawParts[len(rawParts)-1]
	rawParts = rawParts[:len(rawParts)-1]
	user := jsstr.Join(rawParts, jsvalue.ToUnits("@"))

	// The domain is always lowercased, as it's case-insensitive per RFC 1035.
	domain = jsstr.ToLower(domain)

	allLowercase := truthy(opt(o, "all_lowercase"))
	inList := func(list []string, d []uint16) bool {
		for _, s := range list {
			if jsstr.Equal(d, jsvalue.ToUnits(s)) {
				return true
			}
		}
		return false
	}
	lowercaseUser := func() { user = jsstr.ToLower(user) }
	if jsstr.Equal(domain, jsvalue.ToUnits("gmail.com")) || jsstr.Equal(domain, jsvalue.ToUnits("googlemail.com")) {
		if truthy(opt(o, "gmail_remove_subaddress")) {
			user = jsstr.SplitStr(user, jsvalue.ToUnits("+"), 0)[0]
		}
		if truthy(opt(o, "gmail_remove_dots")) {
			user = reDotsRun.ReplaceFunc(user, func(m *jsregexp.ExecResult) []uint16 {
				if m.End-m.Start > 1 {
					return user[m.Start:m.End]
				}
				return nil
			})
		}
		if len(user) == 0 {
			return jsvalue.False, nil
		}
		if allLowercase || truthy(opt(o, "gmail_lowercase")) {
			lowercaseUser()
		}
		if truthy(opt(o, "gmail_convert_googlemaildotcom")) {
			domain = jsvalue.ToUnits("gmail.com")
		}
	} else if inList(icloudDomains, domain) {
		if truthy(opt(o, "icloud_remove_subaddress")) {
			user = jsstr.SplitStr(user, jsvalue.ToUnits("+"), 0)[0]
		}
		if len(user) == 0 {
			return jsvalue.False, nil
		}
		if allLowercase || truthy(opt(o, "icloud_lowercase")) {
			lowercaseUser()
		}
	} else if inList(outlookdotcomDomains, domain) {
		if truthy(opt(o, "outlookdotcom_remove_subaddress")) {
			user = jsstr.SplitStr(user, jsvalue.ToUnits("+"), 0)[0]
		}
		if len(user) == 0 {
			return jsvalue.False, nil
		}
		if allLowercase || truthy(opt(o, "outlookdotcom_lowercase")) {
			lowercaseUser()
		}
	} else if inList(yahooDomains, domain) {
		if truthy(opt(o, "yahoo_remove_subaddress")) {
			components := jsstr.SplitStr(user, jsvalue.ToUnits("-"), 0)
			if len(components) > 1 {
				user = jsstr.Join(components[:len(components)-1], jsvalue.ToUnits("-"))
			} else {
				user = components[0]
			}
		}
		if len(user) == 0 {
			return jsvalue.False, nil
		}
		if allLowercase || truthy(opt(o, "yahoo_lowercase")) {
			lowercaseUser()
		}
	} else if inList(yandexDomains, domain) {
		if allLowercase || truthy(opt(o, "yandex_lowercase")) {
			lowercaseUser()
		}
		if truthy(opt(o, "yandex_convert_yandexru")) {
			domain = jsvalue.ToUnits("yandex.ru")
		}
	} else if allLowercase {
		lowercaseUser()
	}
	return jsvalue.StringValue(jsstr.Concat(jsstr.Concat(user, jsvalue.ToUnits("@")), domain)), nil
}

var reDotsRun = mustRegexp(`\.+`, "g")

// icloudDomains lists the domains the library holds for iCloud.
var icloudDomains = []string{"icloud.com", "me.com"}

// yahooDomains lists the domains the library holds for Yahoo Mail.
var yahooDomains = []string{
	"rocketmail.com", "yahoo.ca", "yahoo.co.uk", "yahoo.com", "yahoo.de",
	"yahoo.fr", "yahoo.in", "yahoo.it", "ymail.com",
}

// yandexDomains lists the domains the library holds for Yandex.
var yandexDomains = []string{
	"yandex.ru", "yandex.ua", "yandex.kz", "yandex.com", "yandex.by", "ya.ru",
}

// outlookdotcomDomains lists the domains the library holds for Outlook.com.
var outlookdotcomDomains = []string{
	"hotmail.at", "hotmail.be", "hotmail.ca", "hotmail.cl", "hotmail.co.il",
	"hotmail.co.nz", "hotmail.co.th", "hotmail.co.uk", "hotmail.com",
	"hotmail.com.ar", "hotmail.com.au", "hotmail.com.br", "hotmail.com.gr",
	"hotmail.com.mx", "hotmail.com.pe", "hotmail.com.tr", "hotmail.com.vn",
	"hotmail.cz", "hotmail.de", "hotmail.dk", "hotmail.es", "hotmail.fr",
	"hotmail.hu", "hotmail.id", "hotmail.ie", "hotmail.in", "hotmail.it",
	"hotmail.jp", "hotmail.kr", "hotmail.lv", "hotmail.my", "hotmail.ph",
	"hotmail.pt", "hotmail.sa", "hotmail.sg", "hotmail.sk", "live.be",
	"live.co.uk", "live.com", "live.com.ar", "live.com.mx", "live.de",
	"live.es", "live.eu", "live.fr", "live.it", "live.nl", "msn.com",
	"outlook.at", "outlook.be", "outlook.cl", "outlook.co.il", "outlook.co.nz",
	"outlook.co.th", "outlook.com", "outlook.com.ar", "outlook.com.au",
	"outlook.com.br", "outlook.com.gr", "outlook.com.pe", "outlook.com.tr",
	"outlook.com.vn", "outlook.cz", "outlook.de", "outlook.dk", "outlook.es",
	"outlook.fr", "outlook.hu", "outlook.id", "outlook.ie", "outlook.in",
	"outlook.it", "outlook.jp", "outlook.kr", "outlook.lv", "outlook.my",
	"outlook.ph", "outlook.pt", "outlook.sa", "outlook.sg", "outlook.sk",
	"passport.com",
}
