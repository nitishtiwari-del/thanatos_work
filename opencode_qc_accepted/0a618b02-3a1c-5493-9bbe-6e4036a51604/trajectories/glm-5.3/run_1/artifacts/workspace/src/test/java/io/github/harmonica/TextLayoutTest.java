package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests the layout of the text form against the original's {@code fmt.Sprint}:
 * a {@code Point} or {@code Vector} struct value prints as
 * {@code {x y z}} with single spaces, no field names and no {@code &}; a
 * {@code *Projectile} pointer prints as
 * {@code &{position velocity acceleration deltaTime}} with the nested struct
 * values in braces.
 */
class TextLayoutTest {

    @Test
    void testPointLayout() {
        assertEquals("{1 2 3}", new Point(1, 2, 3).toString());
        assertEquals("{1.25 -2.5 3.75}", new Point(1.25, -2.5, 3.75).toString());
        assertEquals("{0.1 1e-05 1e+06}", new Point(0.1, 1e-5, 1e6).toString());
        assertEquals("{123456.789 -42 0.03333333333333333}",
                new Point(123456.789, -42, 0.03333333333333333).toString());
        assertEquals("{NaN +Inf -0}",
                new Point(Double.NaN, Double.POSITIVE_INFINITY, -0.0).toString());
    }

    @Test
    void testVectorLayout() {
        assertEquals("{4 5 6}", new Vector(4, 5, 6).toString());
        assertEquals("{1.25 -2.5 3.75}", new Vector(1.25, -2.5, 3.75).toString());
        assertEquals("{-0 +Inf NaN}",
                new Vector(-0.0, Double.POSITIVE_INFINITY, Double.NaN).toString());
    }

    @Test
    void testComponentOrder() {
        // Distinct values in every component: any axis mix-up shows.
        assertEquals("{1 2 3}", new Point(1, 2, 3).toString());
        assertEquals("{1 2 3}", new Vector(1, 2, 3).toString());
        assertEquals("{7 8 9}", new Vector(7, 8, 9).toString());
        assertEquals("{1 2 3}", new Point(1, 2, 3).copy().toString());
        assertEquals("{1 2 3}", new Vector(1, 2, 3).copy().toString());

        // Single spaces, no field names, no ampersand, no trailing text.
        String s = new Point(1, 2, 3).toString();
        assertEquals(7, s.length());
        assertFalse(s.contains("X"), "no field names");
        assertFalse(s.contains("&"), "no ampersand");
        assertFalse(s.contains(","), "no commas");
        assertFalse(s.contains("  "), "single spaces only");

        String t = new Vector(1, 2, 3).toString();
        assertEquals(7, t.length());
        assertFalse(t.contains("&"), "no ampersand");
    }

    @Test
    void testProjectileLayout() {
        assertEquals("&{{1 2 3} {4 5 6} {7 8 9} 0.5}",
                new Projectile(0.5, new Point(1, 2, 3), new Vector(4, 5, 6),
                        new Vector(7, 8, 9)).toString());
        // Distinct values in every slot: field mix-ups show.
        assertEquals("&{{1 1 1} {2 2 2} {3 3 3} 4}",
                new Projectile(4, new Point(1, 1, 1), new Vector(2, 2, 2),
                        new Vector(3, 3, 3)).toString());
        assertEquals("&{{11 22 33} {44 55 66} {77 88 99} 123}",
                new Projectile(123, new Point(11, 22, 33), new Vector(44, 55, 66),
                        new Vector(77, 88, 99)).toString());
        // The nested structs keep their own braces.
        assertEquals("&{{0.0001 2.5e-10 3} {42 5 6} {7 8 9} 0.03333333333333333}",
                new Projectile(0.03333333333333333, new Point(0.0001, 2.5e-10, 3),
                        new Vector(42, 5, 6), new Vector(7, 8, 9)).toString());
        // Special values keep their form in every slot.
        assertEquals("&{{NaN 1 2} {3 4 -Inf} {1e+06 8 9} NaN}",
                new Projectile(Double.NaN, new Point(Double.NaN, 1, 2),
                        new Vector(3, 4, Double.NEGATIVE_INFINITY),
                        new Vector(1e6, 8, 9)).toString());
        assertEquals("&{{0 0 0} {0 0 0} {0 0 0} 42}",
                new Projectile(42, new Point(0, 0, 0), new Vector(0, 0, 0),
                        new Vector(0, 0, 0)).toString());
        assertEquals("&{{-0 -0 -0} {-0 -0 -0} {-0 -0 -0} -0}",
                new Projectile(-0.0, new Point(-0.0, -0.0, -0.0), new Vector(-0.0, -0.0, -0.0),
                        new Vector(-0.0, -0.0, -0.0)).toString());
    }

    @Test
    void testProjectileLayoutReflectsState() {
        Projectile p = new Projectile(1, new Point(1, 2, 3), new Vector(1, 1, 1),
                new Vector(0, 0, 0));
        assertTrue(p.toString().endsWith(" 1}"), "delta time comes last: " + p);
        p.update();
        assertEquals("&{{2 3 4} {1 1 1} {0 0 0} 1}", p.toString(),
                "the printed position follows updates");
        p.update();
        assertEquals("&{{3 4 5} {1 1 1} {0 0 0} 1}", p.toString(),
                "the printed position follows updates");
    }

    @Test
    void testBracesAndAmpersand() {
        String p = new Point(1, 2, 3).toString();
        assertTrue(p.startsWith("{") && p.endsWith("}"), "braces around the components");
        String v = new Vector(1, 2, 3).toString();
        assertTrue(v.startsWith("{") && v.endsWith("}"), "braces around the components");

        Projectile pr = new Projectile(0.5, new Point(1, 2, 3),
                new Vector(4, 5, 6), new Vector(7, 8, 9));
        String s = pr.toString();
        assertTrue(s.startsWith("&{"), "a projectile prints like a pointer: " + s);
        assertTrue(s.endsWith("}"));
        assertEquals(1, count(s, '&'), "exactly one ampersand");
        // The pointer's brace plus three nested struct braces.
        assertEquals(4, count(s, '{'), "the pointer plus three nested structs");
        assertTrue(s.contains("{1 2 3}") && s.contains("{4 5 6}") && s.contains("{7 8 9}"),
                "nested structs keep their braces");
        assertTrue(s.endsWith(" 0.5}"), "delta time is last: " + s);
    }

    private static int count(String s, char c) {
        int n = 0;
        for (int i = 0; i < s.length(); i++) {
            if (s.charAt(i) == c) {
                n++;
            }
        }
        return n;
    }
}
