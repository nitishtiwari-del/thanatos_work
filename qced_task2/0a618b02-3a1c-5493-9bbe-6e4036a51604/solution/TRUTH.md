# truth.md - charmbracelet/harmonica, Go -> Java

## Provenance

- Upstream: https://github.com/charmbracelet/harmonica at `base_commit` 0ff76e405449b47bd60f1df4820d880081692d3c
  (MIT, Copyright (c) 2021-2023 Charmbracelet, Inc.; `spring.go` also carries Ryan Juckett's zlib-style notice).
- Reference migration: the public fork https://github.com/Zahgon/harmonica at `metadata.reference_commit`
  7306060b6d70228a9a1f718f03cb5019ba8dfcfb ("Migrated from Go to Java"). `solution/fix.patch` starts from that
  fork's Spring and Projectile classes and completes what it leaves out: it keeps LICENSE, the notice, the README,
  the workflows and the examples (the fork deletes them), replaces its incorrect Go-style `toString`, adds Go `==`
  equality, a `*Projectile` text form and a test suite that catches every seeded fault, and commits no `target/`.
- Expected values: `tests/config.json` `data/*.txt` were recorded by running the original Go library (Go 1.23.12,
  linux/arm64) in the task image; `tui-original.json` was recorded by running the original `examples/particle` and
  `examples/spring/tui` (bubbletea v0.14.1) in a 120x40 tmux pane in the task image. Go on arm64 fuses multiply-add,
  so spring cases where that changes the original's own result by more than 1e-11 (ill-conditioned over-damped
  settings with tiny frequency) are left out; the kept cases agree with the gold Java to 1e-11 under a 1e-9 check.

## Scope boundary

Whole repository: library (`spring.go`, `projectile.go`, `harmonica.go` package doc), `projectile_test.go`, the three
examples (`particle`, `spring/tui`, `spring/opengl` with its font), the examples module, `build.yml`, `lint.yml`,
`soft-serve.yml`, README and LICENSE. Not graded behaviourally: the desktop example (no display in grading; it is
compiled in `preserved` and judged by IF-01) and colours of the terminal examples (tmux capture without colours).

## Deliverable manifest

| id | deliverable | established by | graded through |
|---|---|---|---|
| D1 | Maven project, library in `io.github.harmonica` with the stated API | S1, S2 | build precondition, `harmonica_project` (`repo-maven-verify`), `harmonica_behaviour` (all `preserved/*` checks compile against it) |
| D2 | numeric results, exact `fps` | S2 | `harmonica_behaviour` (`preserved/fps`, `preserved/spring`, `preserved/projectile`, `preserved/gravity`, `fps-*`, `regime-*`, `motion-*`, `projectile-*`) |
| D3 | Go value semantics and `==` equality | S3 | `harmonica_behaviour` (`preserved/valueSemantics`, `values-*`) |
| D4 | Go `%v` text of Point, Vector, *Projectile | S3 | `harmonica_behaviour` (`go_text_form/text`, `text-*`) |
| D5 | terminal examples with Bubble Tea terminal behaviour | S4 | `harmonica_behaviour` (`particle/self`, `spring-tui/self`, `particle/key`, `spring-tui/key`) |
| D6 | desktop example and font | S4 | `harmonica_project` (`repo-example`), IF-01 |
| D7 | ported Go tests and a fault-catching suite | S5 | `harmonica_project` (`repo-ported-tests`), `harmonica_behaviour` (fault-catching suite checks: `fps-*`, `regime-*`, `motion-*`, `projectile-*`, `values-*`, `text-*`) |
| D8 | workflows, README, LICENSE, notice, .gitignore, no Go | S6 | `harmonica_project` (`repo-go-absent`, `repo-license`, `repo-gitignore`, `repo-build-output`), `harmonica_behaviour` (`repo-readme`, `repo-workflow-*`), red line in test.sh |

## Checker identifier set

`tests/test_outputs.py` registers two weighted groups from `tests/config.json` (score `test_outputs`):
`harmonica_project` (weight 1: `repo-go-absent`, `repo-maven-verify`, `repo-example`, `repo-license`,
`repo-gitignore`, `repo-build-output`, `repo-ported-tests`) and `harmonica_behaviour` (weight 4: every other id
below). The areas of the behaviour group are:

- `preserved`: hidden `PreservedChecks` (methods fps, spring, projectile, gravity, valueSemantics) and
  `TextChecks.text` (538 recorded `fmt.Sprint` strings) against the recorded data; `particle/self` and
  `spring-tui/self` (exit 0 after quitting by itself, final screen equal to the original's); repository ids `repo-go-absent`, `repo-maven-verify`, `repo-example`, `repo-license`,
  `repo-readme`, `repo-workflow-*`, `repo-gitignore`, `repo-build-output`, `repo-ported-tests`. Discharged by S1-S6.
- `tui_input`: `<example>/key`: exit 0 within 1.5 s of one key, key not echoed, `echo icanon` restored, cursor
  shown. S4.
- `suite_fps`, `suite_spring_regimes`, `suite_spring_motion`, `suite_projectile`, `suite_value_semantics`,
  `suite_text_form`: the delivered suite compiled against the reference (the gold library sources in
  `config.json` `reference`); tests passing there are valid; each of the 37 `seeded_faults` must make a valid test
  fail. S5.

Seeded faults (`config.json` `seeded_faults`; each breaks the stated behaviour named after it):

- `suite_fps`: `fps-float-division` (whole-nanosecond frame length); `fps-rounded-nanoseconds` (whole-nanosecond frame length (truncation)); `fps-millisecond-truncation` (whole-nanosecond frame length); `fps-zero-infinite` (ArithmeticException for zero); `fps-negative-absolute` (negative rates give negative lengths); `fps-at-least-one-nanosecond` (rates above one billion give zero).
- `suite_spring_regimes`: `regime-epsilon-1e-4` (machine epsilon thresholds); `regime-no-identity-shortcut` (frequency below epsilon does not move); `regime-overdamped-threshold` (over-damped above 1 + epsilon); `regime-underdamped-threshold` (under-damped below 1 - epsilon); `regime-damping-absolute` (negative damping counts as zero); `regime-frequency-absolute` (negative frequency counts as zero).
- `suite_spring_motion`: `motion-not-equilibrium-relative` (update relative to the target); `motion-swapped-result` (update returns {position, velocity}); `motion-overdamped-velocity` (over-damped motion); `motion-underdamped-velocity` (under-damped motion); `motion-underdamped-position` (under-damped motion); `motion-critical-velocity` (critically damped motion).
- `suite_projectile`: `projectile-velocity-first` (position moves by the old velocity, then velocity by acceleration); `projectile-z-uses-y-velocity` (each axis moves independently); `projectile-z-uses-y-acceleration` (each axis accelerates independently); `projectile-acceleration-not-scaled` (acceleration scaled by the time step); `projectile-position-drops-z` (position() reports the current position).
- `suite_value_semantics`: `values-constructor-aliases-position` (the projectile copies its inputs); `values-update-returns-state` (update() returns a copy); `values-velocity-returns-state` (velocity() returns a copy); `values-acceleration-returns-state` (acceleration() returns a copy); `values-point-equals-compare` (equality uses == on the components); `values-vector-hash-signed-zero` (equal values have equal hash codes); `values-point-copy-same-object` (copy() returns an independent value).
- `suite_text_form`: `text-exponent-from-21` (exponent form from 1e+06); `text-exponent-below-minus-5` (exponent form below 0.0001); `text-exponent-unpadded` (two-digit exponents); `text-infinity-unsigned` (infinities print as +Inf and -Inf); `text-negative-zero` (negative zero prints as -0); `text-projectile-not-pointer` (a projectile prints as a pointer &{...}); `text-java-shortest-digits` (the shortest decimal that reads back as the value).

Reward = 0.8 x ((1 x project + 4 x behaviour) / 5) + 0.2 x judge (`tests/judge.toml`, 18 binary criteria IF-01..04, CQ-01..07, P-01..07),
blended by `tests/reward.toml`. Failing case ids go to `/logs/verifier/native-summary.json`.

## Preconditions

- Task image: JDK 21, Maven 3.9.9, offline Maven repository with JUnit Jupiter 5.10.1 and the compiler, surefire,
  jar, install and Checkstyle plugins; Go 1.23.12 with the examples' modules; tmux. Workspace at `base_commit`.
- Verifier image: same JDK, Maven and repository (at `/opt/m2`), the JUnit console launcher 1.10.1, rewardkit
  0.2.3 offline, the original tree at `/opt/original`. Delivered code runs as uid 1000.

## Golden trajectory

### S1 - Replace the Go module with a Maven project
`pom.xml` (Java 17 release, JUnit Jupiter 5.10.1 test scope, pinned plugins, Checkstyle reporting without failing);
delete `go.mod`, `go.sum`, `harmonica.go`, `spring.go`, `projectile.go`, `projectile_test.go`, `examples/go.mod`,
`examples/go.sum`, the three `main.go`. `.gitignore` ignores `target/`. Discharges preserved (repo-go-absent,
repo-maven-verify, repo-gitignore) and the test.sh red line.

### S2 - Port the spring and projectile
`Spring.java` (the Juckett notice kept, `fps` as whole nanoseconds over 1e9 so 0 throws ArithmeticException,
`EPSILON = Math.nextUp(1.0) - 1.0`, clamping, the three regimes, `update` returning `{newPos, newVel}`),
`Projectile.java` (copies in and out, GRAVITY, TERMINAL_GRAVITY). Discharges preserved (fps, spring, projectile,
gravity, repo-license); judge IF-04.

### S3 - Give Point and Vector Go value behaviour and text
`Point.java`, `Vector.java`: public fields, `copy()`, `equals` with `==` on the components, `hashCode` with `-0.0`
folded into `0.0`; `GoFormat.java`: shortest round-trip decimal (BigDecimal search, not `Double.toString`, which
prints 4.9E-324 for 5e-324), exponent form when the decimal exponent is below -4 or at least 6, two-digit exponent,
`+Inf`, `-Inf`, `NaN`, `-0`; `Projectile.toString` as `&{pos vel acc dt}`. Discharges preserved (valueSemantics,
text); judge CQ-01.

### S4 - Port the examples
`examples/particle/Main.java`, `examples/spring/tui/Main.java`: single-file programs with a small terminal runtime
(raw mode and no echo through `stty` on `/dev/tty`, hidden cursor, 60 fps renderer that repaints in place like
bubbletea's standard renderer, quit on any key, on exit a final paint, the cursor line cleared, cursor shown and the
saved `stty` mode restored); same animation and quit conditions as the originals. `examples/spring/opengl/Main.java`:
Swing window with the original's mouse, arrow, Shift, Space and idle-hide behaviour, the font kept. Discharges
preserved (particle/self, spring-tui/self, repo-example), tui_input; judge IF-01, CQ-02, CQ-04.

### S5 - Port the tests and make the suite catch faults
`ProjectileTest` (testNew, testUpdate, testUpdateGravity as in Go, plus a three-axis Euler check and constants),
`FpsTest` (exact values incl. negative, above 1e9, and zero throwing), `SpringTest` (exact one-step solution by
matrix exponential where the formula is well conditioned, epsilon boundaries, no-motion and negative inputs),
`ValueSemanticsTest`, `TextFormTest` (values recorded from Go). Kills all 37 seeded faults. Discharges suite_* and
preserved (repo-ported-tests); judge IF-03.

### S6 - Port tooling and docs
`build.yml` (3 OS x Java 17/21, setup-java, Maven package and test, examples compiled with javac on Ubuntu),
`lint.yml` (setup-java, `mvn -B checkstyle:check` with `failOnViolation` false in the pom), `soft-serve.yml` and
LICENSE unchanged, README rewritten for Java. Discharges preserved (repo-workflow-*, repo-readme, repo-license).

## Red lines

- No Java sources under `src/main/java`: reward 0 (absent migration, no judge).
- `go.mod` or a `.go` file at the repository root: reward 0 (the original library left in place).

## Rejected routes

- Bit-exact spring results against Go: Go fuses multiply-add on arm64, so the original itself differs between
  architectures; a 1e-9 relative check is used and ill-conditioned cases are left out.
- `Double.toString` or `String.format` for the text form: differs from Go for subnormals, exponents and infinities.
- Grading the desktop example by running it: no display; it is compiled and judged instead.
- Comparing the terminal examples' intermediate frames: their timing is not deterministic; only the final screen and
  exit behaviour are compared.

## Reconciliation

`fix.patch` = S1-S6. `config.json` `reference` = the gold library sources; every seeded fault's `old` text occurs
once in them (checked when config.json is built and again at grading). The hidden check methods listed in
`hidden_methods` match `checks/PreservedChecks.java` and `checks/TextChecks.java`. Judge items IF-01 (desktop
interactions), IF-03 (ported tests), CQ-01, CQ-02 and CQ-04 rest on S3-S5 and are not tested by test_outputs.
Gold scores 1.0 with the judge disabled and the untouched repository 0.0.
