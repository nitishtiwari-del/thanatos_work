/*
 * Copyright 2014 Paul Querna
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package com.github.pquerna.otp;

import com.google.zxing.BinaryBitmap;
import com.google.zxing.MultiFormatReader;
import com.google.zxing.LuminanceSource;
import com.google.zxing.Result;
import com.google.zxing.common.HybridBinarizer;
import com.google.zxing.RGBLuminanceSource;
import org.junit.jupiter.api.Test;

import java.awt.image.BufferedImage;

import static org.junit.jupiter.api.Assertions.assertDoesNotThrow;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertNotSame;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

/**
 * Tests for {@link Key}, the parsed form of an {@code otpauth://} URL.
 */
class KeyTest {

    @Test
    void keyAllThere() {
        Key key = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/Example.com:alice@example.com?algorithm=SHA1&digits=12"
                        + "&issuer=Example.com&period=30&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals("totp", key.type());
        assertEquals("Example.com", key.issuer());
        assertEquals("alice@example.com", key.accountName());
        assertEquals("GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", key.secret());
        assertEquals(30L, key.period());
        assertEquals(Digits.of(12), key.digits());
        assertEquals("12", key.digits().toString());
        assertEquals(Algorithm.SHA1, key.algorithm());
        assertEquals(Encoder.DEFAULT, key.encoder());
        assertEquals("", key.encoder().toString());
        assertEquals("otpauth://totp/Example.com:alice@example.com?algorithm=SHA1&digits=12"
                + "&issuer=Example.com&period=30&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", key.url());

        // The URL of a key with everything in it round trips through its own
        // string form, and its image is a 16 bit grayscale QR code.
        Key again = assertDoesNotThrow(() -> Key.fromUrl(key.url()));
        assertEquals(key.url(), again.url());
        assertEquals(key.secret(), again.secret());
        BufferedImage image = assertDoesNotThrow(() -> key.image(200, 200));
        assertEquals(BufferedImage.TYPE_USHORT_GRAY, image.getType());
        assertEquals(200, image.getWidth());
        assertEquals(200, image.getHeight());
    }

    @Test
    void keyIssuerOnlyInPath() {
        Key key = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/Example.com:alice@example.com?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals("Example.com", key.issuer());
        assertEquals("alice@example.com", key.accountName());
        assertEquals("totp", key.type());
        assertEquals(30L, key.period());
        assertEquals(Digits.SIX, key.digits());
        assertEquals(Algorithm.SHA1, key.algorithm());
        assertEquals(Encoder.DEFAULT, key.encoder());
    }

    @Test
    void keyNoIssuer() {
        Key key = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/alice@example.com?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals("", key.issuer());
        assertEquals("alice@example.com", key.accountName());
        assertEquals(30L, key.period());
        assertEquals(Digits.SIX, key.digits());
    }

    @Test
    void keyWithNewLine() {
        // Leading and trailing white space is trimmed before parsing, and the
        // trimmed URL is what the key keeps as its string form.
        Key key = assertDoesNotThrow(() -> Key.fromUrl(
                "\notpauth://totp/Example.com:alice@example.com?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ\r\n"));
        assertEquals("Example.com", key.issuer());
        assertEquals("alice@example.com", key.accountName());
        assertEquals("otpauth://totp/Example.com:alice@example.com"
                + "?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", key.url());
        assertEquals("otpauth://totp/Example.com:alice@example.com"
                + "?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", key.toString());
    }

    @Test
    void keyFromUrlRejectsMalformedUrls() {
        // A control character anywhere in the URL is rejected, and the error
        // quotes the URL with Go's strconv.Quote.
        OtpException e = assertThrows(OtpException.class, () -> Key.fromUrl("ot\npauth://x"));
        assertEquals("parse \"ot\\npauth://x\": net/url: invalid control character in URL",
                e.getMessage());
        OtpException e2 = assertThrows(OtpException.class, () -> Key.fromUrl("otpauth://tot\np/a?secret=AAA"));
        assertEquals("parse \"otpauth://tot\\np/a?secret=AAA\": net/url: invalid control character in URL",
                e2.getMessage());
        // A bracketed host without a closing bracket is rejected.
        OtpException e3 = assertThrows(OtpException.class, () -> Key.fromUrl("http://[::1"));
        assertEquals("parse \"http://[::1\": missing ']' in host", e3.getMessage());
        // An empty URL is accepted, as Go's url.Parse accepts it.
        Key empty = assertDoesNotThrow(() -> Key.fromUrl(""));
        assertEquals("", empty.url());
        assertEquals("", empty.type());
        assertEquals("", empty.secret());
        assertEquals("", empty.accountName());
        assertEquals("", empty.issuer());
        assertEquals(30L, empty.period());
        assertEquals(Digits.SIX, empty.digits());
        assertEquals(Algorithm.SHA1, empty.algorithm());
        // An opaque URL keeps its scheme only.
        Key opaque = assertDoesNotThrow(() -> Key.fromUrl("Example.com:alice@example.com"));
        assertEquals("example.com:alice@example.com", opaque.url());
        assertEquals("", opaque.type());
        assertEquals("", opaque.accountName());
        // A URL with a scheme and an authority but no path has no host.
        Key bare = assertDoesNotThrow(() -> Key.fromUrl("otpauth://"));
        assertEquals("otpauth:", bare.url());
        assertEquals("", bare.type());
    }

    @Test
    void keyAccessorsDecodePathAndQuery() {
        Key key = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a:b:c?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals("a", key.issuer());
        assertEquals("b:c", key.accountName());

        // Percent escapes in the path are decoded, but a plus is not.
        Key spaced = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/%20a%20?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals(" a ", spaced.accountName());
        Key plus = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a+b?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals("a+b", plus.accountName());

        // The first value of a repeated query key is the one an accessor sees.
        Key repeated = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?issuer=one&issuer=two&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals("one", repeated.issuer());
        // A query value is fully decoded, including a plus as a space.
        Key queryPlus = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?issuer=a+b&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals("a b", queryPlus.issuer());
        // The issuer in the query wins over the one in the path.
        Key bothIssuers = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/Example.com:a?issuer=Other.com&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals("Other.com", bothIssuers.issuer());
        assertEquals("a", bothIssuers.accountName());
        // A label without a colon has no issuer.
        Key noColon = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/justanaccount?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals("", noColon.issuer());
        assertEquals("justanaccount", noColon.accountName());
    }

    @Test
    void keyNumericParameters() {
        // A period that Go's strconv rejects falls back to thirty seconds.
        Key key = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?period=29&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals(29L, key.period());
        for (String period : new String[]{"+29", "-29", "0x1d", "1_9", " ", "29a", "18446744073709551616"}) {
            Key k = assertDoesNotThrow(() -> Key.fromUrl(
                    "otpauth://totp/a?period=" + period + "&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
            assertEquals(30L, k.period(), "period " + period);
        }
        // The whole unsigned range is accepted.
        Key huge = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?period=18446744073709551615&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        assertEquals(-1L, huge.period());
        assertEquals("18446744073709551615", Long.toUnsignedString(huge.period()));
        // An unknown algorithm or encoder falls back to the defaults, and the
        // match is exact: no trimming and no case folding.
        assertEquals(Algorithm.SHA1, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?algorithm=sha1&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).algorithm());
        assertEquals(Algorithm.SHA256, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?algorithm=SHA256&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).algorithm());
        assertEquals(Algorithm.SHA512, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?algorithm=SHA512&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).algorithm());
        assertEquals(Algorithm.MD5, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?algorithm=MD5&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).algorithm());
        // The algorithm and the encoder are matched with their case folded
        // away, but the surrounding space is not.
        assertEquals(Algorithm.SHA256, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?algorithm=sha256&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).algorithm());
        assertEquals(Algorithm.SHA512, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?algorithm=Sha512&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).algorithm());
        assertEquals(Algorithm.MD5, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?algorithm=md5&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).algorithm());
        assertEquals(Algorithm.SHA1, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?algorithm=%20SHA256&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).algorithm());
        assertEquals(Algorithm.SHA1, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?algorithm=SHA256%20&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).algorithm());
        // The first value of a repeated parameter is the one that counts.
        assertEquals(Algorithm.SHA256, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?algorithm=SHA256&algorithm=MD5"
                        + "&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).algorithm());
        assertEquals(Algorithm.SHA1, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?algorithm=%20SHA1&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).algorithm());
        assertEquals(Encoder.STEAM, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?encoder=steam&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).encoder());
        assertEquals("steam", assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?encoder=steam&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).encoder().toString());
        // The encoder name is matched with its case folded away.
        assertEquals(Encoder.STEAM, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?encoder=STEAM&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).encoder());
        assertEquals(Encoder.STEAM, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?encoder=Steam&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).encoder());
        assertEquals(Encoder.DEFAULT, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?encoder=%20steam&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).encoder());
        // Digits are read the same way as the period.
        assertEquals(Digits.of(8), assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?digits=8&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).digits());
        assertEquals(Digits.SIX, assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?digits=x&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).digits());
    }

    @Test
    void keyImageErrors() {
        Key key = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        // The symbol is 33x33 modules, so anything smaller cannot be scaled.
        OtpException e = assertThrows(OtpException.class, () -> key.image(32, 200));
        assertEquals("can not scale barcode to an image smaller than 33x33", e.getMessage());
        OtpException e2 = assertThrows(OtpException.class, () -> key.image(200, 32));
        assertEquals("can not scale barcode to an image smaller than 33x33", e2.getMessage());
        // The symbol of a longer key is larger still.
        Key long1 = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/Example.com:alice@example.com?algorithm=SHA1&digits=12"
                        + "&issuer=Example.com&period=30&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        OtpException e4 = assertThrows(OtpException.class, () -> long1.image(48, 200));
        assertEquals("can not scale barcode to an image smaller than 49x49", e4.getMessage());
        // Content that no QR code can hold reports Go's error.
        Key huge = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?secret=" + "A".repeat(3000)));
        OtpException e3 = assertThrows(OtpException.class, () -> huge.image(200, 200));
        assertTrue(e3.getMessage().startsWith("No encoding found to encode \"otpauth://totp/a?secret="));
        assertTrue(e3.getMessage().endsWith("\""));
    }

    @Test
    void keyImageScalesAndCenters() {
        Key key = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
        // 200 pixels over 33 modules is a scale of 6, so the symbol is 198
        // pixels wide and centred with one light pixel on either side. Every
        // module of the symbol is 6 pixels wide.
        BufferedImage image = assertDoesNotThrow(() -> key.image(200, 200));
        int light = 0xFFFF;
        int dark = 0x0000;
        for (int y = 0; y < 200; y++) {
            assertEquals(light, image.getRaster().getSample(0, y, 0));
            assertEquals(light, image.getRaster().getSample(199, y, 0));
        }
        // The first module row of the symbol is the top border of a finder
        // pattern: seven dark modules, then the light separator. One module is
        // six pixels wide, so the border runs from pixel 1 to pixel 42.
        for (int x = 1; x <= 42; x++) {
            assertEquals(dark, image.getRaster().getSample(x, 1, 0));
        }
        for (int x = 43; x <= 48; x++) {
            assertEquals(light, image.getRaster().getSample(x, 1, 0));
        }
        // Every module is 6 pixels wide, and the six pixels of one module are
        // all the same.
        for (int x = 1; x < 199; x += 6) {
            int first = image.getRaster().getSample(x, 1, 0);
            for (int i = 1; i < 6; i++) {
                assertEquals(first, image.getRaster().getSample(x + i, 1, 0));
            }
        }
        // Reading the image back with an independent QR decoder gives the key's
        // URL again, whatever the symbol size.
        for (int size : new int[]{33, 66, 200}) {
            BufferedImage scaled = assertDoesNotThrow(() -> key.image(size, size));
            LuminanceSource source = new RGBLuminanceSource(size, size, rgb(scaled));
            BinaryBitmap bitmap = new BinaryBitmap(new HybridBinarizer(source));
            Result result = assertDoesNotThrow(() -> new MultiFormatReader().decode(bitmap));
            assertEquals(key.url(), result.getText());
        }

        // A non-square image scales by the smaller side and is centred.
        BufferedImage wide = assertDoesNotThrow(() -> key.image(300, 33));
        assertEquals(33, wide.getHeight());
        assertEquals(300, wide.getWidth());
        // 33 modules at scale 1 is 33 pixels, centred in 300 leaves 133 light
        // pixels on each side.
        for (int x = 0; x < 133; x++) {
            assertEquals(light, wide.getRaster().getSample(x, 16, 0));
        }
    }

    /**
     * The pixels of a grayscale image as ARGB integers.
     */
    private static int[] rgb(BufferedImage image) {
        int width = image.getWidth();
        int height = image.getHeight();
        int[] pixels = new int[width * height];
        for (int y = 0; y < height; y++) {
            for (int x = 0; x < width; x++) {
                int sample = image.getRaster().getSample(x, y, 0) >> 8;
                pixels[y * width + x] = 0xFF000000 | sample << 16 | sample << 8 | sample;
            }
        }
        return pixels;
    }

    @Test
    void keyTypeAndUrl() {
        // The type is the URL's host: anything may stand there.
        assertEquals("hotp", assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://hotp/a?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).type());
        assertEquals("Totp", assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://Totp/a?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")).type());
        // The URL is Go's URL.String(): the query keeps its order, and a
        // fragment stays.
        Key key = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&algorithm=SHA256#frag"));
        assertEquals("otpauth://totp/a?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&algorithm=SHA256#frag",
                key.url());
        assertEquals("otpauth://totp/a?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ#frag",
                assertDoesNotThrow(() -> Key.fromUrl(
                        "otpauth://totp/a?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ#frag")).toString());
    }

    @Test
    void keyIpLiteralHosts() {
        // A bracketed host is an IP literal; Go's net/netip parses it and the
        // error texts name the address it rejected.
        assertEquals("[::1]", assertDoesNotThrow(() -> Key.fromUrl("http://[::1]/x")).type());
        assertEquals("[1:2:3:4:5:6:7:8]", assertDoesNotThrow(
                () -> Key.fromUrl("http://[1:2:3:4:5:6:7:8]/x")).type());
        assertEquals("[::ffff:1.2.3.4]", assertDoesNotThrow(
                () -> Key.fromUrl("http://[::ffff:1.2.3.4]/x")).type());
        assertEquals("[::]", assertDoesNotThrow(() -> Key.fromUrl("http://[::]/x")).type());
        assertEquals("[0:0:0:0:0:0:0:0]", assertDoesNotThrow(
                () -> Key.fromUrl("http://[0:0:0:0:0:0:0:0]/x")).type());
        assertEquals("[1::]", assertDoesNotThrow(() -> Key.fromUrl("http://[1::]/x")).type());
        assertEquals("[::1]:8080", assertDoesNotThrow(
                () -> Key.fromUrl("http://[::1]:8080/x")).type());
        // A zone is part of the address, and the brackets stay.
        Key zoned = assertDoesNotThrow(() -> Key.fromUrl("http://[fe80::1%25eth0]/x"));
        assertEquals("[fe80::1%eth0]", zoned.type());
        assertEquals("http://[fe80::1%25eth0]/x", zoned.url());
        Key embedded = assertDoesNotThrow(() -> Key.fromUrl("http://[::ffff:1.2.3.4%25z]/x"));
        assertEquals("[::ffff:1.2.3.4%z]", embedded.type());
        // Nine groups leave the eighth one as trailing garbage.
        OtpException tooMany = assertThrows(OtpException.class,
                () -> Key.fromUrl("http://[1:2:3:4:5:6:7:8:9]/x"));
        assertEquals("parse \"http://[1:2:3:4:5:6:7:8:9]/x\": invalid host: "
                + "ParseAddr(\"1:2:3:4:5:6:7:8:9\"): trailing garbage after address "
                + "(at \"9\")", tooMany.getMessage());
        // A group with more than four digits is refused, with the whole
        // address quoted after it.
        OtpException tooBig = assertThrows(OtpException.class,
                () -> Key.fromUrl("http://[12345::]/x"));
        assertEquals("parse \"http://[12345::]/x\": invalid host: "
                + "ParseAddr(\"12345::\"): each group must have 4 or less digits "
                + "(at \"12345::\")", tooBig.getMessage());
        OtpException leading = assertThrows(OtpException.class,
                () -> Key.fromUrl("http://[:1]/x"));
        assertEquals("parse \"http://[:1]/x\": invalid host: ParseAddr(\":1\"): "
                + "each colon-separated field must have at least one digit (at \":1\")",
                leading.getMessage());
        OtpException colon = assertThrows(OtpException.class, () -> Key.fromUrl("http://[:]/x"));
        assertEquals("parse \"http://[:]/x\": invalid host: ParseAddr(\":\"): "
                + "each colon-separated field must have at least one digit (at \":\")",
                colon.getMessage());
        // A single number, an empty address and a too long IPv4 form are all
        // refused with their own texts.
        OtpException number = assertThrows(OtpException.class, () -> Key.fromUrl("http://[0]/x"));
        assertEquals("parse \"http://[0]/x\": invalid host: ParseAddr(\"0\"): "
                + "unable to parse IP", number.getMessage());
        OtpException empty = assertThrows(OtpException.class, () -> Key.fromUrl("http://[]/x"));
        assertEquals("parse \"http://[]/x\": invalid host: ParseAddr(\"\"): "
                + "unable to parse IP", empty.getMessage());
        OtpException long4 = assertThrows(OtpException.class,
                () -> Key.fromUrl("http://[1.2.3.4.5]/x"));
        assertEquals("parse \"http://[1.2.3.4.5]/x\": invalid host: "
                + "ParseAddr(\"1.2.3.4.5\"): IPv4 address too long", long4.getMessage());
        OtpException emptyZone = assertThrows(OtpException.class,
                () -> Key.fromUrl("http://[1:2:3:4:5:6:7:8%25]/x"));
        assertEquals("parse \"http://[1:2:3:4:5:6:7:8%25]/x\": invalid host: "
                + "ParseAddr(\"1:2:3:4:5:6:7:8%\"): zone must be a non-empty string",
                emptyZone.getMessage());
        // An IPv4 address in brackets is not an IP literal.
        OtpException v4 = assertThrows(OtpException.class, () -> Key.fromUrl("http://[1.2.3.4]/x"));
        assertEquals("parse \"http://[1.2.3.4]/x\": invalid IP-literal", v4.getMessage());
        // Text after the closing bracket is a port, and an invalid one.
        OtpException port = assertThrows(OtpException.class, () -> Key.fromUrl("http://[::1]x/x"));
        assertEquals("parse \"http://[::1]x/x\": invalid port \"x\" after host", port.getMessage());
        OtpException port2 = assertThrows(OtpException.class, () -> Key.fromUrl("http://[::1]:x/x"));
        assertEquals("parse \"http://[::1]:x/x\": invalid port \":x\" after host", port2.getMessage());
        // A zone that is not escaped is refused as an escape error.
        OtpException zone = assertThrows(OtpException.class,
                () -> Key.fromUrl("http://[fe80::1%eth0]/x"));
        assertEquals("parse \"http://[fe80::1%eth0]/x\": invalid URL escape \"%et\"",
                zone.getMessage());
        // A missing closing bracket is refused.
        OtpException bracket = assertThrows(OtpException.class, () -> Key.fromUrl("http://[::1/x"));
        assertEquals("parse \"http://[::1/x\": missing ']' in host", bracket.getMessage());
    }

    @Test
    void keyTypeAndUrlSerialization() {
        // The type is the host with its port, and the user name is not part of
        // it. The URL is Go's URL.String(): the user, the host, the port and
        // the path stay as they were written.
        Key full = assertDoesNotThrow(() -> Key.fromUrl("https://user:pass@example.com:8080/p?q=1#f"));
        assertEquals("example.com:8080", full.type());
        assertEquals("https://user:pass@example.com:8080/p?q=1#f", full.url());
        assertEquals("example.com", assertDoesNotThrow(() -> Key.fromUrl(
                "http://user@example.com/")).type());
        assertEquals("example.com:80", assertDoesNotThrow(
                () -> Key.fromUrl("http://example.com:80/")).type());
        assertEquals("example.com:", assertDoesNotThrow(
                () -> Key.fromUrl("http://example.com:/")).type());
        assertEquals("example.com", assertDoesNotThrow(
                () -> Key.fromUrl("http://example.com?q")).type());
        // An empty query is kept, and an empty fragment is dropped.
        assertEquals("otpauth://totp/a?secret=AAA&", assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/a?secret=AAA&")).url());
        assertEquals("otpauth://totp/a?&", assertDoesNotThrow(
                () -> Key.fromUrl("otpauth://totp/a?&")).url());
        assertEquals("otpauth://totp/a?=", assertDoesNotThrow(
                () -> Key.fromUrl("otpauth://totp/a?=")).url());
        assertEquals("otpauth://totp/a", assertDoesNotThrow(
                () -> Key.fromUrl("otpauth://totp/a#")).url());
        // A space in the path is escaped, a plus is not.
        assertEquals("http://example.com/a%20b", assertDoesNotThrow(
                () -> Key.fromUrl("http://example.com/a b")).url());
        assertEquals("http://example.com/a+b", assertDoesNotThrow(
                () -> Key.fromUrl("http://example.com/a+b")).url());
        // A URL without an authority keeps its path, even one that begins with
        // an encoded slash.
        assertEquals("/only/a/path?q=1", assertDoesNotThrow(
                () -> Key.fromUrl("/only/a/path?q=1")).url());
        assertEquals("", assertDoesNotThrow(() -> Key.fromUrl("/only/a/path?q=1")).type());
        assertEquals("http://example.com/%2f", assertDoesNotThrow(
                () -> Key.fromUrl("http://example.com/%2f")).url());
        assertEquals("http://example.com/%2F%61", assertDoesNotThrow(
                () -> Key.fromUrl("http://example.com/%2F%61")).url());
        // A double slash is kept as it is, in the authority and in the path.
        assertEquals("http://example.com//a", assertDoesNotThrow(
                () -> Key.fromUrl("http://example.com//a")).url());
        assertEquals("http://example.com/a//b", assertDoesNotThrow(
                () -> Key.fromUrl("http://example.com/a//b")).url());
        assertEquals("//host/path", assertDoesNotThrow(() -> Key.fromUrl("//host/path")).url());
        assertEquals("host", assertDoesNotThrow(() -> Key.fromUrl("//host/path")).type());
        // The host keeps its case.
        assertEquals("EXAMPLE.com", assertDoesNotThrow(
                () -> Key.fromUrl("http://EXAMPLE.com/X")).type());
    }

    @Test
    void keySharedErrorsAreSingleInstances() {
        // The errors the library shares are single instances compared by
        // identity, exactly as Go compares its errors.
        OtpException secret = OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32;
        OtpException length = OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH;
        OtpException issuer = OtpException.ERR_GENERATE_MISSING_ISSUER;
        OtpException account = OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME;
        assertSame(secret, OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32);
        assertSame(length, OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH);
        assertSame(issuer, OtpException.ERR_GENERATE_MISSING_ISSUER);
        assertSame(account, OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME);
        assertNotSame(secret, length);
        assertEquals("Decoding of secret as base32 failed.", secret.getMessage());
        assertEquals("Input length unexpected", length.getMessage());
        assertEquals("Issuer must be set", issuer.getMessage());
        assertEquals("AccountName must be set", account.getMessage());
    }

    @Test
    void keyWhitespaceIsTrimmed() {
        // Go's strings.TrimSpace removes leading and trailing Unicode white
        // space before the URL is parsed.
        for (String space : new String[]{" ", "\t", "\n", "\r", " ", " "}) {
            Key key = assertDoesNotThrow(() -> Key.fromUrl(
                    space + "otpauth://totp/a?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
            assertEquals("otpauth://totp/a?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", key.url());
        }
    }

    @Test
    void algorithmHashAndToString() {
        assertEquals("SHA1", Algorithm.SHA1.toString());
        assertEquals("SHA256", Algorithm.SHA256.toString());
        assertEquals("SHA512", Algorithm.SHA512.toString());
        assertEquals("MD5", Algorithm.MD5.toString());
        assertEquals("SHA-1", Algorithm.SHA1.hash().getAlgorithm());
        assertEquals("SHA-256", Algorithm.SHA256.hash().getAlgorithm());
        assertEquals("SHA-512", Algorithm.SHA512.hash().getAlgorithm());
        assertEquals("MD5", Algorithm.MD5.hash().getAlgorithm());
        // Every call returns a fresh digest.
        assertNotSame(Algorithm.SHA1.hash(), Algorithm.SHA1.hash());
        assertEquals("DEFAULT", Encoder.DEFAULT.name());
        assertEquals("", Encoder.DEFAULT.toString());
        assertEquals("STEAM", Encoder.STEAM.name());
        assertEquals("steam", Encoder.STEAM.toString());
    }

    @Test
    void digitsEqualityAndFormat() {
        assertEquals(Digits.SIX, Digits.of(6));
        assertEquals(Digits.EIGHT, Digits.of(8));
        assertEquals(6L, Digits.SIX.value());
        assertEquals(8L, Digits.EIGHT.value());
        assertEquals(6, Digits.SIX.length());
        assertEquals("6", Digits.SIX.toString());
        assertEquals("8", Digits.EIGHT.toString());
        assertEquals("0", Digits.of(0).toString());
        assertEquals("10", Digits.of(10).toString());
        // Format zero fills to the digit count, as Go's fmt does.
        assertEquals("755224", Digits.SIX.format(755224));
        assertEquals("0755224", Digits.of(7).format(755224));
        assertEquals("0000755224", Digits.of(10).format(755224));
        assertNotSame(Digits.of(6), Digits.of(8));
        assertNotEquals(Digits.SIX, Digits.EIGHT);
        assertNotEquals(Digits.SIX, null);
        assertNotEquals(Digits.SIX, "6");
        assertEquals(Digits.SIX.hashCode(), Digits.of(6).hashCode());
        assertFalse(Digits.of(6).equals(Digits.of(8)));
    }
}
