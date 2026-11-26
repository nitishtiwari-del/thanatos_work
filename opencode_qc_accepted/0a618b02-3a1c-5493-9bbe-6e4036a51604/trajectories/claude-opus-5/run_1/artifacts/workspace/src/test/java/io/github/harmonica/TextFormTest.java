package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

/**
 * Tests the text form of the values, which is the one Go's {@code fmt} gives
 * the structs this library was ported from.
 */
class TextFormTest {

    @Test
    void pointsAndVectorsPrintTheirCoordinates() {
        assertEquals("{1 2 3}", new Point(1, 2, 3).toString());
        assertEquals("{1 2 3}", new Vector(1, 2, 3).toString());
        assertEquals("{0 -9.81 0}", new Point(0, -9.81, 0).toString());
        assertEquals("{0 -9.81 0}", Projectile.GRAVITY.toString());
        assertEquals("{0 9.81 0}", Projectile.TERMINAL_GRAVITY.toString());
        assertEquals("{-1.5 2.25 -3.75}", new Point(-1.5, 2.25, -3.75).toString());
        assertEquals("{0.016666666 0.3333333333333333 1.5e-07}",
                new Vector(Spring.fps(60), 1.0 / 3.0, 1.5e-7).toString());
    }

    @Test
    void zerosAndNonNumbersKeepTheirSign() {
        assertEquals("{0 -0 0}", new Point(0.0, -0.0, 0.0).toString());
        assertEquals("{NaN +Inf -Inf}",
                new Point(Double.NaN, Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY).toString());
        assertEquals("{NaN +Inf -Inf}",
                new Vector(Double.NaN, Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY).toString());
    }

    @ParameterizedTest(name = "{1}")
    @CsvSource(delimiter = '|', value = {
        "0.0           | 0",
        "-0.0          | -0",
        "1.0           | 1",
        "-1.0          | -1",
        "0.5           | 0.5",
        "9.81          | 9.81",
        "60.0          | 60",
        "100000.0      | 100000",
        "999999.0      | 999999",
        "999999.5      | 999999.5",
        "1000000.0     | 1e+06",
        "1234567.0     | 1.234567e+06",
        "123456.7      | 123456.7",
        "123456789.0   | 1.23456789e+08",
        "1e15          | 1e+15",
        "1e20          | 1e+20",
        "1e21          | 1e+21",
        "1e100         | 1e+100",
        "0.0001        | 0.0001",
        "0.00012345    | 0.00012345",
        "0.00009999    | 9.999e-05",
        "0.00001       | 1e-05",
        "1.5e-7        | 1.5e-07",
        "-1e-100       | -1e-100",
        "0.1           | 0.1",
        "16.666666     | 16.666666",
        "4.9e-324      | 5e-324",
        "1e-323        | 1e-323",
        "1.7976931348623157e308 | 1.7976931348623157e+308",
        "2.2250738585072014e-308 | 2.2250738585072014e-308",
        "0.3333333333333333 | 0.3333333333333333",
    })
    void coordinatesPrintAsTheShortestDecimalThatRoundTrips(double value, String text) {
        assertEquals("{" + text + " 1 -2}", new Point(value, 1, -2).toString());
        assertEquals("{1 " + text + " -2}", new Vector(1, value, -2).toString());
    }

    @Test
    void projectilesPrintLikeAPointerToAStruct() {
        assertEquals("&{{0 0 0} {5 0 0} {0 9.81 0} 0.016666666}",
                new Projectile(Spring.fps(60), new Point(0, 0, 0), new Vector(5, 0, 0),
                        Projectile.TERMINAL_GRAVITY).toString());
        assertEquals("&{{-1.5 100000 1e-05} {0 0 0} {0 0 0} 1}",
                new Projectile(1, new Point(-1.5, 100000, 1e-5), new Vector(0, 0, 0),
                        new Vector(0, 0, 0)).toString());
        assertEquals("&{{1.5 -2.25 NaN} {1e+21 0.0001 +Inf} {-0 0.3333333333333333 1e-05} 0.25}",
                new Projectile(0.25,
                        new Point(1.5, -2.25, Double.NaN),
                        new Vector(1e21, 0.0001, Double.POSITIVE_INFINITY),
                        new Vector(-0.0, 1.0 / 3.0, 1e-5)).toString());
    }

    @Test
    void projectileTextFollowsTheMotion() {
        Projectile projectile = new Projectile(
                0.5, new Point(0, 0, 0), new Vector(1, 2, 3), new Vector(0, 0, 0));
        assertEquals("&{{0 0 0} {1 2 3} {0 0 0} 0.5}", projectile.toString());
        projectile.update();
        assertEquals("&{{0.5 1 1.5} {1 2 3} {0 0 0} 0.5}", projectile.toString());
    }
}
