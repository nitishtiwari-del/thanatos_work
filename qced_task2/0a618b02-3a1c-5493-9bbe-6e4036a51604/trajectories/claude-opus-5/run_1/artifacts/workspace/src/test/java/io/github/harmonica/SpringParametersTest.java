package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;

/**
 * Tests how the spring constructor treats its parameters: the clamping of illegal values, the
 * machine epsilon thresholds that pick a damping regime, and the spring that does not move at all.
 *
 * <p>The expected values come from the Go original.
 */
class SpringParametersTest {

    /** The machine epsilon the original computes, and with it the width of the critical band. */
    private static final double EPSILON = Math.nextAfter(1.0, 2.0) - 1.0;

    private static final double DELTA_TIME = Spring.fps(60);

    @Test
    void doesNotMoveWithoutAngularFrequency() {
        Spring spring = new Spring(DELTA_TIME, 0.0, 0.5);

        assertArrayEquals(new double[] {3.0, 7.0}, spring.update(3.0, 7.0, 10.0), 0.0);
        assertArrayEquals(new double[] {-20.0, 0.0}, spring.update(-20.0, 0.0, 100.0), 0.0);

        // However long we run it, a spring without angular frequency stays put.
        double pos = 42.0;
        double vel = 13.0;
        for (int i = 0; i < 100; i++) {
            double[] next = spring.update(pos, vel, 0.0);
            pos = next[0];
            vel = next[1];
        }
        assertEquals(42.0, pos, 0.0, "position");
        assertEquals(13.0, vel, 0.0, "velocity");
    }

    @ParameterizedTest
    @ValueSource(doubles = {-0.0, -1e-9, -3.0, -1e9})
    void clampsNegativeAngularFrequenciesToZero(double angularFrequency) {
        Spring spring = new Spring(DELTA_TIME, angularFrequency, 0.5);

        assertArrayEquals(new double[] {3.0, 7.0}, spring.update(3.0, 7.0, 10.0), 0.0);
    }

    @ParameterizedTest
    @ValueSource(doubles = {1e-17, 1e-300, 1.1e-16})
    void doesNotMoveBelowTheMachineEpsilonFrequency(double angularFrequency) {
        Spring spring = new Spring(DELTA_TIME, angularFrequency, 0.5);

        assertArrayEquals(new double[] {0.0, 100.0}, spring.update(0.0, 100.0, 0.0), 0.0);
    }

    @ParameterizedTest
    @ValueSource(doubles = {1e-10, 1e-15})
    void movesFromTheMachineEpsilonFrequencyUp(double angularFrequency) {
        Spring spring = new Spring(DELTA_TIME, angularFrequency, 0.5);

        // Such a slow spring barely accelerates, so the step is the velocity times the time delta.
        double[] got = spring.update(0.0, 100.0, 0.0);
        assertEquals(100.0 * DELTA_TIME, got[0], 1e-6 * 100.0 * DELTA_TIME, "position");
        assertEquals(100.0, got[1], 1e-6, "velocity");
    }

    @Test
    void movesAtExactlyTheMachineEpsilonFrequency() {
        Spring spring = new Spring(DELTA_TIME, EPSILON, 0.5);

        double[] got = spring.update(0.0, 100.0, 0.0);
        assertEquals(1.6666666, got[0], 1e-9, "position");
        assertEquals(100.0, got[1], 1e-9, "velocity");
    }

    @ParameterizedTest
    @ValueSource(doubles = {-0.0, -1e-9, -0.5, -100.0})
    void clampsNegativeDampingRatiosToZero(double dampingRatio) {
        double[] undamped = new Spring(DELTA_TIME, 6.0, 0.0).update(0.0, 0.0, 100.0);

        assertArrayEquals(undamped, new Spring(DELTA_TIME, 6.0, dampingRatio).update(0.0, 0.0, 100.0), 0.0);
    }

    @Test
    void treatsDampingRatiosWithinTheEpsilonBandAsCriticallyDamped() {
        // The band of damping ratios that count as critically damped is one machine epsilon wide on
        // either side of 1, which leaves room for exactly four ratios. The critically damped
        // coefficients ignore the damping ratio entirely, so all four give bit for bit the same
        // motion. At the edge of the band the two neighbouring regimes come within an ulp or so of
        // the critical one, hence the sweep of angular frequencies and the exact comparison.
        double[] band = {1.0 - EPSILON, Math.nextDown(1.0), 1.0, Math.nextUp(1.0)};

        for (int i = 1; i <= 200; i++) {
            double angularFrequency = i * 0.01;
            double[] critical = new Spring(DELTA_TIME, angularFrequency, 1.0).update(0.0, 100.0, 100.0);
            for (double dampingRatio : band) {
                assertArrayEquals(
                        critical,
                        new Spring(DELTA_TIME, angularFrequency, dampingRatio).update(0.0, 100.0, 100.0),
                        0.0,
                        "damping ratio " + dampingRatio + " at angular frequency " + angularFrequency);
            }
        }
    }

    @Test
    void leavesTheEpsilonBandWellBeforeOneAndOneTenMillionth() {
        // A damping ratio a ten millionth away from 1 already selects the over- and the
        // under-damped regime, which move measurably differently from the critical one.
        assertEquals(0.46788397985095287, new Spring(DELTA_TIME, 6.0, 1.0).update(0.0, 0.0, 100.0)[0], 1e-9 * 0.47);
        assertEquals(
                0.46788397684125016,
                new Spring(DELTA_TIME, 6.0, 1.0 + 1e-7).update(0.0, 0.0, 100.0)[0],
                1e-9 * 0.47);
        assertEquals(
                0.4678839828670789,
                new Spring(DELTA_TIME, 6.0, 1.0 - 1e-7).update(0.0, 0.0, 100.0)[0],
                1e-9 * 0.47);
    }

    @Test
    void picksTheRegimeByTheDampingRatio() {
        double target = 100.0;
        double underDampedPeak = peak(new Spring(DELTA_TIME, 6.0, 0.2), target);
        double criticalPeak = peak(new Spring(DELTA_TIME, 6.0, 1.0), target);
        double overDampedPeak = peak(new Spring(DELTA_TIME, 6.0, 2.0), target);

        // Only the under-damped spring oscillates, so only it overshoots the target.
        assertTrue(underDampedPeak > target + 1.0, "under-damped peak: " + underDampedPeak);
        assertTrue(criticalPeak <= target, "critical peak: " + criticalPeak);
        assertTrue(overDampedPeak <= target, "over-damped peak: " + overDampedPeak);

        // And the critically damped spring reaches equilibrium faster than the over-damped one.
        assertTrue(
                after60Frames(new Spring(DELTA_TIME, 6.0, 1.0), target)
                        > after60Frames(new Spring(DELTA_TIME, 6.0, 2.0), target),
                "the critically damped spring should be the faster one");
    }

    private static double peak(Spring spring, double target) {
        double pos = 0.0;
        double vel = 0.0;
        double peak = 0.0;
        for (int i = 0; i < 600; i++) {
            double[] next = spring.update(pos, vel, target);
            pos = next[0];
            vel = next[1];
            peak = Math.max(peak, pos);
        }
        return peak;
    }

    private static double after60Frames(Spring spring, double target) {
        double pos = 0.0;
        double vel = 0.0;
        for (int i = 0; i < 60; i++) {
            double[] next = spring.update(pos, vel, target);
            pos = next[0];
            vel = next[1];
        }
        return pos;
    }
}
