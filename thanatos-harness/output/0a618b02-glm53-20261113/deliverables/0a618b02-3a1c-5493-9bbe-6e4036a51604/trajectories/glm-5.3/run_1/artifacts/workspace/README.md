Harmonica
=========

<p>
    <a href="https://stuff.charm.sh/harmonica/harmonica-art.png"><img src="https://stuff.charm.sh/harmonica/harmonica-readme.png" alt="Harmonica Image" width="325"></a><br>
    <a href="https://github.com/charmbracelet/harmonica/releases"><img src="https://img.shields.io/github/release/charmbracelet/harmonica.svg" alt="Latest Release"></a>
    <a href="https://central.sonatype.com/artifact/io.github.harmonica/harmonica"><img src="https://img.shields.io/maven-central/v/io.github.harmonica/harmonica.svg" alt="Maven Central"></a>
    <a href="https://github.com/charmbracelet/harmonica/actions"><img src="https://github.com/charmbracelet/harmonica/workflows/build/badge.svg" alt="Build Status"></a>
</p>

A simple, efficient spring animation library for smooth, natural motion.

<img src="https://stuff.charm.sh/harmonica/harmonica-opengl.gif" width="500" alt="Harmonica OpenGL Demo">

It even works well on the command line.

<img src="https://stuff.charm.sh/harmonica/harmonica-tui.gif" width="900" alt="Harmonica TUI Demo">

[examples]: https://github.com/charmbracelet/harmonica/tree/master/examples
[javadoc]: https://javadoc.io/doc/io.github.harmonica/harmonica

## Installation

Harmonica is a single small library with no runtime dependencies. To use it in
your Maven project:

```xml
<dependency>
    <groupId>io.github.harmonica</groupId>
    <artifactId>harmonica</artifactId>
    <version>1.0.0</version>
</dependency>
```

Or in your Gradle project:

```groovy
implementation 'io.github.harmonica:harmonica:1.0.0'
```

## Usage

Harmonica is framework-agnostic and works well in 2D and 3D contexts. Simply
construct a [`Spring`][spring] with your settings to initialize and call
[`update`][update] on each frame to animate.

```java
import io.github.harmonica.Spring;

// A thing we want to animate.
class Sprite {
    double x, xVelocity;
    double y, yVelocity;
}

Sprite sprite = new Sprite();

// Where we want to animate it.
final double targetX = 50.0;
final double targetY = 100.0;

// Initialize a spring with framerate, angular frequency, and damping values.
Spring spring = new Spring(Spring.fps(60), 6.0, 0.5);

// Animate!
while (true) {
    double[] x = spring.update(sprite.x, sprite.xVelocity, targetX);
    sprite.x = x[0];
    sprite.xVelocity = x[1];
    double[] y = spring.update(sprite.y, sprite.yVelocity, targetY);
    sprite.y = y[0];
    sprite.yVelocity = y[1];
    Thread.sleep(1000 / 60);
}
```

For details, see the [examples][examples] and the [Javadoc][javadoc].

[spring]: https://javadoc.io/doc/io.github.harmonica/harmonica/io/github/harmonica/Spring.html
[update]: https://javadoc.io/doc/io.github.harmonica/harmonica/io/github/harmonica/Spring.html#update(double,double,double)

## Settings

The [`Spring`][spring] constructor takes three values:

* **Time Delta:** the time step to operate on. Game engines typically provide
  a way to determine the time delta, however if that's not available you can
  simply set the framerate with the included `Spring.fps(int)` utility method.
  Make sure the framerate you set here matches your actual framerate.
* **Angular Velocity:** this translates roughly to the speed. Higher values
  are faster.
* **Damping Ratio:** the springiness of the animation, generally between `0`
  and `1`, though it can go higher. Lower values are springier. For details,
  see below.

## Projectiles

Alongside springs Harmonica also has a projectile simulator which works well
for things like ballistics and particles:

```java
import io.github.harmonica.Point;
import io.github.harmonica.Projectile;
import io.github.harmonica.Spring;
import io.github.harmonica.Vector;

// Initialize a projectile with framerate, and initial values for position,
// velocity, and acceleration.
Projectile projectile = new Projectile(
        Spring.fps(60),
        new Point(0, 0, 0),
        new Vector(5, 0, 0),
        Projectile.TERMINAL_GRAVITY
);

// Animate!
Point position = projectile.update();
```

Use the built-in `Projectile.GRAVITY` and `Projectile.TERMINAL_GRAVITY`
accelerations for simple gravity, or pass any acceleration you like. The
projectile keeps its own copy of the values you pass it, and `update`,
`position`, `velocity` and `acceleration` all hand you fresh copies, so you can
hold on to earlier values without them changing underneath you.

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

A spring is over-damped when its damping ratio is greater than `1`. An
over-damped spring will never oscillate, but reaches equilibrium at a slower
rate than a critically damped spring.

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
