Harmonica
=========

<p>
    <a href="https://stuff.charm.sh/harmonica/harmonica-art.png"><img src="https://stuff.charm.sh/harmonica/harmonica-readme.png" alt="Harmonica Image" width="325"></a><br>
    <a href="https://github.com/charmbracelet/harmonica/releases"><img src="https://img.shields.io/github/release/charmbracelet/harmonica.svg" alt="Latest Release"></a>
    <a href="https://github.com/charmbracelet/harmonica/actions"><img src="https://github.com/charmbracelet/harmonica/workflows/build/badge.svg" alt="Build Status"></a>
</p>

A simple, efficient spring animation library for smooth, natural motion.

<img src="https://stuff.charm.sh/harmonica/harmonica-opengl.gif" width="500" alt="Harmonica OpenGL Demo">

It even works well on the command line.

<img src="https://stuff.charm.sh/harmonica/harmonica-tui.gif" width="900" alt="Harmonica TUI Demo">

[examples]: https://github.com/charmbracelet/harmonica/tree/master/examples

## Usage

Harmonica is framework-agnostic and works well in 2D and 3D contexts. Simply
build a `Spring` with your settings to initialize and call `update` on each
frame to animate.

```java
import io.github.harmonica.Spring;

// A thing we want to animate.
double x = 0;
double xVelocity = 0;
double y = 0;
double yVelocity = 0;

// Where we want to animate it.
final double targetX = 50.0;
final double targetY = 100.0;

// Initialize a spring with framerate, angular frequency, and damping values.
Spring spring = new Spring(Spring.fps(60), 6.0, 0.5);

// Animate!
while (true) {
    double[] horizontal = spring.update(x, xVelocity, targetX);
    x = horizontal[0];
    xVelocity = horizontal[1];

    double[] vertical = spring.update(y, yVelocity, targetY);
    y = vertical[0];
    yVelocity = vertical[1];

    Thread.sleep(1000 / 60);
}
```

There's also a projectile simulator, which is well suited to particles.

```java
import io.github.harmonica.Point;
import io.github.harmonica.Projectile;
import io.github.harmonica.Spring;
import io.github.harmonica.Vector;

// Run once to initialize.
Projectile projectile = new Projectile(
        Spring.fps(60),
        new Point(6.0, 100.0, 0.0),   // position
        new Vector(2.0, 0.0, 0.0),    // velocity
        Projectile.GRAVITY);          // acceleration

// Update on every frame.
while (true) {
    Point pos = projectile.update();
    System.out.println(pos); // {6.033333332 100 0}
}
```

For details, see the [examples][examples] and the Javadoc of the
`io.github.harmonica` package.

## Settings

The `Spring` constructor takes three values:

* **Time Delta:** the time step to operate on. Game engines typically provide
  a way to determine the time delta, however if that's not available you can
  simply set the framerate with the included `Spring.fps(int)` utility method,
  which returns the length of a single frame in seconds. Make sure the
  framerate you set here matches your actual framerate.
* **Angular Velocity:** this translates roughly to the speed. Higher values are
  faster.
* **Damping Ratio:** the springiness of the animation, generally between `0`
  and `1`, though it can go higher. Lower values are springier. For details,
  see below.

## Damping Ratios

The damping ratio affects the motion in one of three different ways depending
on how it's set.

### Under-Damping

A spring is under-damped when its damping ratio is less than `1`. An
under-damped spring reaches equilibrium the fastest, but overshoots and will
continue to oscillate as its amplitude decays over time.

### Critical Damping

A spring is critically-damped the damping ratio is exactly `1`. A critically
damped spring will reach equilibrium as fast as possible without oscillating.

### Over-Damping

A spring is over-damped the damping ratio is greater than `1`. An over-damped
spring will never oscillate, but reaches equilibrium at a slower rate than
a critically damped spring.

## Building

The library is a plain Maven project with no runtime dependencies. It needs
Java 17 or newer.

```console
mvn verify
```

The examples are single file Java programs that run straight from source with
the library on the class path. From the repository root:

```console
java -cp target/classes examples/particle/Main.java
java -cp target/classes examples/spring/tui/Main.java
```

The desktop example loads the font that sits next to it, so run it from its own
directory:

```console
cd examples/spring/opengl && java -cp ../../../target/classes Main.java
```

## Acknowledgements

This library is a fairly straightforward port of [Ryan Juckett][juckett]’s
excellent damped simple harmonic oscillator originally written in C++ in 2008
and published in 2012. [Ryan’s writeup][writeup] on the subject is fantastic.

[juckett]: https://www.ryanjuckett.com/
[writeup]: https://www.ryanjuckett.com/damped-springs/

## Feedback

We’d love to hear your thoughts on this project. Feel free to drop us a note!

* [Twitter](https://twitter.com/charmcli)
* [The Fediverse](https://mastodon.social/@charmcli)
* [Discord](https://charm.sh/chat)

## License

[MIT](https://github.com/charmbracelet/harmonica/raw/master/LICENSE)

***

Part of [Charm](https://charm.sh).

<a href="https://charm.sh/"><img alt="The Charm logo" src="https://stuff.charm.sh/charm-badge.jpg" width="400"></a>

Charm热爱开源 • Charm loves open source
