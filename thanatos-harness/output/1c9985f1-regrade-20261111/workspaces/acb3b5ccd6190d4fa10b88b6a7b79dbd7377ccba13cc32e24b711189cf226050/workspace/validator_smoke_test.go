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
	"testing"
)

// TestTypedAPISmoke checks the typed functions against a few values each, so
// the wrapper layer itself is covered: the functions route through Call and
// must reach the same code the command line reaches.
func TestTypedAPISmoke(t *testing.T) {
	cases := []struct {
		name string
		got  bool
		want bool
	}{
		{"IsEmail", IsEmail("foo@bar.com"), true},
		{"IsEmail false", IsEmail("foo@bar"), false},
		{"IsEmail opts", IsEmail("Display Name <foo@bar.com>", SetBool("allow_display_name", true)), true},
		{"IsEmail opts off", IsEmail("Display Name <foo@bar.com>"), false},
		{"IsURL", IsURL("https://example.com/path"), true},
		{"IsURL require protocol", IsURL("//example.com", SetBool("require_protocol", true)), false},
		{"IsFQDN require_tld", IsFQDN("example", SetBool("require_tld", false)), true},
		{"IsAlpha", IsAlpha("foo", "en-US"), true},
		{"IsAlpha false", IsAlpha("foo1", "en-US"), false},
		{"IsAlpha ignore", IsAlpha("foo1", "en-US", SetString("ignore", "1")), true},
		{"IsAlpha bad locale", IsAlpha("foo", "xx-XX"), false},
		{"IsAlphanumeric", IsAlphanumeric("foo123", "en-US"), true},
		{"IsMobilePhone", IsMobilePhone("07735754321", "en-GB"), true},
		{"IsPostalCode", IsPostalCode("EC1A 1BB", "GB"), true},
		{"IsTaxID", IsTaxID("01-1234567", "en-US"), true},
		{"IsPassportNumber", IsPassportNumber("AR0123456", "AM"), true},
		{"IsIdentityCard", IsIdentityCard("OV290326[A]", "zh-HK"), true},
		{"IsIdentityCard", IsIdentityCard("99012229019", "PL"), true},
		{"IsVAT", IsVAT("DE123456789", "DE"), true},
		{"IsLicensePlate", IsLicensePlate("ABC123", "sv-SE"), true},
		{"IsLicensePlate", IsLicensePlate("AB 123 CD", "es-AR"), true},
		{"IsHash", IsHash("d94f3f016ae679c3008de268209132f2", "tiger128"), true},
		{"IsIP v4", IsIP("127.0.0.1", "4"), true},
		{"IsIP v6", IsIP("::1", "6"), true},
		{"IsIP any", IsIP("::1"), true},
		{"IsUUID v4", IsUUID("4b0fd13e-51c3-4c11-a4de-6b0f2a2e4b7e", "4"), true},
		{"IsUUID any", IsUUID("4b0fd13e-51c3-4c11-a4de-6b0f2a2e4b7e"), true},
		{"IsISBN 13", IsISBN("978-3-16-148410-0", 13), true},
		{"IsISBN any", IsISBN("978-3-16-148410-0"), true},
		{"IsAfter", IsAfter("2011-10-21", "2011-10-20"), true},
		{"IsAfter now", IsAfter("2020-01-01"), false},
		{"IsBefore", IsBefore("2011-09-20", "2011-10-20"), true},
		{"IsIn", IsIn("b", "a", "b", "c"), true},
		{"IsDivisibleBy", IsDivisibleBy("9", 3), true},
		{"Matches", Matches("abc", "a.c"), true},
		{"Matches flags", Matches("ABC", "a.c", "i"), true},
		{"Equals", Equals("a", "a"), true},
		{"Contains", Contains("foobar", "oba"), true},
		{"Contains ignoreCase", Contains("FOOBAR", "oba", SetBool("ignoreCase", true)), true},
		{"IsStrongPassword", IsStrongPassword("abc123!@#A"), true},
		{"IsCreditCard", IsCreditCard("4111111111111111"), true},
		{"IsCreditCard provider", IsCreditCard("4111111111111111", SetString("provider", "visa")), true},
		{"IsDate", IsDate("2020-01-01"), true},
		{"IsDate strict", IsDate("2020/01/01", SetString("format", "YYYY/MM/DD"), SetBool("strictMode", true)), true},
		{"IsTime", IsTime("23:15"), true},
		{"IsISO8601 strict", IsISO8601("2020-01-01", SetBool("strict", true)), true},
		{"IsWhitelisted", IsWhitelisted("abc", "abc"), true},
		{"IsIMEI hyphens", IsIMEI("35-209900-176148-1", SetBool("allow_hyphens", true)), true},
		{"IsIBAN", IsIBAN("DE89370400440532013000"), true},
		{"IsBoolean loose", IsBoolean("yes", SetBool("loose", true)), true},
		{"IsBoolean strict", IsBoolean("true"), true},
		{"IsBoolean strict no", IsBoolean("yes"), false},
		{"IsCurrency", IsCurrency("£1,234.56", SetString("symbol", "£")), true},
		{"IsLatLong", IsLatLong("(51.5074, -0.1278)"), true},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}

	if s, ok := NormalizeEmail("some.Name+extension@GoogleMail.com"); !ok || s != "somename@gmail.com" {
		t.Errorf("NormalizeEmail: got %q, %v", s, ok)
	}
	// The library normalizes whatever local part and domain it can read, the
	// way its own normalizeEmail does for an address with no @ at all.
	if s, ok := NormalizeEmail("not-an-email"); !ok || s != "@not-an-email" {
		t.Errorf("NormalizeEmail invalid: got %q, %v", s, ok)
	}
	if d, ok := ToDate("2020-01-01"); !ok || d.Year() != 2020 {
		t.Errorf("ToDate: got %v, %v", d, ok)
	}
	if _, ok := ToDate("nope"); ok {
		t.Error("ToDate invalid: got ok")
	}
	// The library's own toFloat runs isFloat first, and a float with spaces
	// around it is not one.
	if f := ToFloat("12.5"); f != 12.5 {
		t.Errorf("ToFloat: got %v", f)
	}
	if f := ToFloat(" 12.5 "); !math.IsNaN(f) {
		t.Errorf("ToFloat spaces: got %v", f)
	}
	if f := ToFloat("nope"); !math.IsNaN(f) {
		t.Errorf("ToFloat invalid: got %v", f)
	}
	if i := ToInt("42"); i != 42 {
		t.Errorf("ToInt: got %v", i)
	}
	if i := ToInt("ff", 16); i != 255 {
		t.Errorf("ToInt radix: got %v", i)
	}
	if i := ToInt("nope"); !math.IsNaN(i) {
		t.Errorf("ToInt invalid: got %v", i)
	}
	if !ToBoolean("1", true) {
		t.Error("ToBoolean strict 1")
	}
	if ToBoolean("yes", true) {
		t.Error("ToBoolean strict yes")
	}
	if !ToBoolean("yes") {
		t.Error("ToBoolean loose yes")
	}
	if s := Trim("  foo  "); s != "foo" {
		t.Errorf("Trim: got %q", s)
	}
	if s := Trim("!!foo!!", "!"); s != "foo" {
		t.Errorf("Trim chars: got %q", s)
	}
	if s := Ltrim("  foo  "); s != "foo  " {
		t.Errorf("Ltrim: got %q", s)
	}
	if s := Rtrim("  foo  "); s != "  foo" {
		t.Errorf("Rtrim: got %q", s)
	}
	if s := Escape("<a>&'\"</a>"); s != "&lt;a&gt;&amp;&#x27;&quot;&lt;&#x2F;a&gt;" {
		t.Errorf("Escape: got %q", s)
	}
	if s := Unescape("&lt;a&gt;&amp;&#x27;&quot;&lt;&#x2F;a&gt;"); s != "<a>&'\"</a>" {
		t.Errorf("Unescape: got %q", s)
	}
	if s := StripLow("foo\x00bar"); s != "foobar" {
		t.Errorf("StripLow: got %q", s)
	}
	if s := Whitelist("a-b-c", "abc-"); s != "a-b-c" {
		t.Errorf("Whitelist: got %q", s)
	}
	if s := Whitelist("a-b-c", "abc"); s != "abc" {
		t.Errorf("Whitelist no hyphen: got %q", s)
	}
	if s := Blacklist("a-b-c", "-"); s != "abc" {
		t.Errorf("Blacklist: got %q", s)
	}
	if sc := PasswordScore("Abc123!@#"); sc <= 0 {
		t.Errorf("PasswordScore: got %v", sc)
	}
	if len(IsAlphaLocales()) == 0 || len(IBANLocales()) == 0 || len(IsMobilePhoneLocales()) == 0 {
		t.Error("locale lists are empty")
	}
	if Names()[0] != "version" {
		t.Errorf("Names: got %q", Names()[0])
	}
	if Version != "13.15.35" {
		t.Errorf("Version: got %q", Version)
	}
}
