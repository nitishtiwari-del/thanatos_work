package suiterunner;

/**
 * JUnit 4 assertion surface, re-created faithfully and offline.
 *
 * The message argument position is load-bearing: JUnit 4 takes the optional
 * failure message as the FIRST argument, so a failure renders
 * "<message> expected:<e> but was:<a>". Jupiter moved the message to the last
 * argument; a port that keeps this order reinterprets the message as expected.
 */
public final class Assertions {
    private Assertions() {
    }

    /** Thrown by a failing assertion, carrying the rendered JUnit 4 message. */
    public static final class AssertionFailed extends RuntimeException {
        public AssertionFailed(String message) {
            super(message);
        }
    }

    /** JUnit 4 assertEquals(String message, Object expected, Object actual). */
    public static void assertEquals(String message, Object expected, Object actual) {
        if (equal(expected, actual)) {
            return;
        }
        String head = (message == null || message.isEmpty()) ? "" : message + " ";
        throw new AssertionFailed(head + "expected:<" + render(expected) + "> but was:<" + render(actual) + ">");
    }

    /** JUnit 4 assertEquals(Object expected, Object actual), no message. */
    public static void assertEquals(Object expected, Object actual) {
        assertEquals("", expected, actual);
    }

    /** JUnit 4 assertTrue(String message, boolean condition). */
    public static void assertTrue(String message, boolean condition) {
        if (condition) {
            return;
        }
        String head = (message == null || message.isEmpty()) ? "" : message + " ";
        throw new AssertionFailed(head + "expected:<true> but was:<false>");
    }

    /** JUnit 4 fail(String message). */
    public static void fail(String message) {
        throw new AssertionFailed(message == null ? "null" : message);
    }

    private static boolean equal(Object a, Object b) {
        if (a == null) {
            return b == null;
        }
        return a.equals(b);
    }

    private static String render(Object value) {
        return value == null ? "null" : String.valueOf(value);
    }
}
