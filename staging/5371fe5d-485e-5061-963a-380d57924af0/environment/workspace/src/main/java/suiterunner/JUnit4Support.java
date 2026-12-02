package suiterunner;

import java.lang.annotation.ElementType;
import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;
import java.lang.annotation.Target;

/**
 * JUnit 4 era support surface: the @RunWith/@FixMethodOrder annotations and the
 * MethodSorters constant that the JUnit 4 runner model required a suite to carry.
 *
 * This file is purely a JUnit 4 coupling. A correct migration onto JUnit 5
 * Jupiter replaces the runner model with the Jupiter engine and extension API,
 * so this support surface is removed outright and not recreated anywhere in the
 * Jupiter port. It is the declared source marker C1-MIGRATION-ABSENCE grades the
 * absence of after the migration.
 */
public final class JUnit4Support {
    private JUnit4Support() {
    }

    /** JUnit 4 @FixMethodOrder's sort strategy enum. */
    public enum MethodSorters {
        DEFAULT,
        JVM,
        NAME_ASCENDING
    }

    /** JUnit 4 @RunWith(Runner.class). */
    @Retention(RetentionPolicy.RUNTIME)
    @Target(ElementType.TYPE)
    public @interface RunWith {
        Class<?> value();
    }

    /** JUnit 4 @FixMethodOrder(MethodSorters). */
    @Retention(RetentionPolicy.RUNTIME)
    @Target(ElementType.TYPE)
    public @interface FixMethodOrder {
        MethodSorters value() default MethodSorters.DEFAULT;
    }

    /** JUnit 4 @Test(expected = ..., timeout = ...) attribute surface. */
    @Retention(RetentionPolicy.RUNTIME)
    @Target(ElementType.METHOD)
    public @interface Test {
        Class<? extends Throwable> expected() default None.class;

        long timeout() default 0L;

        /** The JUnit 4 sentinel for "no expected exception". */
        final class None extends Throwable {
            private None() {
            }
        }
    }
}
