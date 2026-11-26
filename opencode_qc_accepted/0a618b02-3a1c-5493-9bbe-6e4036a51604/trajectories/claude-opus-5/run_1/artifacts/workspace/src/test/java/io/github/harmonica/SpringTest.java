package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.stream.Stream;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.MethodSource;

/**
 * Tests for the spring: the frame rate helper, the parameter rules and the
 * motion of each damping regime.
 *
 * <p>The expected values come from the original Go implementation and are
 * compared with the tolerance the port is held to.
 */
class SpringTest {

    /** The machine epsilon the spring uses as its threshold. */
    private static final double EPSILON = Math.nextAfter(1.0, 2.0) - 1.0;

    /** Frame lengths of the original, which truncates to whole nanoseconds. */
    private static final double FPS_60 = 0.016666666;
    private static final double FPS_30 = 0.033333333;
    private static final double FPS_144 = 0.006944444;

    private static void assertClose(double expected, double actual, String what) {
        assertEquals(expected, actual, 1e-9 * Math.abs(expected) + 1e-12, what);
    }

    @Test
    void fpsDividesWholeNanoseconds() {
        assertEquals(1.0, Spring.fps(1));
        assertEquals(0.5, Spring.fps(2));
        assertEquals(0.333333333, Spring.fps(3));
        assertEquals(0.142857142, Spring.fps(7));
        assertEquals(0.041666666, Spring.fps(24));
        assertEquals(FPS_30, Spring.fps(30));
        assertEquals(FPS_60, Spring.fps(60));
        assertEquals(0.01, Spring.fps(100));
        assertEquals(0.008333333, Spring.fps(120));
        assertEquals(FPS_144, Spring.fps(144));
        assertEquals(0.001, Spring.fps(1000));
    }

    @Test
    void fpsTruncatesRatherThanRounds() {
        // A nanosecond resolution frame length is not the mathematical 1/n.
        assertNotEquals(1.0 / 60.0, Spring.fps(60));
        assertNotEquals(1.0 / 3.0, Spring.fps(3));
        assertTrue(Spring.fps(7) < 1.0 / 7.0, "the frame length is truncated, so never longer than 1/n");
        assertEquals(1e-9, Spring.fps(999999937), "frame lengths below a nanosecond truncate");
        assertEquals(1e-9, Spring.fps(1000000000));
        assertEquals(0.0, Spring.fps(1000000001));
        assertEquals(0.0, Spring.fps(2000000000));
        assertEquals(0.0, Spring.fps(Integer.MAX_VALUE));
    }

    @Test
    void fpsOfNegativeFrameRates() {
        assertEquals(-1.0, Spring.fps(-1));
        assertEquals(-0.5, Spring.fps(-2));
        assertEquals(-FPS_60, Spring.fps(-60));
        assertEquals(-1e-9, Spring.fps(-1000000000));
        assertEquals(0.0, Spring.fps(Integer.MIN_VALUE));
    }

    @Test
    void fpsOfZeroIsAnArithmeticError() {
        assertThrows(ArithmeticException.class, () -> Spring.fps(0));
    }

    @Test
    void noMotionWithoutAngularFrequency() {
        // Identity coefficients leave position and velocity untouched.
        assertNoMotion(new Spring(FPS_60, 0.0, 0.2));
        assertNoMotion(new Spring(FPS_60, -6.0, 0.2), "negative frequencies are clamped to zero");
        assertNoMotion(new Spring(FPS_60, 1e-17, 0.5));
        assertNoMotion(new Spring(FPS_60, Math.nextDown(EPSILON), 0.5),
                "frequencies below machine epsilon do not move");
    }

    @Test
    void motionStartsAtMachineEpsilon() {
        double[] state = new Spring(FPS_60, EPSILON, 0.5).update(2, 7, 10);
        assertClose(2.116666662, state[0], "position at the epsilon threshold");
        assertClose(7.0, state[1], "velocity at the epsilon threshold");
        assertNotEquals(2.0, state[0], "a frequency of exactly epsilon is not the no-motion case");
    }

    @Test
    void negativeDampingIsClampedToZero() {
        // Clamping makes a negative damping ratio behave exactly like no damping.
        Spring clamped = new Spring(FPS_30, 4.5, -2.0);
        Spring undamped = new Spring(FPS_30, 4.5, 0.0);
        assertArrayEquals(undamped.update(3, 1, 10), clamped.update(3, 1, 10));
        assertArrayEquals(undamped.update(-7.5, 22, -3), clamped.update(-7.5, 22, -3));
    }

    @Test
    void dampingWithinEpsilonOfOneIsCriticallyDamped() {
        // The regime thresholds are one machine epsilon wide, so both
        // neighbours of one are still critically damped. The critical
        // coefficients do not use the damping ratio at all, so a spring built
        // with either neighbour has to behave identically, to the last bit.
        for (double damping : new double[] {Math.nextUp(1.0), Math.nextDown(1.0)}) {
            Spring critical = new Spring(FPS_60, 6.0, 1.0);
            Spring neighbour = new Spring(FPS_60, 6.0, damping);
            assertArrayEquals(critical.update(1, 0, 0), neighbour.update(1, 0, 0),
                    "damping of " + damping + " is critically damped");
            assertArrayEquals(critical.update(0, 1, 0), neighbour.update(0, 1, 0),
                    "damping of " + damping + " is critically damped");
            assertArrayEquals(critical.update(0, 0, 100), neighbour.update(0, 0, 100),
                    "damping of " + damping + " is critically damped");
            assertArrayEquals(critical.update(-4, 12, 7.5), neighbour.update(-4, 12, 7.5),
                    "damping of " + damping + " is critically damped");
        }

        // A critically damped spring is finite: the under-damped formula would
        // divide by a zero angular decay here.
        Spring critical = new Spring(FPS_60, 6.0, 1.0);
        assertTrue(Double.isFinite(critical.update(0, 0, 100)[0]), "critical damping is well defined");
        assertTrue(Double.isFinite(critical.update(0, 0, 100)[1]), "critical damping is well defined");
    }

    @ParameterizedTest(name = "{0}")
    @MethodSource("coefficientProbes")
    void updateAppliesTheRegimeCoefficients(String name, double dt, double w, double z,
            double posPos, double velPos, double posVel, double velVel) {
        Spring spring = new Spring(dt, w, z);

        // With the target at the origin, a unit position and a unit velocity
        // read the four cached coefficients back out of update.
        double[] fromPosition = spring.update(1, 0, 0);
        assertEquals(2, fromPosition.length, "update returns a position and a velocity");
        assertClose(posPos, fromPosition[0], name + ": position from position");
        assertClose(velPos, fromPosition[1], name + ": velocity from position");

        double[] fromVelocity = spring.update(0, 1, 0);
        assertClose(posVel, fromVelocity[0], name + ": position from velocity");
        assertClose(velVel, fromVelocity[1], name + ": velocity from velocity");
    }

    @ParameterizedTest(name = "{0}")
    @MethodSource("steppedRuns")
    void updateAnimatesTowardTheTarget(String name, double dt, double w, double z,
            double pos, double vel, double target, int steps, double expectedPos, double expectedVel) {
        Spring spring = new Spring(dt, w, z);
        double[] state = {pos, vel};
        for (int i = 0; i < steps; i++) {
            state = spring.update(state[0], state[1], target);
        }
        assertClose(expectedPos, state[0], name + ": position after " + steps + " steps");
        assertClose(expectedVel, state[1], name + ": velocity after " + steps + " steps");
    }

    @Test
    void updateWorksInTargetRelativeSpace() {
        Spring spring = new Spring(FPS_60, 6.0, 0.2);
        double[] atOrigin = spring.update(5, 2, 0);
        double[] shifted = spring.update(105, 2, 100);
        assertClose(atOrigin[0] + 100, shifted[0], "position follows the target");
        assertClose(atOrigin[1], shifted[1], "velocity does not depend on the target");
    }

    private static void assertNoMotion(Spring spring) {
        assertNoMotion(spring, "the spring should not move");
    }

    private static void assertNoMotion(Spring spring, String what) {
        assertArrayEquals(new double[] {2.0, 7.0}, spring.update(2, 7, 10), what);
        assertArrayEquals(new double[] {-4.5, 0.0}, spring.update(-4.5, 0, 12.25), what);
    }

    private static Object[] probe(String name, double dt, double w, double z,
            double posPos, double velPos, double posVel, double velVel) {
        return new Object[] {name, dt, w, z, posPos, velPos, posVel, velVel};
    }

    private static Stream<Object[]> coefficientProbes() {
        return Stream.of(
            probe("under-damped", FPS_60, 6.0, 0.2,
                0.9950701049859793, -0.5871786418878043, 0.016310517830216788, 0.955924862193459),
            probe("under-damped, no damping", FPS_30, 4.5, 0.0,
                0.9887710781601995, -0.6724715894569918, 0.03320847355343169, 0.9887710781601995),
            probe("critically damped", FPS_60, 6.0, 1.0,
                0.9953211602014904, -0.5429024312770874, 0.015080623091030206, 0.814353683109128),
            probe("over-damped", FPS_60, 6.0, 2.5,
                0.995742201106286, -0.47137990575789285, 0.01309388627105257, 0.6029256129747088),
            probe("over-damped, heavy", FPS_144, 12.0, 40.0,
                0.9991146744577779, -0.14969950123614273, 0.0010395798696957066, 0.001117999549899483),
            probe("under-damped, large time step", 1.0, 30.0, 0.1,
                -0.004780050367630566, 1.5011214415313126, -0.0016679127128125693, 0.005227425909244847),
            probe("critically damped, large time step", 1.0, 2.0, 1.0,
                0.4060058497098381, -0.5413411329464508, 0.1353352832366127, -0.1353352832366127),
            probe("over-damped, large time step", 1.0, 2.0, 1.5,
                0.5444956660098629, -0.411892687211023, 0.10297317180275578, -0.07334336480667174),
            probe("critically damped at a unit decay", 0.1, 10.0, 1.0,
                0.7357588823428847, -3.6787944117144233, 0.036787944117144235, -1.3877787807814457e-17),
            probe("under-damped a hair below critical", 0.1, 10.0, 1.0 - 1e-9,
                0.7357588822202581, -3.6787944141669526, 0.036787944141669526, 1.2262645630185205e-10),
            probe("over-damped a hair above critical", 0.1, 10.0, 1.0 + 1e-9,
                0.7357588824649934, -3.678794409257578, 0.03678794409254399, -1.2219492306932257e-10),
            probe("under-damped just below critical", 0.1, 10.0, 0.99999,
                0.7357576560731756, -3.6788189371453903, 0.03678818937145391, 1.226281971803107e-06),
            probe("over-damped just above critical", 0.1, 10.0, 1.00001,
                0.7357601086027872, -3.678769886553236, 0.03678769886553254, -1.226247636674269e-06),
            probe("frequency at machine epsilon", FPS_60, EPSILON, 0.5,
                1, -8.21730076736016e-34, 0.016666666, 1));
    }

    private static Object[] run(String name, double dt, double w, double z,
            double pos, double vel, double target, int steps, double expectedPos, double expectedVel) {
        return new Object[] {name, dt, w, z, pos, vel, target, steps, expectedPos, expectedVel};
    }

    private static Stream<Object[]> steppedRuns() {
        return Stream.of(
            run("under-damped, one frame from rest", FPS_60, 6.0, 0.2, 0, 0, 100, 1,
                0.49298950140207864, 58.71786418878043),
            run("under-damped, overshooting the target", FPS_60, 6.0, 0.2, 0, 0, 100, 37,
                146.76782659873584, -135.86421309228191),
            run("under-damped, moving away from the target", FPS_60, 7.0, 0.15, 12.5, -40, -8.25, 11,
                -5.231829056538659, -120.73706081446083),
            run("under-damped, no damping", FPS_30, 4.5, 0.0, 3, 1, 10, 23,
                16.602273913279582, -10.514374839906806),
            run("critically damped", FPS_60, 6.0, 1.0, 0, 0, 100, 19,
                56.625098265665, 170.50823205209988),
            run("over-damped", FPS_60, 6.0, 2.5, 0, 0, 100, 19,
                29.673553469263695, 88.05396871338866),
            run("over-damped, heavy", FPS_144, 12.0, 40.0, -5, 3, 2, 31,
                -4.7755676572970955, 1.0164940006064005),
            run("under-damped, large time step", 1.0, 30.0, 0.1, 0, 0, 1, 3,
                0.9999892613295468, 0.0037206075988727456),
            run("frequency at machine epsilon", FPS_60, EPSILON, 0.5, 2, 7, 10, 3,
                2.3499999860000003, 7),
            run("tiny frequency above epsilon", FPS_60, 1e-15, 0.5, 2, 7, 10, 3,
                2.3499999860000003, 7));
    }
}
