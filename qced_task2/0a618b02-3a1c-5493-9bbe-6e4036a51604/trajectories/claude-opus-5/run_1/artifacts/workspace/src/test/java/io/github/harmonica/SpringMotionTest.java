package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests the motion of a spring in each of the three damping regimes against the values the Go
 * original produces, and the way an update relates to the target position.
 */
class SpringMotionTest {

    /** The relative tolerance the port guarantees against the original. */
    private static final double RELATIVE_TOLERANCE = 1e-9;

    @Test
    void underDampedMotionMatchesTheOriginal() {
        Spring spring = new Spring(Spring.fps(60), 6.0, 0.2);

        assertMotion(
                spring,
                0.0,
                0.0,
                100.0,
                new double[][] {
                    {0.49298950140207864, 58.71786418878043},
                    {1.9412673871225792, 114.55825751583639},
                    {4.293191145922606, 167.0870799698174},
                    {7.490292462746723, 215.91968793680803},
                    {11.4681175286713, 260.7227223690102},
                });
        assertMotion(
                spring,
                10.0,
                -3.0,
                -5.0,
                new double[][] {
                    {9.877120021299039, -11.675454214897442},
                    {9.613344677335084, -19.89638409073011},
                    {9.216782094803428, -27.600092101155298},
                });
    }

    @Test
    void criticallyDampedMotionMatchesTheOriginal() {
        Spring spring = new Spring(Spring.fps(60), 5.0, 1.0);

        assertMotion(
                spring,
                0.0,
                0.0,
                100.0,
                new double[][] {
                    {0.32852172293318915, 38.335182537265055},
                    {1.2437986687081661, 70.54014138954638},
                    {2.6499019213741946, 97.35009496342265},
                    {4.462491605036405, 119.4218819110479},
                    {6.607576930464475, 137.34179475378377},
                });
        assertMotion(
                spring,
                10.0,
                -3.0,
                -5.0,
                new double[][] {
                    {9.904719522515302, -8.280399538454581},
                    {9.728782030026318, -12.697225551696153},
                    {9.485694597837762, -16.3548160473111},
                });
    }

    @Test
    void overDampedMotionMatchesTheOriginal() {
        Spring spring = new Spring(Spring.fps(30), 10.0, 2.0);

        assertMotion(
                spring,
                0.0,
                0.0,
                100.0,
                new double[][] {
                    {3.6996881978723337, 180.80648885415263},
                    {10.531598109306586, 217.47047940298918},
                    {17.773657395909936, 213.9091305940104},
                    {24.683391572430267, 199.96108736470435},
                    {31.085297456849844, 184.1234173815723},
                });
        assertMotion(
                spring,
                10.0,
                -3.0,
                -5.0,
                new double[][] {
                    {9.390804823662904, -27.840304815936893},
                    {8.355019139783115, -32.69497821433331},
                    {7.269778651435306, -31.98625030009614},
                });
    }

    @Test
    void undampedMotionMatchesTheOriginal() {
        Spring spring = new Spring(Spring.fps(60), 6.0, 0.0);

        assertMotion(
                spring,
                0.0,
                0.0,
                100.0,
                new double[][] {
                    {0.4995834322640462, 59.9000476000869},
                    {1.9933420569403637, 119.20159377271717},
                    {4.466350732815144, 177.31211711838105},
                });
    }

    @Test
    void returnsThePositionBeforeTheVelocity() {
        Spring spring = new Spring(Spring.fps(60), 6.0, 0.2);

        double[] got = spring.update(0.0, 0.0, 100.0);

        assertEquals(2, got.length, "update returns a position and a velocity");
        assertClose(0.49298950140207864, got[0], "position");
        assertClose(58.71786418878043, got[1], "velocity");
    }

    @Test
    void staysAtTheTarget() {
        Spring spring = new Spring(Spring.fps(60), 6.0, 0.2);

        assertArrayEquals(new double[] {100.0, 0.0}, spring.update(100.0, 0.0, 100.0), 0.0);
        assertArrayEquals(new double[] {-7.5, 0.0}, spring.update(-7.5, 0.0, -7.5), 0.0);
    }

    @Test
    void updatesInEquilibriumRelativeSpace() {
        Spring spring = new Spring(Spring.fps(60), 6.0, 0.2);

        double[] atOrigin = spring.update(50.0, 7.0, 0.0);
        double[] offset = spring.update(1050.0, 7.0, 1000.0);

        assertClose(49.86767887411048, atOrigin[0], "position at the origin");
        assertClose(-22.667458059036004, atOrigin[1], "velocity at the origin");
        assertClose(1049.8676788741104, offset[0], "position a thousand away");
        assertClose(-22.667458059036004, offset[1], "velocity a thousand away");
    }

    @Test
    void convergesToTheTarget() {
        for (double dampingRatio : new double[] {0.2, 1.0, 2.0}) {
            Spring spring = new Spring(Spring.fps(60), 6.0, dampingRatio);
            double pos = 0.0;
            double vel = 0.0;
            for (int i = 0; i < 600; i++) {
                double[] next = spring.update(pos, vel, 100.0);
                pos = next[0];
                vel = next[1];
            }
            assertEquals(100.0, pos, 1e-3, "position with a damping ratio of " + dampingRatio);
            assertEquals(0.0, vel, 1e-2, "velocity with a damping ratio of " + dampingRatio);
        }
    }

    @Test
    void movesTowardsATargetBehindIt() {
        Spring spring = new Spring(Spring.fps(60), 6.0, 1.0);

        double[] got = spring.update(0.0, 0.0, -100.0);

        assertTrue(got[0] < 0.0, "position should move down: " + got[0]);
        assertTrue(got[1] < 0.0, "velocity should point down: " + got[1]);
        assertClose(-0.46788397985095287, got[0], "mirrored position");
    }

    private static void assertMotion(
            Spring spring, double pos, double vel, double target, double[][] expected) {
        for (int i = 0; i < expected.length; i++) {
            double[] got = spring.update(pos, vel, target);
            pos = got[0];
            vel = got[1];
            assertClose(expected[i][0], pos, "position of step " + i);
            assertClose(expected[i][1], vel, "velocity of step " + i);
        }
    }

    private static void assertClose(double expected, double actual, String label) {
        assertEquals(expected, actual, Math.abs(expected) * RELATIVE_TOLERANCE + 1e-12, label);
    }
}
