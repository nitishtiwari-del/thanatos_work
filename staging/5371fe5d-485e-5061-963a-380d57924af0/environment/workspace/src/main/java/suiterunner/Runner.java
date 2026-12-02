package suiterunner;

import java.util.ArrayList;
import java.util.List;

/**
 * JUnit 4 lifecycle and accounting engine, re-created faithfully and offline.
 *
 * Three JUnit 4 contracts are load-bearing here:
 *
 *   * Default method order. MethodSorters.DEFAULT orders methods by a hash of
 *     each method name, breaking ties by name. This is NOT declaration order,
 *     so the per-test log comes out reordered. Jupiter's default is declaration
 *     order, which differs whenever the hash reorders the declared sequence.
 *
 *   * Assumption accounting. A test aborted by an assumption is counted as a
 *     PASS: it is in runCount and out of failureCount. Jupiter reports a
 *     distinct ABORTED state instead.
 *
 *   * Expected-exception scope. @Test(expected = E) passes if the exception is
 *     thrown anywhere in the body, including before the final assertion.
 */
public final class Runner {
    private Runner() {
    }

    /** One test case decoded from the suite spec. */
    public static final class Case {
        public final String name;
        public final String action;
        public final String expectedExit;   // name of an exception the case may throw, or ""
        public final boolean ignore;
        public final int declarationIndex;

        public Case(String name, String action, String expectedExit, boolean ignore, int declarationIndex) {
            this.name = name;
            this.action = action;
            this.expectedExit = expectedExit;
            this.ignore = ignore;
            this.declarationIndex = declarationIndex;
        }
    }

    /** One test outcome. A PASS or FAIL carries a detail; an ABORT or IGNORE does not. */
    public static final class Outcome {
        public final String name;
        public final String status;   // PASS | FAIL | ABORT | IGNORE
        public final String detail;   // failure message for FAIL, else null

        public Outcome(String name, String status, String detail) {
            this.name = name;
            this.status = status;
            this.detail = detail;
        }
    }

    /**
     * JUnit 4 MethodSorters.DEFAULT key. JUnit 4 computes an int from the method
     * name and orders ascending by it, breaking ties by name. The constant 31
     * and the seed mirror the JUnit 4 name hash so the order is the JUnit 4
     * order, not declaration order.
     */
    private static int defaultOrderKey(String name) {
        int hash = 0;
        for (int i = 0; i < name.length(); i++) {
            hash = 31 * hash + name.charAt(i);
        }
        return hash;
    }

    /** Order the cases as JUnit 4 MethodSorters.DEFAULT would: by name hash, then name. */
    public static List<Case> ordered(List<Case> cases) {
        List<Case> out = new ArrayList<>(cases);
        out.sort((a, b) -> {
            int ka = defaultOrderKey(a.name);
            int kb = defaultOrderKey(b.name);
            if (ka != kb) {
                return Integer.compare(ka, kb);
            }
            return a.name.compareTo(b.name);
        });
        return out;
    }

    /**
     * Run one case through the JUnit 4 lifecycle. A case carries one action:
     *
     *   pass                      asserts equal values, passes
     *   fail-eq                   assertEquals with a message, fails, renders the JUnit 4 shape
     *   fail-plain                assertEquals with no message, fails
     *   assume-skip               an assumption fails; JUnit 4 counts this a PASS
     *   throw-early-expected      throws the expected exception before the assertion; JUnit 4 passes
     *   throw-wrong               throws an unexpected exception; fails
     *
     * The expectedExit field names the exception the @Test(expected) attribute
     * declares, if any.
     */
    public static Outcome runCase(Case test) {
        if (test.ignore) {
            return new Outcome(test.name, "IGNORE", null);
        }
        try {
            switch (test.action) {
                case "pass":
                    Assertions.assertEquals("", 2, 2);
                    return new Outcome(test.name, "PASS", null);
                case "fail-eq":
                    // JUnit 4 order: message FIRST, then expected, then actual.
                    Assertions.assertEquals("values must match", 3, 4);
                    return new Outcome(test.name, "PASS", null);
                case "fail-plain":
                    Assertions.assertEquals(1, 2);
                    return new Outcome(test.name, "PASS", null);
                case "assume-skip":
                    // JUnit 4 assumption failure: aborts the body but is reported a PASS.
                    assumeTrue(false);
                    Assertions.assertEquals("", 1, 1);
                    return new Outcome(test.name, "ABORT", null);
                case "throw-early-expected":
                    // @Test(expected) scopes to the whole body: throwing here passes.
                    if ("Boom".equals(test.expectedExit)) {
                        throw new BoomException("early");
                    }
                    Assertions.assertEquals("", 1, 1);
                    return new Outcome(test.name, "PASS", null);
                case "throw-wrong":
                    throw new BoomException("unexpected");
                default:
                    return new Outcome(test.name, "FAIL", "unknown action " + test.action);
            }
        } catch (Assumption aborted) {
            // JUnit 4 folds an assumption abort into the pass tally.
            return new Outcome(test.name, "ABORT", null);
        } catch (Assertions.AssertionFailed failed) {
            return new Outcome(test.name, "FAIL", failed.getMessage());
        } catch (BoomException thrown) {
            if ("Boom".equals(test.expectedExit)) {
                // @Test(expected = Boom.class): any throw of Boom in the body passes.
                return new Outcome(test.name, "PASS", null);
            }
            return new Outcome(test.name, "FAIL", "unexpected exception " + thrown.getMessage());
        }
    }

    /** JUnit 4 Assume.assumeTrue: a false condition aborts the test via an assumption. */
    private static void assumeTrue(boolean condition) {
        if (!condition) {
            throw new Assumption();
        }
    }

    /** Signals a JUnit 4 assumption failure (test aborted, reported as a pass). */
    private static final class Assumption extends RuntimeException {
    }

    /** A sample exception a case can throw and an expected() attribute can name. */
    public static final class BoomException extends RuntimeException {
        public BoomException(String message) {
            super(message);
        }
    }
}
