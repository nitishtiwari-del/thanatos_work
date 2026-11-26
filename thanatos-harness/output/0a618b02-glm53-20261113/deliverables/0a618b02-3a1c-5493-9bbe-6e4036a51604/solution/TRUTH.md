# truth.md - charmbracelet/harmonica, Go -> Java

## Provenance

- Upstream: https://github.com/charmbracelet/harmonica at `base_commit` 0ff76e405449b47bd60f1df4820d880081692d3c
  (MIT, Copyright (c) 2021-2023 Charmbracelet, Inc.; `spring.go` also carries Ryan Juckett's zlib-style notice).
- Reference migration: the public fork https://github.com/Zahgon/harmonica at `metadata.reference_commit`
  7306060b6d70228a9a1f718f03cb5019ba8dfcfb ("Migrated from Go to Java"). `solution/fix.patch` starts from that
  fork's Spring and Projectile classes and completes what it leaves out: it keeps LICENSE, the notice, the README,
  the workflows and the examples (the fork deletes them), replaces its incorrect Go-style `toString`, adds Go `==`
  equality, a `*Projectile` text form and a test suite that catches every seeded fault, and commits no `target/`.
- Expected values: `tests/config.json` `data/<group>.txt` were recorded by running the original Go library (Go
  1.23.12, linux/arm64) in the task image, twice, with byte-identical results (recorder: a Go driver built in a copy
  of the original module, fed the same input lines the hidden checks replay); `tui-original.json` was recorded by running the original `examples/particle` and
  `examples/spring/tui` (bubbletea v0.14.1) in a 120x40 tmux pane in the task image. Go on arm64 fuses multiply-add,
  so spring cases where that changes the original's own result by more than 1e-11 (ill-conditioned over-damped
  settings with tiny frequency) are left out; the kept cases agree with the gold Java to 1e-11 under a 1e-9 check.

## Scope boundary

Whole repository: library (`spring.go`, `projectile.go`, `harmonica.go` package doc), `projectile_test.go`, the three
examples (`particle`, `spring/tui`, `spring/opengl` with its font), the examples module, `build.yml`, `lint.yml`,
`soft-serve.yml`, README and LICENSE. Not graded behaviourally: the desktop example (no display in grading; it is
compiled in `repository` and judged by IF-01) and colours of the terminal examples (tmux capture without colours).

## Deliverable manifest

| id | deliverable | established by | graded through |
|---|---|---|---|
| D1 | Maven project, library in `io.github.harmonica` with the stated API | S1, S2 | build precondition, `repository` (`repo-maven-verify`), every area group (the hidden `AreaChecks` compile against it) |
| D2 | numeric results, exact `fps` | S2 | `fps`, `spring_rules`, `spring_underdamped`, `spring_critical`, `spring_overdamped`, `projectile` (`area/*` checks) |
| D3 | Go value semantics and `==` equality | S3 | `value_copies`, `equality_hash` (`area/*` checks) |
| D4 | Go `%v` text of Point, Vector, *Projectile | S3 | `text_numbers`, `text_special`, `text_layout` (`area/*` checks) |
| D5 | terminal examples with Bubble Tea terminal behaviour | S4 | `terminal_examples` (`particle/self`, `spring-tui/self`, `particle/key`, `spring-tui/key`) |
| D6 | desktop example and font | S4 | `repository` (`repo-example`), IF-01 |
| D7 | ported Go tests and a fault-catching suite | S5 | `repository` (`repo-ported-tests`), the seeded faults of every area group |
| D8 | workflows, README, LICENSE, notice, .gitignore, no Go | S6 | `repository` (`repo-go-absent`, `repo-license`, `repo-gitignore`, `repo-build-output`, `repo-readme`, `repo-workflow-*`), red line in test.sh |

## Checker identifier set

`tests/test_outputs.py` registers 13 groups of weight 1 from `tests/config.json` (score `test_outputs` = share of groups passed); a group passes only when every check in it passes.

- `repository`: `repo-go-absent`, `repo-maven-verify`, `repo-ported-tests`, `repo-example`, `repo-license`, `repo-gitignore`, `repo-build-output`, `repo-readme`, `repo-workflow-build.yml`, `repo-workflow-lint.yml`, `repo-workflow-build-matrix`, `repo-workflow-build-test`, `repo-workflow-build-examples`, `repo-workflow-lint`, `repo-workflow-soft-serve`, `equality-point-compare-bits`, `equality-point-identity-shortcut`, `equality-point-x-hash-signed-zero`, `equality-point-x-nan-equal`, `equality-point-x-signed-zero-unequal`, `equality-point-y-hash-signed-zero`, `equality-point-y-nan-equal`, `equality-point-y-signed-zero-unequal`, `equality-point-z-hash-signed-zero`, `equality-point-z-nan-equal`, `equality-point-z-signed-zero-unequal`, `equality-vector-compare-bits`, `equality-vector-identity-shortcut`, `equality-vector-x-hash-signed-zero`, `equality-vector-x-nan-equal`, `equality-vector-x-signed-zero-unequal`, `equality-vector-y-hash-signed-zero`, `equality-vector-y-nan-equal`, `equality-vector-y-signed-zero-unequal`, `equality-vector-z-hash-signed-zero`, `equality-vector-z-nan-equal`, `equality-vector-z-signed-zero-unequal`, `fps-signed-magnitude`, `spring-identity-nan-frequency`, `spring-nan-damping-overdamped`, `spring-nan-damping-underdamped`, `text-infinity-java`, `text-infinity-unsigned`, `text-nan-missing`, `text-nan-signed`, `text-negative-infinity-java`, `text-negative-zero`, `text-positive-zero-signed`, `text-subnormal-flushed`, `text-subnormal-java-digits`, `text-subnormal-seventeen-digits`, `text-zero-java`. S1, S5, S6.
- `terminal_examples`: `particle/self`, `spring-tui/self` (exit 0 after quitting by itself, final screen equal to the original's in a 120x40 tmux pane); `particle/key`, `spring-tui/key` (exit 0 within 1.5 s of one key, key not echoed, `echo icanon` restored, cursor shown). S4.
- Eleven area groups. Each holds `area/<group>` (the hidden `AreaChecks` method for the area replays the recorded inputs of `data/<group>.txt` through the delivered API: fps bit for bit, numbers within 1e-9 relative plus 1e-12, text and Go `==` exactly, plus the stated Java-only rules that equal values hash alike and that a Point never equals a Vector or null) and the area's seeded faults: the delivered suite is compiled against the reference (the gold library sources in `config.json` `reference`), tests passing there are valid, and each fault (applied alone; only the faulty file is recompiled) must make a valid test fail; a run that hangs past ten times the clean run (at least 120 s) counts as detected. S2, S3, S5.

| group | recorded cases | seeded faults |
|---|---|---|
| `fps` | 535 | 16 |
| `spring_rules` | 1015 | 28 |
| `spring_underdamped` | 1027 | 14 |
| `spring_critical` | 291 | 10 |
| `spring_overdamped` | 631 | 12 |
| `projectile` | 109 | 26 |
| `value_copies` | 31 | 28 |
| `equality_hash` | 104 | 32 |
| `text_numbers` | 1054 | 27 |
| `text_special` | 56 | 8 |
| `text_layout` | 37 | 18 |

Shared pool (37 faults, `config.json` `shared_pool`, stated in the instruction's Scoring section): every kept fault whose changed behaviour is confined to signed zeros, NaN, infinities or subnormal values. The rule picks them by class only. Each pool fault stays listed under its own area and also belongs to every library area group: one left undetected fails all 11 area groups; `repository` and `terminal_examples` do not hold the pool, since they grade the repository and the terminal programs, not the library's test suite. Pool: `equality-point-compare-bits`, `equality-point-identity-shortcut`, `equality-point-x-hash-signed-zero`, `equality-point-x-nan-equal`, `equality-point-x-signed-zero-unequal`, `equality-point-y-hash-signed-zero`, `equality-point-y-nan-equal`, `equality-point-y-signed-zero-unequal`, `equality-point-z-hash-signed-zero`, `equality-point-z-nan-equal`, `equality-point-z-signed-zero-unequal`, `equality-vector-compare-bits`, `equality-vector-identity-shortcut`, `equality-vector-x-hash-signed-zero`, `equality-vector-x-nan-equal`, `equality-vector-x-signed-zero-unequal`, `equality-vector-y-hash-signed-zero`, `equality-vector-y-nan-equal`, `equality-vector-y-signed-zero-unequal`, `equality-vector-z-hash-signed-zero`, `equality-vector-z-nan-equal`, `equality-vector-z-signed-zero-unequal`, `fps-signed-magnitude`, `spring-identity-nan-frequency`, `spring-nan-damping-overdamped`, `spring-nan-damping-underdamped`, `text-infinity-java`, `text-infinity-unsigned`, `text-nan-missing`, `text-nan-signed`, `text-negative-infinity-java`, `text-negative-zero`, `text-positive-zero-signed`, `text-subnormal-flushed`, `text-subnormal-java-digits`, `text-subnormal-seventeen-digits`, `text-zero-java`.

Seeded faults (219; `config.json` `seeded_faults`; each id names the behaviour it breaks, and every one was checked to change at least one recorded result of the original and to be detected by the gold suite):

- `fps`: `fps-zero-infinity` (zero rate throws ArithmeticException); `fps-zero-returns-zero` (zero rate throws ArithmeticException); `fps-zero-illegal-argument` (zero rate throws ArithmeticException); `fps-float-division` (whole-nanosecond frame length); `fps-rounded-nanoseconds` (nanoseconds truncated, not rounded); `fps-ceiling-nanoseconds` (nanoseconds truncated, not rounded up); `fps-floor-division` (negative rates truncate toward zero); `fps-negative-absolute` (negative rates give negative lengths); `fps-signed-magnitude` (rates below -1e9 give positive zero); `fps-millisecond-truncation` (whole-nanosecond frame length); `fps-microsecond-truncation` (whole-nanosecond frame length); `fps-scaled-by-reciprocal` (nanoseconds divided by 1e9, bit for bit); `fps-float-nanoseconds` (nanoseconds converted exactly); `fps-double-quotient` (integer nanosecond division); `fps-at-least-one-nanosecond` (rates above one billion give zero); `fps-int-min-throws` (Integer.MIN_VALUE gives zero).
- `spring_rules`: `spring-epsilon-1e-4` (machine-epsilon thresholds); `spring-epsilon-1e-9` (machine-epsilon thresholds); `spring-epsilon-min-value` (machine-epsilon thresholds); `spring-epsilon-half-ulp` (machine-epsilon thresholds); `spring-epsilon-float` (machine-epsilon thresholds); `spring-no-identity-shortcut` (zero frequency does not move); `spring-identity-zero-only` (frequency below epsilon does not move); `spring-identity-at-epsilon` (frequency of exactly epsilon moves); `spring-identity-nan-frequency` (NaN frequency follows the regime rules); `spring-frequency-absolute` (negative frequency counts as zero); `spring-damping-absolute` (negative damping counts as zero); `spring-damping-not-clamped` (negative damping counts as zero); `spring-time-step-clamped` (the time step is used as given (negative steps run backwards)); `spring-overdamped-threshold` (over-damped above 1 + epsilon); `spring-overdamped-at-boundary` (exactly 1 + epsilon is critical); `spring-underdamped-threshold` (under-damped below 1 - epsilon); `spring-underdamped-at-boundary` (exactly 1 - epsilon is critical); `spring-underdamped-below-one` (within epsilon below 1 is critical); `spring-nan-damping-underdamped` (NaN damping follows the regime rules (critical)); `spring-nan-damping-overdamped` (NaN damping follows the regime rules (critical)); `spring-identity-moves-with-velocity` (a spring without frequency does not move); `spring-identity-stops-velocity` (a spring without frequency keeps its velocity); `spring-identity-snaps-to-target` (a spring without frequency keeps its position); `spring-update-absolute-position` (update works relative to the target); `spring-update-target-sign` (update works relative to the target); `spring-update-target-not-restored` (update returns an absolute position); `spring-update-swapped-result` (update returns {position, velocity}); `spring-update-velocity-absolute` (velocity depends on the offset from the target).
- `spring_underdamped`: `under-growing-envelope` (underdamped motion); `under-alpha-no-sqrt` (underdamped motion); `under-alpha-undamped` (underdamped motion); `under-alpha-ratio-not-squared` (underdamped motion); `under-sine-frequency` (underdamped motion); `under-pos-pos-sign` (underdamped motion); `under-pos-pos-cos-only` (underdamped motion); `under-pos-vel-frequency` (underdamped motion); `under-pos-vel-unscaled` (underdamped motion); `under-vel-pos-sign` (underdamped motion); `under-vel-pos-drops-damping` (underdamped motion); `under-vel-pos-frequency` (underdamped motion); `under-vel-vel-sign` (underdamped motion); `under-vel-vel-cos-only` (underdamped motion).
- `spring_critical`: `critical-growing` (critical motion); `critical-time-exp-no-step` (critical motion); `critical-pos-pos-exp-only` (critical motion); `critical-pos-pos-sign` (critical motion); `critical-pos-vel-frequency` (critical motion); `critical-pos-vel-zero` (critical motion); `critical-vel-pos-frequency-once` (critical motion); `critical-vel-pos-sign` (critical motion); `critical-vel-vel-sign` (critical motion); `critical-vel-vel-exp-only` (critical motion).
- `spring_overdamped`: `over-za-sign` (overdamped motion); `over-zb-no-sqrt` (overdamped motion); `over-zb-ratio-not-squared` (overdamped motion); `over-e2-from-z1` (overdamped motion); `over-inverse-zb` (overdamped motion); `over-pos-pos-drops-e2` (overdamped motion); `over-pos-pos-z1` (overdamped motion); `over-pos-vel-sign` (overdamped motion); `over-vel-pos-z1` (overdamped motion); `over-vel-pos-drops-e2` (overdamped motion); `over-vel-vel-sign` (overdamped motion); `over-vel-vel-e-terms` (overdamped motion).
- `projectile`: `projectile-x-position-unscaled` (x position moves by velocity times the time step); `projectile-x-velocity-unscaled` (x velocity changes by acceleration times the time step); `projectile-x-position-uses-y` (each axis moves by its own velocity (x)); `projectile-x-velocity-uses-y` (each axis accelerates by its own acceleration (x)); `projectile-x-velocity-subtracts` (x velocity adds the acceleration); `projectile-x-velocity-first` (x position moves by the old velocity, then the velocity changes); `projectile-y-position-unscaled` (y position moves by velocity times the time step); `projectile-y-velocity-unscaled` (y velocity changes by acceleration times the time step); `projectile-y-position-uses-z` (each axis moves by its own velocity (y)); `projectile-y-velocity-uses-z` (each axis accelerates by its own acceleration (y)); `projectile-y-velocity-subtracts` (y velocity adds the acceleration); `projectile-y-velocity-first` (y position moves by the old velocity, then the velocity changes); `projectile-z-position-unscaled` (z position moves by velocity times the time step); `projectile-z-velocity-unscaled` (z velocity changes by acceleration times the time step); `projectile-z-position-uses-x` (each axis moves by its own velocity (z)); `projectile-z-velocity-uses-x` (each axis accelerates by its own acceleration (z)); `projectile-z-velocity-subtracts` (z velocity adds the acceleration); `projectile-z-velocity-first` (z position moves by the old velocity, then the velocity changes); `projectile-update-returns-previous` (update returns the new position); `projectile-position-drops-z` (position() reports the current position); `projectile-velocity-initial` (velocity() reports the current velocity); `projectile-float-time-step` (the time step keeps double precision); `projectile-gravity-sign` (Gravity points down); `projectile-terminal-gravity-sign` (TerminalGravity points up the terminal); `projectile-gravity-9-8` (Gravity value); `projectile-terminal-gravity-9-8` (TerminalGravity value).
- `value_copies`: `copies-constructor-aliases-pos` (the projectile keeps its own copy of each argument); `copies-constructor-pos-drops-x` (the projectile keeps an equal copy of each argument); `copies-constructor-pos-drops-y` (the projectile keeps an equal copy of each argument); `copies-constructor-pos-drops-z` (the projectile keeps an equal copy of each argument); `copies-constructor-aliases-vel` (the projectile keeps its own copy of each argument); `copies-constructor-vel-drops-x` (the projectile keeps an equal copy of each argument); `copies-constructor-vel-drops-y` (the projectile keeps an equal copy of each argument); `copies-constructor-vel-drops-z` (the projectile keeps an equal copy of each argument); `copies-constructor-aliases-acc` (the projectile keeps its own copy of each argument); `copies-constructor-acc-drops-x` (the projectile keeps an equal copy of each argument); `copies-constructor-acc-drops-y` (the projectile keeps an equal copy of each argument); `copies-constructor-acc-drops-z` (the projectile keeps an equal copy of each argument); `copies-update-returns-state` (update() returns a copy); `copies-position-returns-state` (position() returns a copy); `copies-velocity-returns-state` (velocity() returns a copy); `copies-acceleration-returns-state` (acceleration() returns a copy); `copies-update-shared-result` (every update() call returns a new independent value); `copies-position-shared-result` (every position() call returns a new independent value); `copies-velocity-shared-result` (every velocity() call returns a new independent value); `copies-acceleration-shared-result` (every acceleration() call returns a new independent value); `copies-point-copy-same-object` (copy() returns an independent value); `copies-point-copy-drops-x` (copy() returns an equal value); `copies-point-copy-drops-y` (copy() returns an equal value); `copies-point-copy-drops-z` (copy() returns an equal value); `copies-vector-copy-same-object` (copy() returns an independent value); `copies-vector-copy-drops-x` (copy() returns an equal value); `copies-vector-copy-drops-y` (copy() returns an equal value); `copies-vector-copy-drops-z` (copy() returns an equal value).
- `equality_hash`: `equality-point-ignores-x` (equals compares x); `equality-point-x-signed-zero-unequal` (0.0 equals -0.0 in x); `equality-point-x-nan-equal` (NaN in x is never equal); `equality-point-x-hash-signed-zero` (equal values hash alike (-0.0 in x)); `equality-point-ignores-y` (equals compares y); `equality-point-y-signed-zero-unequal` (0.0 equals -0.0 in y); `equality-point-y-nan-equal` (NaN in y is never equal); `equality-point-y-hash-signed-zero` (equal values hash alike (-0.0 in y)); `equality-point-ignores-z` (equals compares z); `equality-point-z-signed-zero-unequal` (0.0 equals -0.0 in z); `equality-point-z-nan-equal` (NaN in z is never equal); `equality-point-z-hash-signed-zero` (equal values hash alike (-0.0 in z)); `equality-point-equals-vector` (a Point never equals a Vector); `equality-point-null-throws` (a Point never equals null); `equality-point-identity-shortcut` (a value with a NaN component does not equal itself); `equality-point-compare-bits` (equality is Go ==, not Double.compare); `equality-vector-ignores-x` (equals compares x); `equality-vector-x-signed-zero-unequal` (0.0 equals -0.0 in x); `equality-vector-x-nan-equal` (NaN in x is never equal); `equality-vector-x-hash-signed-zero` (equal values hash alike (-0.0 in x)); `equality-vector-ignores-y` (equals compares y); `equality-vector-y-signed-zero-unequal` (0.0 equals -0.0 in y); `equality-vector-y-nan-equal` (NaN in y is never equal); `equality-vector-y-hash-signed-zero` (equal values hash alike (-0.0 in y)); `equality-vector-ignores-z` (equals compares z); `equality-vector-z-signed-zero-unequal` (0.0 equals -0.0 in z); `equality-vector-z-nan-equal` (NaN in z is never equal); `equality-vector-z-hash-signed-zero` (equal values hash alike (-0.0 in z)); `equality-vector-equals-point` (a Vector never equals a Point); `equality-vector-null-throws` (a Vector never equals null); `equality-vector-identity-shortcut` (a value with a NaN component does not equal itself); `equality-vector-compare-bits` (equality is Go ==, not Double.compare).
- `text_numbers`: `text-exponent-from-21` (exponent form from 1e+06); `text-exponent-from-7` (exponent form from 1e+06); `text-exponent-from-5` (decimal form below 1e+06); `text-exponent-below-minus-5` (exponent form below 0.0001); `text-exponent-below-minus-3` (decimal form down to 0.0001); `text-exponent-unpadded` (two-digit exponents); `text-exponent-padding-through-10` (exponents of 10 and more are not padded); `text-exponent-padded-to-three` (exponents of 10 and more are not padded); `text-exponent-pad-positive-only` (negative one-digit exponents are padded); `text-exponent-pad-negative-only` (positive one-digit exponents are padded); `text-exponent-plus-omitted` (positive exponents carry +); `text-exponent-uppercase` (lower-case e); `text-exponent-mantissa-point-zero` (a one-digit mantissa has no decimal point); `text-integer-point-zero` (integral values print without a decimal point); `text-fraction-no-leading-zero` (values below one print a leading 0); `text-negative-exponent-form-unsigned` (negative values in exponent form keep the sign); `text-java-shortest-digits` (the shortest decimal that reads back as the value); `text-sixteen-digits-fall-back` (shortest digits up to 17); `text-fifteen-significant-digits` (shortest digits that read back); `text-seventeen-digits-half-up` (17-digit values round to nearest even); `text-seventeen-digits-truncated` (17-digit values round to nearest); `text-shortest-truncates` (the closest shortest decimal); `text-shortest-float-parse` (the decimal reads back as exactly the value); `text-subnormal-flushed` (subnormal values print their shortest decimal); `text-subnormal-seventeen-digits` (subnormal values print their shortest decimal); `text-subnormal-java-digits` (subnormal values print their shortest decimal); `text-largest-overflows` (the largest finite value prints its digits).
- `text_special`: `text-nan-missing` (NaN prints NaN); `text-nan-signed` (every NaN prints NaN); `text-infinity-unsigned` (infinities print as +Inf and -Inf); `text-infinity-java` (infinities print as +Inf and -Inf); `text-negative-infinity-java` (infinities print as +Inf and -Inf); `text-negative-zero` (negative zero prints as -0); `text-zero-java` (zeros print as 0 and -0); `text-positive-zero-signed` (positive zero prints as 0).
- `text_layout`: `text-point-commas` (Point prints {x y z}); `text-point-order` (Point prints its components in order); `text-point-field-names` (Point prints %v, not %+v); `text-point-pointer` (a Point value prints without &); `text-point-java-numbers` (Point components print as Go %v); `text-vector-commas` (Vector prints {x y z}); `text-vector-order` (Vector prints its components in order); `text-vector-field-names` (Vector prints %v, not %+v); `text-vector-pointer` (a Vector value prints without &); `text-vector-java-numbers` (Vector components print as Go %v); `text-projectile-not-pointer` (a projectile prints as a pointer &{...}); `text-projectile-velocity-first` (a projectile prints position, velocity, acceleration, time step); `text-projectile-no-time-step` (a projectile prints its time step); `text-projectile-java-time-step` (the time step prints as Go %v); `text-projectile-commas` (a projectile prints its fields separated by spaces); `text-projectile-field-names` (a projectile prints %v, not %+v); `text-projectile-acceleration-as-velocity` (a projectile prints its acceleration); `text-projectile-nested-pointers` (the projectile fields print as values).

Reward = 0.8 x (groups passed / 13) + 0.2 x judge (`tests/judge.toml`, 18 binary criteria IF-01..04, CQ-01..07, P-01..07), blended by `tests/reward.toml`. Failing case ids go to `/logs/verifier/native-summary.json`.

## Preconditions

- Task image: JDK 21, Maven 3.9.9, offline Maven repository with JUnit Jupiter 5.10.1 and the compiler, surefire,
  jar, install and Checkstyle plugins; Go 1.23.12 with the examples' modules; tmux. Workspace at `base_commit`.
- Verifier image: same JDK, Maven and repository (at `/opt/m2`), the JUnit console launcher 1.10.1, rewardkit
  0.2.3 offline, the original tree at `/opt/original`. Delivered code runs as uid 1000.

## Golden trajectory

### S1 - Replace the Go module with a Maven project
`pom.xml` (Java 17 release, JUnit Jupiter 5.10.1 test scope, pinned plugins, Checkstyle reporting without failing);
delete `go.mod`, `go.sum`, `harmonica.go`, `spring.go`, `projectile.go`, `projectile_test.go`, `examples/go.mod`,
`examples/go.sum`, the three `main.go`. `.gitignore` ignores `target/`. Discharges repository (repo-go-absent,
repo-maven-verify, repo-gitignore) and the test.sh red line.

### S2 - Port the spring and projectile
`Spring.java` (the Juckett notice kept, `fps` as whole nanoseconds over 1e9 so 0 throws ArithmeticException,
`EPSILON = Math.nextUp(1.0) - 1.0`, clamping, the three regimes, `update` returning `{newPos, newVel}`),
`Projectile.java` (copies in and out, GRAVITY, TERMINAL_GRAVITY). Discharges the `area/*` checks of fps, the
spring groups and projectile, and repo-license; judge IF-04.

### S3 - Give Point and Vector Go value behaviour and text
`Point.java`, `Vector.java`: public fields, `copy()`, `equals` with `==` on the components, `hashCode` with `-0.0`
folded into `0.0`; `GoFormat.java`: shortest round-trip decimal (BigDecimal search, not `Double.toString`, which
prints 4.9E-324 for 5e-324), exponent form when the decimal exponent is below -4 or at least 6, two-digit exponent,
`+Inf`, `-Inf`, `NaN`, `-0`; `Projectile.toString` as `&{pos vel acc dt}`. Discharges the `area/*` checks of value_copies,
equality_hash and the text groups; judge CQ-01.

### S4 - Port the examples
`examples/particle/Main.java`, `examples/spring/tui/Main.java`: single-file programs with a small terminal runtime
(raw mode and no echo through `stty` on `/dev/tty`, hidden cursor, 60 fps renderer that repaints in place like
bubbletea's standard renderer, quit on any key, on exit a final paint, the cursor line cleared, cursor shown and the
saved `stty` mode restored); same animation and quit conditions as the originals. `examples/spring/opengl/Main.java`:
Swing window with the original's mouse, arrow, Shift, Space and idle-hide behaviour, the font kept. Discharges
terminal_examples and repo-example; judge IF-01, CQ-02, CQ-04.

### S5 - Port the tests and make the suite catch faults
`ProjectileTest` (testNew, testUpdate, testUpdateGravity as in Go, plus a three-axis Euler check and constants),
`FpsTest` (exact values incl. negative, above 1e9, and zero throwing), `SpringTest` (exact one-step solution by
matrix exponential where the formula is well conditioned, epsilon boundaries and the values next to them, NaN and
negative inputs, negative time steps, no-motion), `ValueSemanticsTest` (copies in and out, new values per call,
per-component signed zero, NaN and hash checks for Point and Vector), `TextFormTest` (values recorded from Go).
Detects all 219 seeded faults. Discharges the seeded faults of every area group and `repo-ported-tests`; judge IF-03.

### S6 - Port tooling and docs
`build.yml` (3 OS x Java 17/21, setup-java, Maven package and test, examples compiled with javac on Ubuntu),
`lint.yml` (setup-java, `mvn -B checkstyle:check` with `failOnViolation` false in the pom), `soft-serve.yml` and
LICENSE unchanged, README rewritten for Java. Discharges repository (repo-workflow-*, repo-readme, repo-license).

## Red lines

- No Java sources under `src/main/java`: reward 0 (absent migration, no judge).
- `go.mod` or a `.go` file at the repository root: reward 0 (the original library left in place).

## Rejected routes

- Area groups alone (no shared pool): a reference measurement (the previous round's gold suite, which detected all
  37 earlier faults) passes 7 of 13 groups under the area faults, and the delivered suites measured earlier were
  stronger than it, so area groups alone stay in the Easy band. The shared pool (linkfinder design) is used instead.
- Pool in all 13 groups (version 1.1.0): it also coupled `repository` and `terminal_examples` to the library
  suite's special-value faults, which those groups do not grade. Version 1.2.0 keeps the pool in the 11 area groups
  only, to limit the cross-group coupling to the groups that grade the library and its suite.
  Each recorded case belongs to exactly one area group. Spring cases go to the group of the formula the original
  uses for them (the no-motion spring in `spring_rules`, otherwise the damping regime); text cases go to
  `text_special` (NaN, infinities, zeros), `text_layout` (only plain short decimals) or `text_numbers` (other finite
  values); 77 text cases that mix special values with other finite values are left out so the text groups do not
  share cases.
- Faults that do not change any recorded result of the original: `text-shortest-rounds-half-up` (HALF_UP instead of
  HALF_EVEN while searching the shortest decimal) cannot change a printed value, because a decimal tie at fewer than
  17 digits never reads back as the value; dropped as equivalent.
- Bit-exact spring results against Go: Go fuses multiply-add on arm64, so the original itself differs between
  architectures; a 1e-9 relative check is used and ill-conditioned cases are left out.
- `Double.toString` or `String.format` for the text form: differs from Go for subnormals, exponents and infinities.
- Grading the desktop example by running it: no display; it is compiled and judged instead.
- Comparing the terminal examples' intermediate frames: their timing is not deterministic; only the final screen and
  exit behaviour are compared.

## Reconciliation

`fix.patch` = S1-S6. `config.json` `reference` = the gold library sources (`src/main/java` of `fix.patch`); every
seeded fault's edits occur once in them (checked when config.json is built and again at grading). `area_methods`
matches the `@Test` methods of `checks/AreaChecks.java`. Judge items IF-01 (desktop interactions), IF-03 (ported
tests), CQ-01, CQ-02 and CQ-04 rest on S3-S5 and are not tested by test_outputs. Gold scores 1.0 with the judge
disabled and the untouched repository 0.0.
