# Harmonica (Java)

Physics-based animation library: a damped spring simulator and a projectile simulator. The
repository is a Java port of Charm's Go library; nothing Go is left in it.

## Layout

- `src/main/java/io/github/harmonica/` — the library: `Spring`, `Projectile`, `Point`, `Vector` and
  the package-private `GoFloat` formatter.
- `src/test/java/io/github/harmonica/` — JUnit Jupiter tests, one class per area: `ProjectileTest`
  (the port of the Go `projectile_test.go`), `SpringFpsTest`, `SpringParametersTest`,
  `SpringMotionTest`, `ProjectileMotionTest`, `ValueSemanticsTest`, `TextFormTest`.
- `examples/particle/Main.java`, `examples/spring/tui/Main.java`,
  `examples/spring/opengl/Main.java` — one self-contained source file each, run with the JDK source
  launcher; the windowed one loads `JetBrainsMono-Regular.ttf` from its own directory.
- `pom.xml`, `checkstyle.xml`, `.github/workflows/{build,lint,soft-serve}.yml`.

## Build

```sh
export JAVA_HOME=/opt/java/openjdk PATH=$JAVA_HOME/bin:$PATH
mvn -o verify            # offline, the local repository is /opt/m2
mvn -o checkstyle:check  # checkstyle:checkstyle needs the site skin, which is not cached offline
```

Compile each example on its own, they all declare a class called `Main`:

```sh
javac -d target/examples/particle -cp target/classes examples/particle/Main.java
```

## Behaviour the port has to keep

- `Spring.fps(n)` mirrors Go's `(time.Second / time.Duration(n)).Seconds()`: the frame length is a
  whole number of nanoseconds, so `fps(60)` is `0.016666666`, not `1.0/60`. `fps(0)` throws
  `ArithmeticException` where Go panics.
- The spring keeps Go's parameter rules: both parameters clamped at 0, no motion below a machine
  epsilon angular frequency, and the critical band of exactly 1 ± machine epsilon (four doubles)
  around a damping ratio of 1.
- `Point` and `Vector` are mutable value carriers: `equals` compares coordinate by coordinate like
  Go's `==` (so a NaN coordinate never compares equal and the two zeros do), and a projectile
  copies values in and out.
- `toString` of `Point`, `Vector` and `Projectile` reproduces `fmt.Sprint` of the Go values,
  including Go's `%g` layout (`1e+06`, `1e-05`, `+Inf`, `NaN`, `-0`) and the `&{...}` of a pointer.
  `GoFloat` derives the digits from `Double.toString`, which since JDK 19 is the shortest decimal
  that round-trips, and shortens the one case where Java keeps a second digit that Go drops.
- The terminal examples reproduce what the Bubble Tea runtime did: raw mode, hidden cursor, a frame
  and a render tick of 1/60 s, half a second of delay before the animation starts, and on the way
  out a last repaint, an erase of the line the cursor ends on, the cursor shown again and the
  terminal mode restored.

## Notes from the port

- Go's `math.Exp` and the JDK's `Math.exp` differ in the last bit, which the over-damped formula
  amplifies for damping ratios within about 1e-7 of 1 (catastrophic cancellation in
  `1/(2*zb)`); everywhere else the two agree to about 1e-13 relative.
- The TUI example's `3/4*time.Second` is an integer division that comes out as zero, so the
  original quits as soon as the sprite arrives; the port does the same.
- Verify the terminal examples with tmux: `tmux new-session -d -x 120 -y 40`, run them, then
  `tmux capture-pane -p`. The particle example ends on an empty screen, the TUI example on five
  rows of slashes at column 60 with the help line erased.
- The Go original is still in the history (`git show 0ff76e4:spring.go`), which is how to get a
  reference to compare numbers and printed values against.
