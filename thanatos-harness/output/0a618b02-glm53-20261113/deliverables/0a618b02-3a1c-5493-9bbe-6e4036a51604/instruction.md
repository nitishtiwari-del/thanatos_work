# Migrate harmonica from Go to Java

`/workspace` holds harmonica, Charm's small physics animation library for Go: a damped spring simulator
(`spring.go`), a projectile simulator (`projectile.go`), their tests, three example programs under `examples/`,
GitHub workflows and a README. Migrate the whole repository to Java. When you are done the repository is a Java
project only: no `.go` file, `go.mod`, `go.sum` or `go.work` remains anywhere, and everything the Go code did,
the examples, the tests, the tooling and the docs exist in Java.

The image has JDK 21, Maven 3.9.9 and an offline Maven repository (`/opt/m2`, Maven's configured local repository,
offline) with JUnit Jupiter 5.10.1 (`junit-jupiter`, `-api`, `-params`, `-engine`) and the
compiler 3.13.0, surefire 3.2.5, jar 3.4.1, install and Checkstyle 3.3.1 plugins. It also has Go 1.23.12 with the
examples' modules cached, so you can run the original library, its tests and its examples (`go test ./...`, and
`go run ./particle` or `go run ./spring/tui` in `examples/`), and `tmux`. There is no network access.

## Project

- A Maven project at the repository root (`pom.xml`): library sources under `src/main/java`, tests under
  `src/test/java`, Java package `io.github.harmonica`, compiled for Java 17 or later. `mvn -o verify` passes
  offline with the cached repository. The library has no runtime dependencies; tests use JUnit Jupiter 5.10.1 only.
- Keep `LICENSE` unchanged and keep Ryan Juckett's licence notice from `spring.go` in the Java spring source.
- `.gitignore` ignores `target/`, and no build output is committed.

## Public API

```java
package io.github.harmonica;

public final class Spring {
    public static double fps(int n);                        // the original FPS(n)
    public Spring(double deltaTime, double angularFrequency, double dampingRatio);   // NewSpring
    public double[] update(double pos, double vel, double equilibriumPos);           // {newPos, newVel}
}
public final class Point {                                  // also Vector, with the same members
    public double x, y, z;
    public Point(double x, double y, double z);
    public Point copy();
    public boolean equals(Object other);
    public int hashCode();
    public String toString();
}
public final class Projectile {
    public static final Vector GRAVITY, TERMINAL_GRAVITY;   // Gravity, TerminalGravity
    public Projectile(double deltaTime, Point initialPosition, Vector initialVelocity, Vector initialAcceleration);
    public Point update();
    public Point position();
    public Vector velocity();
    public Vector acceleration();
    public String toString();
}
```

## Behaviour

1. **Results.** For every input, `Spring` and `Projectile` give the original's results within a relative
   difference of 1e-9 (plus 1e-12 absolute): NaN where the original gives NaN and the same infinities.
   `Spring.fps(n)` returns, bit for bit, what the original `FPS(n)` returns for every `int`, including the effect
   of its `time.Duration` arithmetic; where the original panics, `fps` throws `ArithmeticException`. The spring
   keeps every parameter rule of `NewSpring`: clamping, the machine-epsilon thresholds and the three damping
   regimes.
2. **Value behaviour.** `Point` and `Vector` keep the value semantics of the Go structs: a `Projectile` keeps its
   own copies of the values passed to its constructor; `update`, `position`, `velocity` and `acceleration` return
   a new copy on every call, so changing a returned value never changes the projectile and later calls or updates
   never change a value returned earlier; `copy()` returns an independent equal value. Two `Point`s (or two
   `Vector`s) are `equals` exactly when Go's `==` is true for the corresponding struct values, `hashCode` is
   consistent with `equals`, and a `Point` never equals a `Vector` or `null`.
3. **Text form.** `toString` of `Point`, `Vector` and `Projectile` returns exactly what the original prints with
   `fmt.Sprint` for the corresponding value (a `Point` or `Vector` struct value, a `*Projectile` pointer), for every
   `double`. `Spring.toString` is not specified.
4. **Examples.** Port each example to one Java source file that uses only the JDK and the library and runs with
   the JDK's single-file source launcher: `examples/particle/Main.java`, `examples/spring/tui/Main.java` (run from
   the repository root as `java -cp <library classes> examples/particle/Main.java`) and
   `examples/spring/opengl/Main.java`, a desktop window (Swing or AWT) with the original's interactions, run from
   its own directory so it finds `JetBrainsMono-Regular.ttf`, which stays unchanged. The two terminal examples
   behave in a terminal as the originals do under their Bubble Tea runtime: the same animation and the same
   conditions for quitting by themselves, and the terminal handling that runtime gives them. A key press needs no
   Enter, is not echoed, and quits the program at once. When the program quits, by itself or by a key, it leaves
   the screen exactly as the original leaves it, shows the cursor again, restores the terminal mode and exits with
   status 0. This is checked in a 120x40 tmux pane (`TERM=xterm-256color`) against the originals; colours are not
   compared.
5. **Tests.** Port `projectile_test.go` to `io.github.harmonica.ProjectileTest` with methods `testNew`, `testUpdate`
   and `testUpdateGravity`, keeping the original inputs, expected values and 1e-2 threshold. The repository's
   whole JUnit suite is also graded as a test suite, by seeded faults. It is compiled and run against a correct
   implementation of the API above (tests that fail there are ignored) and against copies of that implementation
   that each carry one seeded fault. Each fault changes one behaviour stated in items 1 to 3, often only for one
   subject (`Point` or `Vector`, one constructor argument or accessor of `Projectile`, one axis or component, one
   damping regime) and one class of input (for example a value at or next to a threshold, a signed zero, NaN, an
   infinity, a subnormal, or one range of decimal exponents in the text form). Faults are generated systematically
   for every subject and input class named below, never chosen to match a particular test suite. A fault is
   detected when at least one of your tests that passes on the correct implementation fails on the faulty copy (a
   run that hangs counts as detected). Tests may use only the public API above and JUnit Jupiter 5.10.1, since they
   run against another implementation. The areas, and what their faults cover:
   - `fps`: every class of `int`: zero (the exception), 1 and -1, rates that divide one billion and rates that do
     not (whole nanoseconds truncated toward zero), rates above one billion and below minus one billion,
     `Integer.MIN_VALUE`, and the exact conversion of the whole nanoseconds to seconds.
   - `spring_rules`: clamping of a negative frequency and damping ratio, the machine-epsilon frequency threshold
     (below, at and above it), damping ratios at and next to 1 - epsilon and 1 + epsilon, NaN and infinite
     parameters, zero and negative time steps, the no-motion spring (position and velocity unchanged), and `update`
     working relative to the target and returning `{position, velocity}`.
   - `spring_underdamped` (including zero damping), `spring_critical` and `spring_overdamped`: the motion in that
     regime, the new position and the new velocity, each as it depends on the offset from the target and on the
     start velocity.
   - `projectile`: on each axis, the position moving by the old velocity times the time step and then the velocity
     by the acceleration times the time step, each axis with its own values and the time step kept as a `double`;
     `update()` returning the new position; `position()` and `velocity()` reporting the current state; `GRAVITY`
     and `TERMINAL_GRAVITY`.
   - `value_copies`: the projectile keeps its own equal copy of each constructor argument; `update()`,
     `position()`, `velocity()` and `acceleration()` each return a new value that neither the caller's changes nor
     later calls or updates affect; `copy()` of `Point` and of `Vector` returns an independent equal value.
   - `equality_hash`: for `Point` and for `Vector` and for each component, `equals` as Go's `==` (0.0 equals -0.0;
     NaN equals nothing, not even the same object), equal values have equal `hashCode`s, and neither type equals
     the other type or `null`.
   - `text_numbers`: finite non-zero values, subnormal values and the largest finite value included: the shortest
     decimal that reads back as the value (including 16 and 17 digit values and how 17-digit values round), decimal
     or exponent form by decimal exponent, the exponent's sign and two-digit padding for one-, two- and three-digit
     exponents, the leading `0` of values below one, no decimal point in integral values or one-digit mantissas,
     negative values.
   - `text_special`: NaN (whatever its sign bit or payload), `+Inf` and `-Inf`, `0` and `-0`.
   - `text_layout`: `Point` and `Vector` as `{x y z}` (component order, single spaces, no field names, no `&`) and
     `*Projectile` as `&{position velocity acceleration deltaTime}`.
6. **Tooling and docs.** Port `.github/workflows/build.yml` (same triggers; a matrix of `ubuntu-latest`,
   `macos-latest` and `windows-latest` with Java 17 and 21 set up by `actions/setup-java`; a Maven build that runs
   the tests; a step that compiles the examples) and `lint.yml` (same triggers; Java set up by `actions/setup-java`;
   Checkstyle run through Maven with `checkstyle:check` or `checkstyle:checkstyle`, reporting findings without
   failing the job, as the original lint does), with no Go tooling left in either. Keep `soft-serve.yml` unchanged.
   Rewrite `README.md` for Java: Java usage examples (including `Spring.fps`), no Go code blocks or Go commands.

## Scoring

Thirteen groups of equal weight; a group passes only when every check in it passes, and the behaviour score is the
share of groups that pass:

- `repository`: no Go left, the offline Maven build and tests, the ported `ProjectileTest` methods, the three
  examples compile against your library and the font stays, the licence and the notice stay, `target/` is ignored
  and no build output is tracked, and the README and workflows of item 6;
- `terminal_examples`: the two terminal examples quit by themselves with status 0 and leave the original's final
  screen, and a key press quits each of them as stated in item 4;
- one group per library area of item 5 (`fps`, `spring_rules`, `spring_underdamped`, `spring_critical`,
  `spring_overdamped`, `projectile`, `value_copies`, `equality_hash`, `text_numbers`, `text_special`,
  `text_layout`): your library's results in that area against the original's (items 1 to 3) and every seeded
  fault of that area.

Every library area group (the eleven of item 5) also holds one shared pool of seeded faults, the same faults in each
of them, drawn from those areas: every fault whose changed behaviour is confined to signed zeros, NaN, infinities or
subnormal values (in equality and hashing, the text form, NaN spring parameters and the sign of a zero `fps` result). A
pool fault your suite does not detect fails all eleven library area groups; it does not affect `repository` or
`terminal_examples`.

An LLM judge also reviews your final code and your work process against 18 instruction-following, code-quality and
process criteria. Reward is 0.8 x behaviour + 0.2 x judge. An unchanged or empty repository (no Java sources under
`src/main/java`) scores 0, and so does one with Go sources or `go.mod` still at the repository root. Infrastructure
failures are verifier errors (ungraded), not scores.
