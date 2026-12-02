package suiterunner;

/**
 * JUnit 4 assertion surface re-created on the Jupiter port.
 *
 * Jupiter's assertEquals puts the message last and renders a different failure
 * string. The port keeps the message-first convention of the source and
 * re-creates the JUnit 4 failure shape "<message> expected:<e> but was:<a>" so
 * the rendered failure matches the source byte for byte.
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

    /** Message-first assertEquals, re-creating the JUnit 4 argument order. */
    public static void assertEquals(String message, Object expected, Object actual) {
        if (equal(expected, actual)) {
            return;
        }
        String head = (message == null || message.isEmpty()) ? "" : message + " ";
        throw new AssertionFailed(head + "expected:<" + render(expected) + "> but was:<" + render(actual) + ">");
    }

    public static void assertEquals(Object expected, Object actual) {
        assertEquals("", expected, actual);
    }

    public static void assertTrue(String message, boolean condition) {
        if (condition) {
            return;
        }
        String head = (message == null || message.isEmpty()) ? "" : message + " ";
        throw new AssertionFailed(head + "expected:<true> but was:<false>");
    }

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
