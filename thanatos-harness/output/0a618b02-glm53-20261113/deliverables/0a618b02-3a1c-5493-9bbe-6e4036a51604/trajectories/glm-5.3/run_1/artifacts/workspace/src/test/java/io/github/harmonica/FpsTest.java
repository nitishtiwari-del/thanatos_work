package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests {@link Spring#fps(int)} against the semantics of the original
 * {@code FPS(n)}: {@code (time.Second / time.Duration(n)).Seconds()}.
 *
 * <p>The duration arithmetic truncates the whole nanoseconds towards zero, and
 * the conversion of those nanoseconds to seconds is exact, so
 * {@code fps(n) == (double) (1_000_000_000L / n) / 1e9}, bit for bit.
 */
class FpsTest {

    /** The original FPS(n) for a divisor of one billion: exact nanoseconds. */
    private static double want(int n) {
        return (1_000_000_000L / n) / 1.0e9;
    }

    @Test
    void testZeroThrows() {
        // The original panics with a divide by zero; the port throws.
        assertThrows(ArithmeticException.class, () -> Spring.fps(0));
    }

    @Test
    void testOneAndMinusOne() {
        assertEquals(1.0, Spring.fps(1), 0.0);
        assertEquals(-1.0, Spring.fps(-1), 0.0);
        assertTrue(Double.doubleToRawLongBits(Spring.fps(1)) == Double.doubleToRawLongBits(1.0));
        assertTrue(Double.doubleToRawLongBits(Spring.fps(-1)) == Double.doubleToRawLongBits(-1.0));
    }

    @Test
    void testDivisorsOfOneBillion() {
        int[] divisors = {2, 4, 5, 8, 10, 16, 20, 25, 32, 40, 50, 64, 100, 125, 128, 200, 250,
            256, 320, 400, 500, 512, 625, 1000, 1250, 2000, 2500, 3125, 5000, 10000, 12500,
            20000, 25000, 50000, 100000, 125000, 200000, 250000, 500000, 1000000, 2000000,
            2500000, 5000000, 10000000, 12500000, 20000000, 50000000, 100000000, 125000000,
            250000000, 500000000, 1000000000};
        for (int n : divisors) {
            assertEquals(want(n), Spring.fps(n), 0.0, n + " frames per second");
            assertEquals(want(-n), Spring.fps(-n), 0.0, -n + " frames per second");
        }
    }

    @Test
    void testNonDivisorsTruncateTowardZero() {
        int[] rates = {3, 6, 7, 9, 11, 12, 13, 14, 17, 18, 19, 21, 22, 23, 29, 30, 31, 37, 60,
            61, 90, 99, 120, 123, 144, 240, 365, 500 + 1, 999, 1234, 9999, 12345, 123456,
            999999, 1234567, 12345678, 99999999, 123456789, 999999999};
        for (int n : rates) {
            assertEquals(want(n), Spring.fps(n), 0.0, n + " frames per second");
            // Truncation is towards zero, so the magnitude of a negative rate's
            // nanoseconds is the same as the positive rate's.
            assertEquals(want(-n), Spring.fps(-n), 0.0, -n + " frames per second");
        }
    }

    @Test
    void testRatesAboveOneBillion() {
        // The whole nanoseconds truncate to zero; the result is +0.0.
        int[] rates = {1000000001, 1500000000, 1999999999, Integer.MAX_VALUE};
        for (int n : rates) {
            assertEquals(0.0, Spring.fps(n), 0.0);
            assertEquals(0x0L, Double.doubleToRawLongBits(Spring.fps(n)),
                    "fps(" + n + ") must be positive zero");
        }
    }

    @Test
    void testRatesBelowMinusOneBillion() {
        // Truncation towards zero gives zero nanoseconds, and zero nanoseconds
        // convert to +0.0 seconds, not -0.0.
        int[] rates = {-1000000001, -1500000000, -1999999999, Integer.MIN_VALUE};
        for (int n : rates) {
            assertEquals(0.0, Spring.fps(n), 0.0);
            assertEquals(0x0L, Double.doubleToRawLongBits(Spring.fps(n)),
                    "fps(" + n + ") must be positive zero");
        }
    }

    @Test
    void testJustBelowOneBillion() {
        // The largest rates that still give at least one nanosecond per frame.
        assertEquals(1.0e-9, Spring.fps(1000000000), 0.0);
        assertEquals(-1.0e-9, Spring.fps(-999999999), 0.0);
        assertEquals(1.0e-9, Spring.fps(999999999), 0.0);
        assertEquals(-1.0e-9, Spring.fps(-1000000000), 0.0);
        assertEquals(0.0, Spring.fps(1000000001), 0.0);
        assertEquals(0.0, Spring.fps(-1000000001), 0.0);
    }

    @Test
    void testExactConversionOfNanosecondsToSeconds() {
        // Rates whose whole nanoseconds do not convert exactly through a
        // multiplication by 1e-9: only the exact division is correct.
        int[] rates = {6, 7, 9, 11, 12, 14, 17, 18, 19, 21, 22, 23, 29, 31, 37, 41, 43, 47,
            53, 59, 61, 67, 71, 73, 79, 83, 89, 97, 101, 103, 107, 109, 113};
        for (int n : rates) {
            long nanos = 1_000_000_000L / n;
            // The exact conversion: the correctly rounded value of nanos/1e9.
            double expected = nanos / 1.0e9;
            assertEquals(expected, Spring.fps(n), 0.0, n + " frames per second");
            assertEquals(-expected, Spring.fps(-n), 0.0, -n + " frames per second");
        }
    }

    @Test
    void testEverySmallRate() {
        for (int n = -200; n <= 200; n++) {
            if (n == 0) {
                continue;
            }
            assertEquals(want(n), Spring.fps(n), 0.0, n + " frames per second");
        }
    }

    @Test
    void testTypicalFrameRates() {
        assertEquals(1.0 / 60.0 * 1.0, 1.0 / 60.0, 0.0);
        // 60 fps is the canonical example.
        assertEquals(16666666 / 1.0e9, Spring.fps(60), 0.0);
        assertEquals(33333333 / 1.0e9, Spring.fps(30), 0.0);
        assertEquals(8333333 / 1.0e9, Spring.fps(120), 0.0);
        assertEquals(6944444 / 1.0e9, Spring.fps(144), 0.0);
        assertEquals(1000000000L / 1 / 1.0e9, Spring.fps(1), 0.0);
    }
}
