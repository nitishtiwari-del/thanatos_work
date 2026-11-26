/*
 *  Copyright 2014 Paul Querna
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 *
 */

package com.github.pquerna.otp;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.google.zxing.common.BitMatrix;
import com.google.zxing.common.DecoderResult;
import com.google.zxing.qrcode.decoder.Decoder;

import org.junit.jupiter.api.Test;

import java.awt.image.BufferedImage;

/** Tests of keys and the URLs they are made of. */
class KeyTest {

    /** The value of a dark pixel of an image of a key. */
    private static final int DARK = 0;

    /** The value of a light pixel of an image of a key. */
    private static final int LIGHT = 0xFFFF;

    /** The modules of the QR code of the URL {@code otpauth://totp/x}, a dark module per one. */
    private static final String[] SYMBOL_OF_SHORT_URL = {
            "1111111000101010001111111",
            "1000001010111100001000001",
            "1011101000110001001011101",
            "1011101000110100001011101",
            "1011101010010100101011101",
            "1000001000100011001000001",
            "1111111010101010101111111",
            "0000000000011001000000000",
            "1010101001101001000010010",
            "1010110000111100111101001",
            "0001001111001010010100111",
            "1001000100111110101010010",
            "1100011110000011111000011",
            "0010110010010010001101001",
            "1010011010100100111001111",
            "0111110100110001010110001",
            "1001111111001000111111010",
            "0000000010111100100010011",
            "1111111001011011101011111",
            "1000001001001110100010010",
            "1011101011010010111111001",
            "1011101000110011000010000",
            "1011101010100101100010101",
            "1000001000010000101100010",
            "1111111010001001110000011",
    };

    /** The URL of a key whose QR code is written in the alphanumeric mode of the encoder. */
    private static final String ALPHANUMERIC_URL = "18185  234078-4754-46- 6927 9 498 -77+-+";

    /** The modules of the QR code of {@link #ALPHANUMERIC_URL}, a dark module per one. */
    private static final String[] SYMBOL_OF_ALPHANUMERIC_URL = {
            "11111110001010011001101111111",
            "10000010101101101011001000001",
            "10111010101101010111101011101",
            "10111010110000001001001011101",
            "10111010011010011110101011101",
            "10000010011000010100001000001",
            "11111110101010101010101111111",
            "00000000111010111010100000000",
            "10000010100110001100011001110",
            "11111001100001001101011110101",
            "10011010001111111011001001000",
            "00111100010111000011101101001",
            "11011110101011011101101110010",
            "11000000101000001101111000001",
            "01101110001100000011110110100",
            "10011101001000010111100100001",
            "00011110111000001101000111110",
            "10111101101001100101000110010",
            "11110110011100010011000111101",
            "10111001111101000111110110111",
            "10011010101110110100111110010",
            "00000000111100100111100010001",
            "11111110000010000010101011110",
            "10000010001100111010100010000",
            "10111010011011100110111111101",
            "10111010001111100111011010010",
            "10111010001011011100001110010",
            "10000010001000001111101001000",
            "11111110110111110001111110110",
    };

    /** The URL of a key whose QR code is written in the numeric mode of the encoder. */
    private static final String NUMERIC_URL = "1234567890123456789012345678901234";

    /** The modules of the QR code of the URL {@code W}, which the encoder masks with mask one. */
    private static final String[] SYMBOL_OF_MASK_ONE_URL = {
            "111111101101001111111",
            "100000100010101000001",
            "101110101111001011101",
            "101110100010001011101",
            "101110100111101011101",
            "100000101001101000001",
            "111111101010101111111",
            "000000000100100000000",
            "101000110010000100101",
            "111000000101011101100",
            "001111100001110111011",
            "100100001001011101100",
            "110101101001111111111",
            "000000001010000000000",
            "111111101100001000100",
            "100000100110100010000",
            "101110100100001000111",
            "101110100101011101100",
            "101110101101110111011",
            "100000100011011101101",
            "111111101111111111111",
    };

    @Test
    void keyAllThere() throws Exception {
        Key k = Key.fromUrl("otpauth://totp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP"
                + "&issuer=Example&algorithm=sha256&digits=8");
        assertEquals("totp", k.type(), "Extracting Type");
        assertEquals("Example", k.issuer(), "Extracting Issuer");
        assertEquals("alice@google.com", k.accountName(), "Extracting Account Name");
        assertEquals("JBSWY3DPEHPK3PXP", k.secret(), "Extracting Secret");
        assertEquals(Algorithm.SHA256, k.algorithm());
        assertEquals(Digits.EIGHT, k.digits());
        assertEquals(30, k.period(), "the period of a key that has none");
        assertEquals(Encoder.DEFAULT, k.encoder());
        assertEquals("otpauth://totp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP"
                + "&issuer=Example&algorithm=sha256&digits=8", k.toString());
        assertEquals(k.toString(), k.url());

        // every parameter of a key, with an algorithm and an encoder in mixed case
        Key all = Key.fromUrl("otpauth://hotp/Issuer:bob?secret=ABCD&issuer=Other"
                + "&period=60&digits=7&algorithm=ShA512&encoder=Steam");
        assertEquals("hotp", all.type());
        assertEquals("Other", all.issuer(), "the issuer of the query wins over the label");
        assertEquals("bob", all.accountName());
        assertEquals("ABCD", all.secret());
        assertEquals(60, all.period());
        assertEquals(Digits.of(7), all.digits());
        assertEquals(7, all.digits().value());
        assertEquals(Algorithm.SHA512, all.algorithm());
        assertEquals(Encoder.STEAM, all.encoder());

        // the defaults of the parameters a key does not carry
        Key none = Key.fromUrl("otpauth://totp/bob");
        assertEquals("", none.issuer());
        assertEquals("", none.secret());
        assertEquals(30, none.period());
        assertEquals(Digits.SIX, none.digits());
        assertEquals(Algorithm.SHA1, none.algorithm());
        assertEquals(Encoder.DEFAULT, none.encoder());

        // an unknown algorithm or encoder falls back to the default one
        assertEquals(Algorithm.SHA1, Key.fromUrl("otpauth://totp/x?algorithm=unknown")
                .algorithm());
        assertEquals(Algorithm.MD5, Key.fromUrl("otpauth://totp/x?algorithm=md5").algorithm());
        assertEquals(Algorithm.SHA256, Key.fromUrl("otpauth://totp/x?algorithm=SHA256")
                .algorithm());
        assertEquals(Encoder.DEFAULT, Key.fromUrl("otpauth://totp/x?encoder=steamy").encoder());
        assertEquals(Encoder.STEAM, Key.fromUrl("otpauth://totp/x?encoder=STEAM").encoder());

        // numbers are read the way strconv.ParseUint reads them: no sign, no overflow
        assertEquals(5, Key.fromUrl("otpauth://totp/x?period=05").period());
        assertEquals(30, Key.fromUrl("otpauth://totp/x?period=+5").period());
        assertEquals(30, Key.fromUrl("otpauth://totp/x?period=%2B5").period(),
                "a sign is not permitted, escaped or not");
        assertEquals(Digits.SIX, Key.fromUrl("otpauth://totp/x?digits=%2B8").digits());
        assertEquals(30, Key.fromUrl("otpauth://totp/x?period= 5").period());
        assertEquals(30, Key.fromUrl("otpauth://totp/x?period=5x").period());
        assertEquals(30, Key.fromUrl("otpauth://totp/x?period=").period());
        assertEquals(30, Key.fromUrl("otpauth://totp/x?period=18446744073709551616").period());
        assertEquals(-1L, Key.fromUrl("otpauth://totp/x?period=18446744073709551615").period(),
                "an unsigned period keeps all of its 64 bits");
        assertEquals(Digits.of(-1L),
                Key.fromUrl("otpauth://totp/x?digits=18446744073709551615").digits());
        assertEquals(Digits.SIX, Key.fromUrl("otpauth://totp/x?digits=-6").digits());
        assertEquals(Digits.of(0), Key.fromUrl("otpauth://totp/x?digits=0").digits());

        // the first value of a repeated parameter is the one that counts
        assertEquals(Digits.EIGHT, Key.fromUrl("otpauth://totp/x?digits=8&digits=6").digits());
        assertEquals("first", Key.fromUrl("otpauth://totp/x?secret=first&secret=second")
                .secret());

        // query values are decoded, with a plus standing for a space
        assertEquals("a b", Key.fromUrl("otpauth://totp/x?secret=a+b").secret());
        assertEquals("a b", Key.fromUrl("otpauth://totp/x?secret=a%20b").secret());
        assertEquals("%41", Key.fromUrl("otpauth://totp/x?secret=%2541").secret());
        assertEquals("", Key.fromUrl("otpauth://totp/x?secret").secret(),
                "a parameter without a value is empty");
        assertEquals("A", Key.fromUrl("otpauth://totp/x?=v&secret=A").secret());
        assertEquals("A", Key.fromUrl("otpauth://totp/x?;=1&secret=A").secret(),
                "a semicolon ends the parsing of the query, not of the pairs before it");
        assertEquals("", Key.fromUrl("otpauth://totp/x?secret=A;b=c").secret(),
                "a pair with a semicolon in it is dropped");

        // the image of a key, which is a QR code of the URL it was built from
        BufferedImage image = k.image(200, 200);
        assertEquals(BufferedImage.TYPE_USHORT_GRAY, image.getType());
        assertEquals(200, image.getWidth());
        assertEquals(200, image.getHeight());
        assertEquals(k.toString(), decode(image), "the QR code holds the URL of the key");

        Key small = Key.fromUrl("otpauth://totp/x");
        BufferedImage exact = small.image(25, 25);
        assertEquals(DARK, sample(exact, 0, 0));
        assertEquals(DARK, sample(exact, 6, 0));
        assertEquals(LIGHT, sample(exact, 7, 0), "the separator of a detection pattern");
        assertEquals("otpauth://totp/x", decode(exact));

        // every module of the symbol of a short URL, which fits a version two symbol
        assertModules(SYMBOL_OF_SHORT_URL, exact);

        // every module of a symbol the encoder writes in its alphanumeric mode
        assertModules(SYMBOL_OF_ALPHANUMERIC_URL,
                Key.fromUrl(ALPHANUMERIC_URL).image(29, 29));
        assertEquals(ALPHANUMERIC_URL,
                decode(Key.fromUrl(ALPHANUMERIC_URL).image(29, 29)));
        assertModules(SYMBOL_OF_MASK_ONE_URL, Key.fromUrl("W").image(21, 21));

        // the numeric mode of the encoder, which reads a group of characters as Go's Atoi does
        assertEquals("012", decode(Key.fromUrl("+12").image(21, 21)),
                "a leading plus is read as the sign of a number");
        assertEquals("-12", decode(Key.fromUrl("-12").image(21, 21)),
                "a negative number is not one the numeric mode can hold");
        assertEquals(NUMERIC_URL, decode(Key.fromUrl(NUMERIC_URL).image(21, 21)),
                "thirty four digits are the most a version one symbol holds");

        BufferedImage scaled = small.image(75, 75);
        for (int y = 0; y < 75; y++) {
            for (int x = 0; x < 75; x++) {
                assertEquals(sample(scaled, x / 3 * 3, y / 3 * 3), sample(scaled, x, y),
                        "every module is three pixels wide at " + x + "," + y);
            }
        }
        assertEquals("otpauth://totp/x", decode(scaled));
        BufferedImage wide = small.image(80, 80);
        assertEquals(LIGHT, sample(wide, 79, 79), "the image is larger than the symbol");
        assertEquals(LIGHT, sample(wide, 0, 0), "the symbol is centred in the image");
        assertEquals(DARK, sample(wide, 2, 2));

        BufferedImage offset = small.image(207, 33);
        assertEquals(LIGHT, sample(offset, 0, 0));
        assertEquals(DARK, sample(offset, 91, 4), "the symbol is centred in the image");
        assertEquals(LIGHT, sample(offset, 90, 4));
        assertEquals(LIGHT, sample(offset, 91, 3));

        OtpException tooSmall = assertThrows(OtpException.class, () -> small.image(24, 24));
        assertEquals("can not scale barcode to an image smaller than 25x25",
                tooSmall.getMessage());
        assertThrows(OtpException.class, () -> small.image(25, 24));
    }

    @Test
    void keyIssuerOnlyInPath() throws Exception {
        Key k = Key.fromUrl("otpauth://totp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP");
        assertEquals("Example", k.issuer(), "Extracting Issuer");
        assertEquals("alice@google.com", k.accountName(), "Extracting Account Name");

        // the label is split at its first colon, and the rest of it is the account name
        Key twice = Key.fromUrl("otpauth://totp/a:b:c?secret=A");
        assertEquals("a", twice.issuer());
        assertEquals("b:c", twice.accountName());

        Key empty = Key.fromUrl("otpauth://totp/:bob?secret=A");
        assertEquals("", empty.issuer());
        assertEquals("bob", empty.accountName());

        Key decoded = Key.fromUrl("otpauth://totp/Google%3Afoo%40example.com?issuer=Google");
        assertEquals("Google", decoded.issuer());
        assertEquals("foo@example.com", decoded.accountName(),
                "the label is split after it has been decoded");

        Key labelOnly = Key.fromUrl("otpauth://totp/Google%3Afoo%40example.com");
        assertEquals("Google", labelOnly.issuer(), "the issuer of the label is the fallback");

        Key blank = Key.fromUrl("otpauth://totp/?secret=A");
        assertEquals("", blank.issuer());
        assertEquals("", blank.accountName());

        Key hostOnly = Key.fromUrl("otpauth://totp?secret=A");
        assertEquals("", hostOnly.accountName(), "a key without a path has no account name");
        assertEquals("totp", hostOnly.type());

        Key issuerWins = Key.fromUrl("otpauth://totp/Label:bob?issuer=Query");
        assertEquals("Query", issuerWins.issuer());
        Key emptyIssuer = Key.fromUrl("otpauth://totp/Label:bob?issuer=");
        assertEquals("Label", emptyIssuer.issuer(),
                "an empty issuer in the query leaves the label to answer");

        // the type is the host of the URL, with the case it was written in
        assertEquals("HOTP", Key.fromUrl("otpauth://HOTP/x").type());
        assertEquals("host:8080", Key.fromUrl("http://user:pass@host:8080/p?q#f").type());
        assertEquals("", Key.fromUrl("%2Fx").type(), "a URL without an authority has no host");

        // the URL of a key is the URL it was parsed from, with the scheme lower cased
        Key upper = Key.fromUrl("OTPAUTH://totp/x?secret=A");
        assertEquals("OTPAUTH://totp/x?secret=A", upper.toString());
        assertEquals("otpauth://totp/x?secret=A", upper.url());

        Key userinfo = Key.fromUrl("http://user:pass@host:8080/p?q#f");
        assertEquals("http://user:pass@host:8080/p?q#f", userinfo.url());
        assertEquals("p", userinfo.accountName(), "the fragment is not part of the path");

        Key opaque = Key.fromUrl("mailto:alice@example.com");
        assertEquals("", opaque.type(), "the path of an opaque URL is not an authority");
        assertEquals("", opaque.accountName());
        assertEquals("mailto:alice@example.com", opaque.url());

        Key forced = Key.fromUrl("otpauth://totp/x?");
        assertEquals("otpauth://totp/x?", forced.url(), "an empty query keeps its question mark");

        // a path that begins with an escaped slash and has no authority before it
        Key encodedSlash = Key.fromUrl("%2Fx");
        assertEquals("%2Fx", encodedSlash.url());
        assertEquals("x", encodedSlash.accountName());
        Key rootedSlash = Key.fromUrl("/%2Fx");
        assertEquals("/%2Fx", rootedSlash.url());
        assertEquals("/x", rootedSlash.accountName());
        Key dottedSlash = Key.fromUrl("./%2Fx");
        assertEquals("./%2Fx", dottedSlash.url());
        assertEquals(".//x", dottedSlash.accountName());
    }

    @Test
    void keyNoIssuer() throws Exception {
        Key k = Key.fromUrl("otpauth://totp/alice@google.com?secret=JBSWY3DPEHPK3PXP");
        assertEquals("", k.issuer(), "Extracting Issuer");
        assertEquals("alice@google.com", k.accountName(), "Extracting Account Name");

        // the URLs Go refuses, with the message it refuses them with
        assertEquals("parse \"otpauth://totp/x\\n?secret=A\": "
                + "net/url: invalid control character in URL",
                message("otpauth://totp/x\n?secret=A"));
        assertEquals("parse \"otpauth://totp/%zz\": invalid URL escape \"%zz\"",
                message("otpauth://totp/%zz"));
        assertEquals("parse \":foo\": missing protocol scheme", message(":foo"));
        assertEquals("parse \"cache_object:foo/bar\": "
                + "first path segment in URL cannot contain colon",
                message("cache_object:foo/bar"));
        assertEquals("parse \"http://a b.com/\": invalid character \" \" in host name",
                message("http://a b.com/"));
        assertEquals("parse \"http://foo.com:port/\": invalid port \":port\" after host",
                message("http://foo.com:port/"));

        // the quoting of a URL in a message, which is the quoting of a Go string literal
        assertEquals("parse \"otpauth://totp/\u00e9\\x7f\": "
                + "net/url: invalid control character in URL",
                message("otpauth://totp/\u00e9\u007f"),
                "a printable rune is left as it is");
        assertEquals("parse \"otpauth://totp/\\x01x\": net/url: invalid control character in URL",
                message("otpauth://totp/\u0001x"));
        assertEquals("parse \"otpauth://totp/\\u0085\\x7f\": "
                + "net/url: invalid control character in URL",
                message("otpauth://totp/\u0085\u007f"));
        assertEquals("parse \"otpauth://totp/\uD83D\uDE00\\x7f\": "
                + "net/url: invalid control character in URL",
                message("otpauth://totp/\uD83D\uDE00\u007f"));
        assertEquals("parse \"otpauth://totp/\\U0001d173\\x7f\": "
                + "net/url: invalid control character in URL",
                message("otpauth://totp/\uD834\uDD73\u007f"));
        assertEquals("parse \"otpauth://totp/x\\x7f\\\"\\\\\": "
                + "net/url: invalid control character in URL",
                message("otpauth://totp/x\u007f\"\\"));

        // the hosts in brackets Go takes for IP literals, and what it makes of them
        assertEquals("[::1]", Key.fromUrl("http://[::1]/").type());
        assertEquals("[::1]:80", Key.fromUrl("http://[::1]:80/").type());
        assertEquals("[::ffff:1.2.3.4]", Key.fromUrl("http://[::ffff:1.2.3.4]/").type());
        Key zone = Key.fromUrl("http://[fe80::1%25en0]:80/");
        assertEquals("[fe80::1%en0]:80", zone.type());
        assertEquals("http://[fe80::1%25en0]:80/", zone.url(),
                "the percent of a zone is escaped again");

        assertEquals("parse \"http://[1.2.3.4]/\": invalid IP-literal",
                message("http://[1.2.3.4]/"), "an IPv4 address does not belong in brackets");
        assertEquals("parse \"http://a[::1]/\": invalid IP-literal", message("http://a[::1]/"));
        assertEquals("parse \"http://[::1\": missing ']' in host", message("http://[::1"));
        assertEquals("parse \"http://[]/\": invalid host: ParseAddr(\"\"): unable to parse IP",
                message("http://[]/"));
        assertEquals("parse \"http://[12345::]/\": invalid host: ParseAddr(\"12345::\"): "
                + "each group must have 4 or less digits (at \"12345::\")",
                message("http://[12345::]/"));
        assertEquals("parse \"http://[1:2:3:4:5:6:7]/\": invalid host: "
                + "ParseAddr(\"1:2:3:4:5:6:7\"): address string too short",
                message("http://[1:2:3:4:5:6:7]/"));
        assertEquals("parse \"http://[1::2::3]/\": invalid host: ParseAddr(\"1::2::3\"): "
                + "multiple :: in address (at \":3\")", message("http://[1::2::3]/"));
        assertEquals("parse \"http://[::1.2.3]/\": invalid host: ParseAddr(\"::1.2.3\"): "
                + "IPv4 address too short", message("http://[::1.2.3]/"));
        assertEquals("parse \"http://[::01.2.3.4]/\": invalid host: ParseAddr(\"::01.2.3.4\"): "
                + "IPv4 field has octet with leading zero", message("http://[::01.2.3.4]/"));
        assertEquals("parse \"http://[::1.2.3.256]/\": invalid host: "
                + "ParseAddr(\"::1.2.3.256\"): IPv4 field has value >255",
                message("http://[::1.2.3.256]/"));
        assertEquals("parse \"http://[::1]x/\": invalid port \"x\" after host",
                message("http://[::1]x/"));
        assertEquals("parse \"http://a%41b/\": invalid URL escape \"%41\"",
                message("http://a%41b/"),
                "a host may only escape the bytes it cannot hold as they are");
        assertEquals("parse \"http://[1:2:3:4:5:6:7:8:9]/\": invalid host: "
                + "ParseAddr(\"1:2:3:4:5:6:7:8:9\"): trailing garbage after address (at \"9\")",
                message("http://[1:2:3:4:5:6:7:8:9]/"));
        assertEquals("parse \"http://[::1]]/\": invalid host: ParseAddr(\"::1]\"): "
                + "unexpected character, want colon (at \"]\")", message("http://[::1]]/"));
        assertEquals("parse \"http://[fe80::1%25]/\": invalid host: ParseAddr(\"fe80::1%\"): "
                + "zone must be a non-empty string", message("http://[fe80::1%25]/"));
        assertEquals("parse \"http://[::1%25a%2F]/\": invalid URL escape \"%2F\"",
                message("http://[::1%25a%2F]/"),
                "a zone may not escape a byte it could hold as it is");
    }

    @Test
    void keyWithNewLine() throws Exception {
        Key w = Key.fromUrl("otpauth://totp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP\n");
        String sec = w.secret();
        assertEquals("JBSWY3DPEHPK3PXP", sec);

        // the URL of a key is trimmed of the spaces Go's strings.TrimSpace removes, which are
        // the white space of Unicode rather than the one Java trims
        for (String space : new String[] {" ", "\t", "\n", "\u000B", "\f", "\r", "\u0085",
                "\u00a0", "\u1680", "\u2000", "\u2028", "\u2029", "\u202f", "\u205f", "\u3000"}) {
            Key trimmed = Key.fromUrl(space + "otpauth://totp/x?secret=A" + space + space);
            assertEquals("otpauth://totp/x?secret=A", trimmed.toString(),
                    "the URL is trimmed of " + space.codePointAt(0));
            assertEquals("A", trimmed.secret());
        }
        assertEquals("otpauth://totp/x?secret=A\u200b",
                Key.fromUrl("otpauth://totp/x?secret=A\u200b").toString(),
                "a zero width space is not white space");

        // spaces inside a URL are left alone
        Key spaced = Key.fromUrl("otpauth://totp/Issuer:  alice  ?issuer=  Spaced  ");
        assertEquals("otpauth://totp/Issuer:  alice  ?issuer=  Spaced", spaced.toString(),
                "only the spaces at the ends of the URL are trimmed");
        assertEquals("  alice  ", spaced.accountName());
        assertEquals("  Spaced", spaced.issuer());

        assertEquals("otpauth://totp/x?secret=A",
                decode(Key.fromUrl("  otpauth://totp/x?secret=A  ").image(200, 200)),
                "the QR code of a key holds the URL it was trimmed to");

        Key tabbed = Key.fromUrl("otpauth://totp/Issuer:%09bob?secret=%20A%20");
        assertEquals("\tbob", tabbed.accountName(), "an escaped space is not trimmed");
        assertEquals(" A ", tabbed.secret());
    }

    /** Returns the message of the error a URL is refused with. */
    private static String message(String url) {
        OtpException thrown = assertThrows(OtpException.class, () -> Key.fromUrl(url));
        assertNotEquals(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, thrown);
        return thrown.getMessage();
    }

    /** Asserts that an image holds the given modules, one character per module. */
    private static void assertModules(String[] expected, BufferedImage image) {
        for (int y = 0; y < expected.length; y++) {
            StringBuilder row = new StringBuilder();
            for (int x = 0; x < expected.length; x++) {
                row.append(sample(image, x, y) == DARK ? '1' : '0');
            }
            assertEquals(expected[y], row.toString(), "the modules of row " + y);
        }
    }

    /** Returns the value of a pixel of an image of a key. */
    private static int sample(BufferedImage image, int x, int y) {
        return image.getRaster().getSample(x, y, 0);
    }

    /**
     * Reads the content of the QR code an image holds, by taking the modules of the symbol out of
     * the image and handing them to the decoder of ZXing.
     *
     * <p>The symbol is found through the position detection pattern of its top left corner, which
     * is seven modules wide, and the one of its top right corner, which ends the first row of the
     * symbol.</p>
     */
    private static String decode(BufferedImage image) throws Exception {
        int top = -1;
        int left = -1;
        for (int y = 0; y < image.getHeight() && top < 0; y++) {
            for (int x = 0; x < image.getWidth(); x++) {
                if (sample(image, x, y) == DARK) {
                    top = y;
                    left = x;
                    break;
                }
            }
        }
        assertTrue(top >= 0, "the image holds a symbol");
        int run = 0;
        int last = left;
        for (int x = left; x < image.getWidth(); x++) {
            if (sample(image, x, top) == DARK) {
                last = x;
                if (run == x - left) {
                    run++;
                }
            }
        }
        int factor = run / 7;
        int dimension = (last + 1 - left) / factor;
        BitMatrix matrix = new BitMatrix(dimension);
        for (int y = 0; y < dimension; y++) {
            for (int x = 0; x < dimension; x++) {
                if (sample(image, left + x * factor, top + y * factor) == DARK) {
                    matrix.set(x, y);
                }
            }
        }
        DecoderResult result = new Decoder().decode(matrix);
        return result.getText();
    }

    @Test
    void digitsAndAlgorithms() {
        // the shared errors are thrown as themselves, the way Go compares its error values
        assertSame(OtpException.ERR_GENERATE_MISSING_ISSUER,
                OtpException.ERR_GENERATE_MISSING_ISSUER);
        assertEquals("Decoding of secret as base32 failed.",
                OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32.getMessage());
        assertEquals("Input length unexpected",
                OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH.getMessage());
        assertEquals("Issuer must be set", OtpException.ERR_GENERATE_MISSING_ISSUER.getMessage());
        assertEquals("AccountName must be set",
                OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME.getMessage());

        assertEquals("SHA1", Algorithm.SHA1.toString());
        assertEquals("SHA256", Algorithm.SHA256.toString());
        assertEquals("SHA512", Algorithm.SHA512.toString());
        assertEquals("MD5", Algorithm.MD5.toString());
        assertEquals("", Encoder.DEFAULT.toString());
        assertEquals("steam", Encoder.STEAM.toString());

        assertEquals(20, Algorithm.SHA1.hash().getDigestLength());
        assertEquals(32, Algorithm.SHA256.hash().getDigestLength());
        assertEquals(64, Algorithm.SHA512.hash().getDigestLength());
        assertEquals(16, Algorithm.MD5.hash().getDigestLength());
        assertNotEquals(Algorithm.SHA1.hash(), Algorithm.SHA1.hash(),
                "every call gives a hash of its own");

        assertEquals(6, Digits.SIX.length());
        assertEquals(8, Digits.EIGHT.length());
        assertEquals("6", Digits.SIX.toString());
        assertEquals("-1", Digits.of(-1).toString(), "the digits of a key are a signed number");
        assertEquals("000005", Digits.SIX.format(5));
        assertEquals("5", Digits.of(0).format(5));
        assertEquals("3    ", Digits.of(-5).format(3));
        assertEquals("-00007", Digits.SIX.format(-7));
        assertEquals(Digits.SIX, Digits.of(6));
        assertEquals(Digits.SIX.hashCode(), Digits.of(6).hashCode());
        assertNotEquals(Digits.SIX, Digits.EIGHT);
        assertEquals(0, Digits.of(0).value());
    }
}
