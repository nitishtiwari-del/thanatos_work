# Harmonica (Java)

Physics animation library (damped spring + projectile), migrated from Charm's
Go original to Java. Keep the Go behaviour: the port is held to the original's
results within a relative difference of 1e-9 (plus 1e-12 absolute).

## Layout

- `src/main/java/io/github/harmonica` — library: `Spring`, `Projectile`,
  `Point`, `Vector` and the package private `Values` helper.
- `src/test/java/io/github/harmonica` — JUnit 5 tests. `ProjectileTest` is the
  port of the original `projectile_test.go`; the other classes cover the frame
  rate helper, the spring parameter rules and regimes, projectile stepping,
  value semantics and the text form.
- `examples/particle`, `examples/spring/tui`, `examples/spring/opengl` — one
  single file Java program each, run with the JDK's source launcher.
- `checkstyle.xml` — lint config, run by `.github/workflows/lint.yml`; findings
  are reported but never fail, like the original golangci-lint step.

## Build

- `mvn -o verify` (offline, local repository `/opt/m2`, JUnit Jupiter 5.10.1).
- Examples: `java -cp target/classes examples/particle/Main.java` from the root,
  the desktop one from `examples/spring/opengl` so it finds its font.

## Behaviour worth remembering

- `Spring.fps(n)` divides a nanosecond resolution duration, so it truncates:
  `fps(60)` is `0.016666666`, not `1.0/60`, and `fps(0)` throws
  `ArithmeticException` (the original panics).
- The spring clamps negative frequency and damping to zero, treats a frequency
  below machine epsilon as no motion, and keeps the three damping regimes with
  thresholds `1 ± epsilon`, where epsilon is `Math.nextAfter(1, 2) - 1`.
- `Point` and `Vector` are Go style values: mutable fields, `copy()`,
  `equals` comparing with `==` (so `-0.0` equals `0.0` and a NaN equals
  nothing), and a hash code consistent with that.
- `toString` reproduces Go's `fmt` output: `{x y z}` for points and vectors,
  `&{{...} {...} {...} dt}` for a projectile, with each double printed as the
  shortest decimal that round trips, in exponent form when the decimal exponent
  is below -4 or at least 6 (Go's `'g'` with `eprec = 6`). Java's
  `Double.toString` gives the same digits but never fewer than two, so
  `Values.format` shortens two digit results when one digit round trips.
- The terminal examples carry a small port of the Bubble Tea runtime: raw mode
  through `stty`, hidden cursor, a 60 Hz renderer that clears the lines it
  painted and skips unchanged ones, and on exit a final frame, a cleared last
  line, `ESC[?1002l ESC[?1003l`, a shown cursor and the restored terminal mode.

## Environment notes

- `PATH` needs `/opt/java/openjdk/bin`; Go lives in `/usr/local/go/bin` with
  `GOMODCACHE=/opt/go/pkg/mod` if the original is ever needed for comparison.
- The agent's own shell runs inside tmux: never run `tmux kill-server`, only
  `tmux kill-session -t <name>`.
- Heredocs with tab characters confuse the terminal tool; write files with the
  editor instead.
