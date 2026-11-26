package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertNotSame;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests that points, vectors and projectiles behave like the Go values they
 * were ported from: they are copied rather than shared, and they compare field
 * by field.
 */
class ValueSemanticsTest {

    @Test
    void copyIsAnIndependentEqualValue() {
        Point point = new Point(1.5, -2.5, 3.5);
        Point pointCopy = point.copy();
        assertEquals(point, pointCopy, "a copy equals its original");
        assertNotSame(point, pointCopy, "a copy is a new value");
        pointCopy.x = 99;
        pointCopy.y = 99;
        pointCopy.z = 99;
        assertEquals(1.5, point.x, "changing a copy leaves the original alone");
        assertEquals(-2.5, point.y, "changing a copy leaves the original alone");
        assertEquals(3.5, point.z, "changing a copy leaves the original alone");

        Vector vector = new Vector(1.5, -2.5, 3.5);
        Vector vectorCopy = vector.copy();
        assertEquals(vector, vectorCopy, "a copy equals its original");
        assertNotSame(vector, vectorCopy, "a copy is a new value");
        vectorCopy.x = 99;
        vectorCopy.y = 99;
        vectorCopy.z = 99;
        assertEquals(1.5, vector.x, "changing a copy leaves the original alone");
        assertEquals(-2.5, vector.y, "changing a copy leaves the original alone");
        assertEquals(3.5, vector.z, "changing a copy leaves the original alone");
    }

    @Test
    void equalityComparesEveryCoordinate() {
        assertEquals(new Point(1, 2, 3), new Point(1, 2, 3));
        assertNotEquals(new Point(1, 2, 3), new Point(9, 2, 3));
        assertNotEquals(new Point(1, 2, 3), new Point(1, 9, 3));
        assertNotEquals(new Point(1, 2, 3), new Point(1, 2, 9));

        assertEquals(new Vector(1, 2, 3), new Vector(1, 2, 3));
        assertNotEquals(new Vector(1, 2, 3), new Vector(9, 2, 3));
        assertNotEquals(new Vector(1, 2, 3), new Vector(1, 9, 3));
        assertNotEquals(new Vector(1, 2, 3), new Vector(1, 2, 9));

        assertEquals(new Point(1, 2, 3).hashCode(), new Point(1, 2, 3).hashCode(),
                "equal points share a hash code");
        assertEquals(new Vector(1, 2, 3).hashCode(), new Vector(1, 2, 3).hashCode(),
                "equal vectors share a hash code");
    }

    @Test
    void equalityFollowsFloatingPointComparison() {
        // Go compares struct fields with ==, under which the two zeros are the
        // same value and a NaN is no value at all.
        assertEquals(new Point(0.0, 0.0, 0.0), new Point(-0.0, -0.0, -0.0), "the two zeros compare equal");
        assertEquals(new Point(0.0, 0.0, 0.0).hashCode(), new Point(-0.0, -0.0, -0.0).hashCode(),
                "equal values share a hash code");
        assertEquals(new Vector(0.0, 0.0, 0.0), new Vector(-0.0, -0.0, -0.0), "the two zeros compare equal");
        assertEquals(new Vector(0.0, 0.0, 0.0).hashCode(), new Vector(-0.0, -0.0, -0.0).hashCode(),
                "equal values share a hash code");

        Point nan = new Point(Double.NaN, 0, 0);
        assertNotEquals(nan, new Point(Double.NaN, 0, 0), "a NaN coordinate never compares equal");
        assertNotEquals(new Vector(0, Double.NaN, 0), new Vector(0, Double.NaN, 0),
                "a NaN component never compares equal");

        assertEquals(new Point(Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY, 1),
                new Point(Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY, 1),
                "infinities compare equal");
    }

    @Test
    void pointsAndVectorsAreDifferentKindsOfValue() {
        assertNotEquals(new Point(1, 2, 3), new Vector(1, 2, 3), "a point is not a vector");
        assertNotEquals(new Vector(1, 2, 3), new Point(1, 2, 3), "a vector is not a point");
        assertNotEquals(new Point(1, 2, 3), null, "a point is not null");
        assertNotEquals(new Vector(1, 2, 3), null, "a vector is not null");
        assertNotEquals(new Point(1, 2, 3), "{1 2 3}", "a point is not its text");
    }

    @Test
    void projectileKeepsItsOwnCopyOfTheValuesItWasGiven() {
        Point position = new Point(1, 2, 3);
        Vector velocity = new Vector(4, 5, 6);
        Vector acceleration = new Vector(7, 8, 9);
        Projectile projectile = new Projectile(0.5, position, velocity, acceleration);

        position.x = 100;
        position.y = 100;
        position.z = 100;
        velocity.x = 100;
        velocity.y = 100;
        velocity.z = 100;
        acceleration.x = 100;
        acceleration.y = 100;
        acceleration.z = 100;

        assertEquals(new Point(1, 2, 3), projectile.position(), "the position was copied");
        assertEquals(new Vector(4, 5, 6), projectile.velocity(), "the velocity was copied");
        assertEquals(new Vector(7, 8, 9), projectile.acceleration(), "the acceleration was copied");
    }

    @Test
    void projectileHandsOutCopies() {
        Projectile projectile = new Projectile(
                0.5, new Point(1, 2, 3), new Vector(4, 5, 6), new Vector(7, 8, 9));

        Point position = projectile.position();
        position.x = 100;
        position.y = 100;
        position.z = 100;
        assertEquals(new Point(1, 2, 3), projectile.position(), "position returns a copy");

        Vector velocity = projectile.velocity();
        velocity.x = 100;
        velocity.y = 100;
        velocity.z = 100;
        assertEquals(new Vector(4, 5, 6), projectile.velocity(), "velocity returns a copy");

        Vector acceleration = projectile.acceleration();
        acceleration.x = 100;
        acceleration.y = 100;
        acceleration.z = 100;
        assertEquals(new Vector(7, 8, 9), projectile.acceleration(), "acceleration returns a copy");

        Point stepped = projectile.update();
        Point expected = stepped.copy();
        stepped.x = 100;
        stepped.y = 100;
        stepped.z = 100;
        assertEquals(expected, projectile.position(), "update returns a copy");
        assertNotSame(projectile.position(), projectile.position(), "every call returns its own copy");
    }

    @Test
    void theGravityConstantsAreNotTiedToAProjectile() {
        Projectile projectile = new Projectile(
                1.0, new Point(0, 0, 0), new Vector(0, 0, 0), Projectile.GRAVITY);
        projectile.update();
        projectile.update();

        assertEquals(new Vector(0, -9.81, 0), Projectile.GRAVITY, "gravity is unchanged");
        assertEquals(new Vector(0, 9.81, 0), Projectile.TERMINAL_GRAVITY, "terminal gravity is unchanged");
        assertTrue(projectile.velocity().y < 0, "the projectile accelerated downwards");
    }
}
