package suiterunner;

import java.util.ArrayList;
import java.util.List;

/**
 * JUnit 5 Jupiter lifecycle and accounting engine re-created to reproduce the
 * JUnit 4 source's observable contract.
 *
 * Each place the idiomatic Jupiter spelling would diverge, the port takes the
 * non-obvious branch:
 *
 *   * Method order. Jupiter's default is declaration order. The port re-creates
 *     the JUnit 4 MethodSorters.DEFAULT name-hash order instead.
 *
 *   * Assumption accounting. Jupiter surfaces an abort as a distinct ABORTED
 *     state. The port keeps the status token but folds the abort into the pass
 *     tally as JUnit 4 does.
 *
 *   * Expected-exception scope. Jupiter scopes assertThrows to a lambda. The
 *     port re-creates the JUnit 4 body-wide @Test(expected) scope.
 */
public final class Runner {
    private Runner() {
    }

    public static final class Case {
        public final String name;
        public final String action;
        public final String expectedExit;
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

    public static final class Outcome {
        public final String name;
        public final String status;
        public final String detail;

        public Outcome(String name, String status, String detail) {
            this.name = name;
            this.status = status;
            this.detail = detail;
        }
    }

    /**
     * JUnit 4 MethodSorters.DEFAULT key. Jupiter would run in declaration order;
     * the port re-creates the JUnit 4 name-hash order so the per-test log order
     * matches the source.
     */
    private static int defaultOrderKey(String name) {
        int hash = 0;
        for (int i = 0; i < name.length(); i++) {
            hash = 31 * hash + name.charAt(i);
        }
        return hash;
    }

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
                    Assertions.assertEquals("values must match", 3, 4);
                    return new Outcome(test.name, "PASS", null);
                case "fail-plain":
                    Assertions.assertEquals(1, 2);
                    return new Outcome(test.name, "PASS", null);
                case "assume-skip":
                    assumeTrue(false);
                    Assertions.assertEquals("", 1, 1);
                    return new Outcome(test.name, "ABORT", null);
                case "throw-early-expected":
                    // Body-wide expected scope: a throw here passes, as JUnit 4 does.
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
            return new Outcome(test.name, "ABORT", null);
        } catch (Assertions.AssertionFailed failed) {
            return new Outcome(test.name, "FAIL", failed.getMessage());
        } catch (BoomException thrown) {
            if ("Boom".equals(test.expectedExit)) {
                return new Outcome(test.name, "PASS", null);
            }
            return new Outcome(test.name, "FAIL", "unexpected exception " + thrown.getMessage());
        }
    }

    private static void assumeTrue(boolean condition) {
        if (!condition) {
            throw new Assumption();
        }
    }

    private static final class Assumption extends RuntimeException {
    }

    public static final class BoomException extends RuntimeException {
        public BoomException(String message) {
            super(message);
        }
    }
}
