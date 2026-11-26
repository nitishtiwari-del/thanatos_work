package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

/**
 * Tests {@link Spring#fps(int)}. The expected values come from the Go original, which divides a one
 * second {@code time.Duration} by the frame count and therefore truncates the frame length to whole
 * nanoseconds: {@code fps(3)} is 0.333333333 rather than a third of a second.
 */
class SpringFpsTest {

    @ParameterizedTest
    @CsvSource({
        "1, 1.0",
        "2, 0.5",
        "3, 0.333333333",
        "4, 0.25",
        "6, 0.166666666",
        "7, 0.142857142",
        "9, 0.111111111",
        "24, 0.041666666",
        "30, 0.033333333",
        "50, 0.02",
        "59, 0.016949152",
        "60, 0.016666666",
        "61, 0.016393442",
        "64, 0.015625",
        "100, 0.01",
        "120, 0.008333333",
        "144, 0.006944444",
        "999, 0.001001001",
        "1000, 0.001",
        "7777, 0.000128584",
        "1000000, 0.000001",
        "123456789, 0.000000008",
        "999999999, 0.000000001",
    })
    void returnsTheFrameLengthInWholeNanoseconds(int frames, double expected) {
        assertEquals(expected, Spring.fps(frames), 0.0, "fps(" + frames + ")");
    }

    @ParameterizedTest
    @CsvSource({"1000000001", "2000000000", "2147483647", "-2147483648"})
    void truncatesToZeroBeyondNanosecondResolution(int frames) {
        assertEquals(0.0, Spring.fps(frames), 0.0, "fps(" + frames + ")");
    }

    @ParameterizedTest
    @CsvSource({
        "-1, -1.0",
        "-2, -0.5",
        "-3, -0.333333333",
        "-60, -0.016666666",
    })
    void negatesTheFrameLengthForNegativeFrameCounts(int frames, double expected) {
        assertEquals(expected, Spring.fps(frames), 0.0, "fps(" + frames + ")");
    }

    @Test
    void throwsWhereTheOriginalPanics() {
        assertThrows(ArithmeticException.class, () -> Spring.fps(0));
    }

    @Test
    void isNotASimpleReciprocal() {
        // 1.0 / 3 is 0.3333333333333333 and 1.0 / 60 is 0.016666666666666666; the original, which
        // works in whole nanoseconds, returns neither.
        assertEquals(0.333333333, Spring.fps(3), 0.0);
        assertEquals(0.016666666, Spring.fps(60), 0.0);
    }
}
