package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

/**
 * Tests the text form of points, vectors and projectiles. The expected strings are the ones Go
 * prints with {@code fmt.Sprint} for the corresponding struct values, which renders every
 * coordinate as the shortest decimal that reads back to it, in Go's {@code %g} layout.
 */
class TextFormTest {

    @Test
    void pointsAndVectorsPrintTheirThreeCoordinatesInBraces() {
        assertEquals("{1 2.5 -3}", new Point(1, 2.5, -3).toString(), "point");
        assertEquals("{1 2.5 -3}", new Vector(1, 2.5, -3).toString(), "vector");
        assertEquals("{0 0 0}", new Point(0, 0, 0).toString(), "origin");
        assertEquals("{0 -9.81 0}", Projectile.GRAVITY.toString(), "gravity");
        assertEquals("{0 9.81 0}", Projectile.TERMINAL_GRAVITY.toString(), "terminal gravity");
    }

    @ParameterizedTest
    @CsvSource(
            quoteCharacter = '"',
            value = {
                "0.0, 0",
                "-0.0, -0",
                "1.0, 1",
                "-1.0, -1",
                "0.5, 0.5",
                "9.81, 9.81",
                "-9.81, -9.81",
                "100000.0, 100000",
                "1000000.0, 1e+06",
                "1000000.5, 1.0000005e+06",
                "16777216.0, 1.6777216e+07",
                "1e20, 1e+20",
                "1e21, 1e+21",
                "0.0001, 0.0001",
                "0.00012345, 0.00012345",
                "1e-5, 1e-05",
                "2.5e-10, 2.5e-10",
                "1e100, 1e+100",
                "1e-100, 1e-100",
                "0.016666666, 0.016666666",
                "0.3333333333333333, 0.3333333333333333",
                "3.141592653589793, 3.141592653589793",
                "1.7976931348623157e308, 1.7976931348623157e+308",
                "4.9e-324, 5e-324",
            })
    void coordinatesPrintLikeGoPrintsFloats(double coordinate, String expected) {
        assertEquals("{" + expected + " 0 0}", new Point(coordinate, 0, 0).toString(), "as x");
        assertEquals("{0 " + expected + " 0}", new Point(0, coordinate, 0).toString(), "as y");
        assertEquals("{0 0 " + expected + "}", new Point(0, 0, coordinate).toString(), "as z");
        assertEquals("{" + expected + " 0 0}", new Vector(coordinate, 0, 0).toString(), "as a component");
    }

    @Test
    void nonFiniteCoordinatesPrintLikeTheyDoInGo() {
        assertEquals(
                "{+Inf -Inf NaN}",
                new Point(Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY, Double.NaN).toString(),
                "point");
        assertEquals(
                "{NaN +Inf -Inf}",
                new Vector(Double.NaN, Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY).toString(),
                "vector");
    }

    @Test
    void projectilesPrintLikeAPointerToTheGoStruct() {
        Projectile projectile = new Projectile(
                Spring.fps(60), new Point(0, 0, 0), new Vector(5, 5, 0), Projectile.TERMINAL_GRAVITY);

        assertEquals("&{{0 0 0} {5 5 0} {0 9.81 0} 0.016666666}", projectile.toString(), "before the first step");

        projectile.update();

        assertEquals(
                "&{{0.08333333 0.08333333 0} {5 5.16349999346 0} {0 9.81 0} 0.016666666}",
                projectile.toString(),
                "after one step");
    }

    @Test
    void projectilesPrintTheirOwnTimeDelta() {
        Projectile projectile = new Projectile(
                0.5, new Point(1e21, Double.NaN, 1e-5), new Vector(-0.0, 1, 2), Projectile.GRAVITY);

        assertEquals("&{{1e+21 NaN 1e-05} {-0 1 2} {0 -9.81 0} 0.5}", projectile.toString());
    }
}
