package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotSame;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests the value semantics of the original's structs: a projectile keeps its
 * own copies of the values passed to its constructor; {@code update},
 * {@code position}, {@code velocity} and {@code acceleration} return a new
 * copy on every call, so changing a returned value never changes the
 * projectile, and later calls or updates never change a value returned
 * earlier; {@code copy} returns an independent equal value.
 */
class ValueCopiesTest {

    @Test
    void testProjectileKeepsItsOwnCopiesOfConstructorArguments() {
        Point pos = new Point(1, 2, 3);
        Vector vel = new Vector(4, 5, 6);
        Vector acc = new Vector(7, 8, 9);
        Projectile p = new Projectile(0.5, pos, vel, acc);

        pos.x = 100;
        pos.y = 200;
        pos.z = 300;
        vel.x = -100;
        vel.y = -200;
        vel.z = -300;
        acc.x = 1e9;
        acc.y = -1e9;
        acc.z = 42;

        Point p0 = p.position();
        assertEquals(1, p0.x, 0.0, "projectile did not keep its own position");
        assertEquals(2, p0.y, 0.0, "projectile did not keep its own position");
        assertEquals(3, p0.z, 0.0, "projectile did not keep its own position");
        Vector v0 = p.velocity();
        assertEquals(4, v0.x, 0.0, "projectile did not keep its own velocity");
        assertEquals(5, v0.y, 0.0, "projectile did not keep its own velocity");
        assertEquals(6, v0.z, 0.0, "projectile did not keep its own velocity");
        Vector a0 = p.acceleration();
        assertEquals(7, a0.x, 0.0, "projectile did not keep its own acceleration");
        assertEquals(8, a0.y, 0.0, "projectile did not keep its own acceleration");
        assertEquals(9, a0.z, 0.0, "projectile did not keep its own acceleration");
    }

    @Test
    void testAccessorsReturnNewCopies() {
        Projectile p = new Projectile(0.5, new Point(1, 2, 3),
                new Vector(4, 5, 6), new Vector(7, 8, 9));

        Point p1 = p.position();
        Point p2 = p.position();
        assertNotSame(p1, p2, "position must return a new copy on every call");
        p1.x = 999;
        assertEquals(1, p2.x, 0.0, "changing a returned position must not leak");
        assertEquals(1, p.position().x, 0.0, "changing a returned position must not leak");

        Vector v1 = p.velocity();
        Vector v2 = p.velocity();
        assertNotSame(v1, v2, "velocity must return a new copy on every call");
        v1.y = -999;
        assertEquals(5, v2.y, 0.0, "changing a returned velocity must not leak");
        assertEquals(5, p.velocity().y, 0.0, "changing a returned velocity must not leak");

        Vector a1 = p.acceleration();
        Vector a2 = p.acceleration();
        assertNotSame(a1, a2, "acceleration must return a new copy on every call");
        a1.z = 12345;
        assertEquals(9, a2.z, 0.0, "changing a returned acceleration must not leak");
        assertEquals(9, p.acceleration().z, 0.0, "changing a returned acceleration must not leak");
    }

    @Test
    void testUpdateReturnsANewCopy() {
        Projectile p = new Projectile(0.5, new Point(1, 1, 1),
                new Vector(2, 2, 2), new Vector(0, 0, 0));

        Point r1 = p.update();
        Point snapshot = r1.copy();
        assertEquals(2, r1.x, 0.0);

        // Changing the returned value must not change the projectile.
        r1.x = 555;
        r1.y = -555;
        r1.z = 555.5;
        Point after = p.position();
        assertEquals(2, after.x, 0.0, "changing a returned position must not change the projectile");
        assertEquals(2, after.y, 0.0, "changing a returned position must not change the projectile");
        assertEquals(2, after.z, 0.0, "changing a returned position must not change the projectile");

        // A later update must not change a value returned earlier.
        Point r2 = p.update();
        assertEquals(3, r2.x, 0.0, "second update should advance by one step");
        assertEquals(3, r2.y, 0.0, "second update should advance by one step");
        assertEquals(3, r2.z, 0.0, "second update should advance by one step");
        assertEquals(2, snapshot.x, 0.0, "a later update must not change an earlier return value");
        assertEquals(2, snapshot.y, 0.0, "a later update must not change an earlier return value");
        assertEquals(2, snapshot.z, 0.0, "a later update must not change an earlier return value");
        assertEquals(555, r1.x, 0.0, "the projectile must not write back into returned values");
    }

    @Test
    void testAccessorsAfterUpdate() {
        Projectile p = new Projectile(1, new Point(0, 0, 0),
                new Vector(1, 2, 3), new Vector(10, 20, 30));

        Point before = p.position();
        assertEquals(0, before.x, 0.0);

        p.update();
        Point after = p.position();
        assertEquals(1, after.x, 0.0);
        assertEquals(2, after.y, 0.0);
        assertEquals(3, after.z, 0.0);
        assertEquals(0, before.x, 0.0, "a later update must not change an earlier return value");

        Vector vel = p.velocity();
        assertEquals(11, vel.x, 0.0);
        assertEquals(22, vel.y, 0.0);
        assertEquals(33, vel.z, 0.0);
    }

    @Test
    void testPointCopyIsIndependent() {
        Point original = new Point(1.5, -2.5, 3.5);
        Point copy = original.copy();
        assertEquals(original, copy, "copy must be equal");
        assertNotSame(original, copy, "copy must be a new object");
        copy.x = 100;
        copy.y = -100;
        copy.z = 100.25;
        assertEquals(1.5, original.x, 0.0, "changing a copy must not change the original");
        assertEquals(-2.5, original.y, 0.0, "changing a copy must not change the original");
        assertEquals(3.5, original.z, 0.0, "changing a copy must not change the original");

        // And the other way around.
        original.x = 9;
        assertEquals(100, copy.x, 0.0, "changing the original must not change the copy");
    }

    @Test
    void testVectorCopyIsIndependent() {
        Vector original = new Vector(1.5, -2.5, 3.5);
        Vector copy = original.copy();
        assertEquals(original, copy, "copy must be equal");
        assertNotSame(original, copy, "copy must be a new object");
        copy.x = 100;
        copy.y = -100;
        copy.z = 100.25;
        assertEquals(1.5, original.x, 0.0, "changing a copy must not change the original");
        assertEquals(-2.5, original.y, 0.0, "changing a copy must not change the original");
        assertEquals(3.5, original.z, 0.0, "changing a copy must not change the original");

        original.z = -7;
        assertEquals(100.25, copy.z, 0.0, "changing the original must not change the copy");
    }

    @Test
    void testCopyKeepsSpecialValues() {
        Point pos = new Point(Double.NaN, Double.NEGATIVE_INFINITY, -0.0);
        Point copy = pos.copy();
        assertTrue(Double.isNaN(copy.x), "copy must keep NaN");
        assertEquals(Double.NEGATIVE_INFINITY, copy.y, 0.0);
        assertEquals(0.0, copy.z, 0.0);

        Vector vel = new Vector(-0.0, Double.POSITIVE_INFINITY, Double.NaN);
        Vector velCopy = vel.copy();
        assertEquals(0.0, velCopy.x, 0.0);
        assertEquals(Double.POSITIVE_INFINITY, velCopy.y, 0.0);
        assertTrue(Double.isNaN(velCopy.z), "copy must keep NaN");
    }
}
