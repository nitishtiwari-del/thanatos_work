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
 */

package com.github.pquerna.otp;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.awt.image.BufferedImage;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import org.junit.jupiter.api.Test;

class KeyTest {

    private static final String SAMPLE_URL =
            "otpauth://totp/Example.com:alice@example.com?algorithm=SHA1&digits=6"
                    + "&issuer=Example.com&period=30&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ";

    private static final int LIGHT = 0xFFFF;

    private static final int DARK = 0x0000;

    @Test
    void keyAllThere() throws OtpException {
        Key k = Key.fromUrl("otpauth://totp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP"
                + "&issuer=Example&algorithm=sha256&digits=8");
        assertEquals("totp", k.type(), "Extracting Type");
        assertEquals("Example", k.issuer(), "Extracting Issuer");
        assertEquals("alice@google.com", k.accountName(), "Extracting Account Name");
        assertEquals("JBSWY3DPEHPK3PXP", k.secret(), "Extracting Secret");
        assertEquals(Algorithm.SHA256, k.algorithm());
        assertEquals(Digits.EIGHT, k.digits());
    }

    @Test
    void keyIssuerOnlyInPath() throws OtpException {
        Key k = Key.fromUrl("otpauth://totp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP");
        assertEquals("Example", k.issuer(), "Extracting Issuer");
        assertEquals("alice@google.com", k.accountName(), "Extracting Account Name");
    }

    @Test
    void keyNoIssuer() throws OtpException {
        Key k = Key.fromUrl("otpauth://totp/alice@google.com?secret=JBSWY3DPEHPK3PXP");
        assertEquals("", k.issuer(), "Extracting Issuer");
        assertEquals("alice@google.com", k.accountName(), "Extracting Account Name");
    }

    @Test
    void keyWithNewLine() throws OtpException {
        Key w = Key.fromUrl("otpauth://totp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP\n");
        assertEquals("JBSWY3DPEHPK3PXP", w.secret());
        assertEquals("otpauth://totp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP", w.toString());
    }

    @Test
    void keyTrimsUnicodeWhiteSpace() throws OtpException {
        String url = "otpauth://totp/x?secret=A";
        Key k = Key.fromUrl("\u00a0\u2028 \t" + url + "\u00a0\u3000\r\n");
        assertEquals(url, k.toString());
        assertEquals("totp", k.type());
        assertEquals("A", k.secret());
    }

    @Test
    void labelParsing() throws OtpException {
        Key twoColons = Key.fromUrl("otpauth://totp/a:b:c?secret=A");
        assertEquals("a", twoColons.issuer());
        assertEquals("b:c", twoColons.accountName());

        Key doubleSlash = Key.fromUrl("otpauth://totp//a:b?secret=A");
        assertEquals("/a", doubleSlash.issuer());
        assertEquals("b", doubleSlash.accountName());

        Key emptyIssuerParameter = Key.fromUrl("otpauth://totp/Example:alice?issuer=");
        assertEquals("Example", emptyIssuerParameter.issuer());
        assertEquals("alice", emptyIssuerParameter.accountName());

        Key issuerParameter = Key.fromUrl("otpauth://totp/Label:alice?issuer=Other");
        assertEquals("Other", issuerParameter.issuer());

        Key noLabel = Key.fromUrl("otpauth://totp/?secret=A");
        assertEquals("", noLabel.issuer());
        assertEquals("", noLabel.accountName());
    }

    @Test
    void numericParameters() throws OtpException {
        Key wide = Key.fromUrl("otpauth://totp/x?digits=4294967302&period=4294967302");
        assertEquals(4294967302L, wide.digits().value());
        assertEquals(4294967302L, wide.period());

        Key unsignedLimits = Key.fromUrl(
                "otpauth://totp/x?digits=18446744073709551615&period=18446744073709551615");
        assertEquals(-1L, unsignedLimits.digits().value());
        assertEquals(-1L, unsignedLimits.period());

        Key tooLarge = Key.fromUrl(
                "otpauth://totp/x?digits=18446744073709551616&period=18446744073709551616");
        assertEquals(Digits.SIX, tooLarge.digits());
        assertEquals(30L, tooLarge.period());

        Key signed = Key.fromUrl("otpauth://totp/x?digits=%2B8&period=%2B60");
        assertEquals(Digits.SIX, signed.digits());
        assertEquals(30L, signed.period());

        Key leadingZeroes = Key.fromUrl("otpauth://totp/x?digits=008&period=060");
        assertEquals(Digits.EIGHT, leadingZeroes.digits());
        assertEquals(60L, leadingZeroes.period());

        Key empty = Key.fromUrl("otpauth://totp/x?digits=&period=");
        assertEquals(Digits.SIX, empty.digits());
        assertEquals(30L, empty.period());
    }

    @Test
    void queryParameters() throws OtpException {
        Key repeated = Key.fromUrl("otpauth://totp/x?secret=a&secret=b");
        assertEquals("a", repeated.secret());

        Key plus = Key.fromUrl("otpauth://totp/x?secret=a+b");
        assertEquals("a b", plus.secret());

        Key semicolon = Key.fromUrl("otpauth://totp/x?secret=a;b=c&issuer=X");
        assertEquals("", semicolon.secret());
        assertEquals("X", semicolon.issuer());
    }

    @Test
    void algorithmAndEncoderParameters() throws OtpException {
        assertEquals(Algorithm.SHA256, Key.fromUrl("otpauth://totp/x?algorithm=SHA256").algorithm());
        assertEquals(Algorithm.SHA512, Key.fromUrl("otpauth://totp/x?algorithm=sha512").algorithm());
        assertEquals(Algorithm.MD5, Key.fromUrl("otpauth://totp/x?algorithm=Md5").algorithm());
        assertEquals(Algorithm.SHA1, Key.fromUrl("otpauth://totp/x?algorithm=bogus").algorithm());
        assertEquals(Algorithm.SHA1, Key.fromUrl("otpauth://totp/x").algorithm());

        assertEquals(Encoder.STEAM, Key.fromUrl("otpauth://totp/x?encoder=steam").encoder());
        assertEquals(Encoder.STEAM, Key.fromUrl("otpauth://totp/x?encoder=STEAM").encoder());
        assertEquals(Encoder.DEFAULT, Key.fromUrl("otpauth://totp/x?encoder=steamy").encoder());
        assertEquals(Encoder.DEFAULT, Key.fromUrl("otpauth://totp/x").encoder());
        assertEquals("", Encoder.DEFAULT.toString());
        assertEquals("steam", Encoder.STEAM.toString());
    }

    @Test
    void urlAccessors() throws OtpException {
        assertEquals("TOTP", Key.fromUrl("otpauth://TOTP/x?secret=A").type());
        assertEquals("host:8080", Key.fromUrl("otpauth://host:8080/p?secret=A").type());

        assertEquals("otpauth:%2F/%20?secret=X", Key.fromUrl("otpauth:/%2F ?secret=X").url());
        assertEquals("otpauth://@host/p?secret=A", Key.fromUrl("otpauth://@host/p?secret=A").url());
        assertEquals("otpauth://h/p?", Key.fromUrl("otpauth://h/p?").url());
        assertEquals("otpauth://h/p#frag", Key.fromUrl("otpauth://h/p#frag").url());
        assertEquals(SAMPLE_URL, Key.fromUrl(SAMPLE_URL).url());
    }

    @Test
    void malformedUrls() {
        assertEquals("parse \"otpauth://totp/a\\x7fb?secret=A\": net/url: invalid control character in URL",
                parseError("otpauth://totp/a\u007fb?secret=A"));
        // A printable rune is quoted as itself, an unprintable one with an escape.
        assertEquals("parse \"%zz\u00e9x\": invalid URL escape \"%zz\"", parseError("%zz\u00e9x"));
        assertEquals("parse \"%zz\\u0378x\": invalid URL escape \"%zz\"", parseError("%zz\u0378x"));
        assertEquals("parse \"1a:b/c\": first path segment in URL cannot contain colon",
                parseError("1a:b/c"));
        assertEquals("parse \"otpauth://us er@h/p\": net/url: invalid userinfo",
                parseError("otpauth://us er@h/p"));
        assertEquals("parse \"otpauth://totp/a%zz\": invalid URL escape \"%zz\"",
                parseError("otpauth://totp/a%zz"));
    }

    @Test
    void bracketedIpLiterals() throws OtpException {
        assertEquals("[::1]", Key.fromUrl("otpauth://[::1]/p?secret=A").type());
        assertEquals("[fe80::1%en0]:8080",
                Key.fromUrl("otpauth://[fe80::1%25en0]:8080/p?secret=A").type());

        assertEquals("parse \"otpauth://a[b]c/p\": invalid IP-literal", parseError("otpauth://a[b]c/p"));
        assertEquals("parse \"otpauth://[1.2.3.4]/p\": invalid IP-literal",
                parseError("otpauth://[1.2.3.4]/p"));
        assertEquals("parse \"otpauth://[1.02.3.4]/p\": invalid host: ParseAddr(\"1.02.3.4\"): "
                + "IPv4 field has octet with leading zero", parseError("otpauth://[1.02.3.4]/p"));
        assertEquals("parse \"otpauth://[12345::]/p\": invalid host: ParseAddr(\"12345::\"): "
                + "each group must have 4 or less digits (at \"12345::\")",
                parseError("otpauth://[12345::]/p"));
        assertEquals("parse \"otpauth://[fe80::1%25]/p\": invalid host: ParseAddr(\"fe80::1%\"): "
                + "zone must be a non-empty string", parseError("otpauth://[fe80::1%25]/p"));
        assertEquals("parse \"otpauth://[::1.2.3]/p\": invalid host: ParseAddr(\"::1.2.3\"): "
                + "IPv4 address too short", parseError("otpauth://[::1.2.3]/p"));
        assertEquals("parse \"otpauth://[::ffff:1.2.3.256]/p\": invalid host: "
                + "ParseAddr(\"::ffff:1.2.3.256\"): IPv4 field has value >255",
                parseError("otpauth://[::ffff:1.2.3.256]/p"));
    }

    @Test
    void qrImage() throws OtpException {
        Key key = Key.fromUrl(SAMPLE_URL);
        int dimension = symbolDimension(key);

        BufferedImage centred = key.image(dimension + 3, dimension + 3);
        assertEquals(BufferedImage.TYPE_USHORT_GRAY, centred.getType());
        assertEquals(dimension + 3, centred.getWidth());
        assertEquals(dimension + 3, centred.getHeight());
        // One pixel per module, with the left and the top margin rounded down to one pixel, so
        // that the dark corner of the finder pattern starts at (1, 1).
        assertEquals(LIGHT, sample(centred, 0, 0));
        assertEquals(LIGHT, sample(centred, 1, 0));
        assertEquals(LIGHT, sample(centred, 0, 1));
        assertEquals(DARK, sample(centred, 1, 1));
        for (int i = 1; i <= 7; i++) {
            assertEquals(DARK, sample(centred, i, 1), "finder pattern pixel " + i);
            assertEquals(DARK, sample(centred, 1, i), "finder pattern pixel " + i);
        }
        assertEquals(LIGHT, sample(centred, 8, 1));
        assertEquals(LIGHT, sample(centred, 1, 8));

        // The smaller of the two sides decides how many pixels a module gets.
        BufferedImage wide = key.image(dimension * 3, dimension * 2);
        int offsetX = dimension / 2;
        assertEquals(LIGHT, sample(wide, offsetX - 1, 0));
        assertEquals(DARK, sample(wide, offsetX, 0));
        assertEquals(DARK, sample(wide, offsetX + 13, 0));
        assertEquals(LIGHT, sample(wide, offsetX + 14, 0));

        OtpException tooLong = assertThrows(OtpException.class,
                () -> Key.fromUrl("otpauth://totp/" + "9".repeat(6000)).image(2000, 2000));
        assertTrue(tooLong.getMessage().startsWith("No encoding found to encode \"otpauth://totp/999"),
                tooLong.getMessage());
    }

    private static int symbolDimension(Key key) {
        OtpException tooSmall = assertThrows(OtpException.class, () -> key.image(1, 1));
        Matcher matcher = Pattern.compile("can not scale barcode to an image smaller than (\\d+)x(\\d+)")
                .matcher(tooSmall.getMessage());
        assertTrue(matcher.matches(), tooSmall.getMessage());
        assertEquals(matcher.group(1), matcher.group(2));
        int dimension = Integer.parseInt(matcher.group(1));
        assertTrue(dimension >= 21, "a QR code is at least 21 modules wide, not " + dimension);
        return dimension;
    }

    private static int sample(BufferedImage image, int x, int y) {
        return image.getRaster().getSample(x, y, 0);
    }

    private static String parseError(String url) {
        return assertThrows(OtpException.class, () -> Key.fromUrl(url)).getMessage();
    }
}
