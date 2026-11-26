package io.github.harmonica;

/**
 * A projectile that has a position on a plane, an acceleration, and a
 * velocity.
 *
 * <p>Example usage:
 *
 * <pre>{@code
 * // Run once to initialize.
 * Projectile projectile = new Projectile(
 *         Spring.fps(60),
 *         new Point(6.0, 100.0, 0.0),
 *         new Vector(2.0, 0.0, 0.0),
 *         new Vector(2.0, -9.81, 0.0));
 *
 * // Update on every frame.
 * // someUpdateLoop(projectile::update);
 * }</pre>
 *
 * <p>For background on projectile motion see
 * <a href="https://en.wikipedia.org/wiki/Projectile_motion">Projectile
 * motion</a> on Wikipedia.
 */
public final class Projectile {

    /**
     * A utility vector that represents gravity in 2D and 3D contexts, assuming
     * that your coordinate plane looks like this in 2D or 3D:
     *
     * <pre>
     *   y             y ±z
     *   |             | /
     *   |             |/
     *   └───── ±x     └───── ±x
     * </pre>
     *
     * <p>(i.e. origin is located in the bottom-left corner)
     */
    public static final Vector GRAVITY = new Vector(0, -9.81, 0);

    /**
     * A utility vector that represents gravity where the coordinate plane's
     * origin is in the top-left corner.
     */
    public static final Vector TERMINAL_GRAVITY = new Vector(0, 9.81, 0);

    private Point pos;
    private Vector vel;
    private Vector acc;
    private final double deltaTime;

    /**
     * Creates a new projectile. It accepts a frame rate and initial values for
     * position, velocity, and acceleration. The projectile keeps its own
     * copies of the given values.
     *
     * @param deltaTime the time step, e.g. from {@link Spring#fps(int)}
     * @param initialPosition the starting position
     * @param initialVelocity the starting velocity
     * @param initialAcceleration the constant acceleration
     */
    public Projectile(double deltaTime,
            Point initialPosition,
            Vector initialVelocity,
            Vector initialAcceleration) {
        this.pos = initialPosition.copy();
        this.vel = initialVelocity.copy();
        this.acc = initialAcceleration.copy();
        this.deltaTime = deltaTime;
    }

    /**
     * Updates the position and velocity values for this projectile. On each
     * axis the position first moves by the old velocity times the time step,
     * then the velocity moves by the acceleration times the time step. Returns
     * the new position.
     */
    public Point update() {
        pos.x = Math.fma(vel.x, deltaTime, pos.x);
        pos.y = Math.fma(vel.y, deltaTime, pos.y);
        pos.z = Math.fma(vel.z, deltaTime, pos.z);

        vel.x = Math.fma(acc.x, deltaTime, vel.x);
        vel.y = Math.fma(acc.y, deltaTime, vel.y);
        vel.z = Math.fma(acc.z, deltaTime, vel.z);

        return pos.copy();
    }

    /** Returns the current position of the projectile. */
    public Point position() {
        return pos.copy();
    }

    /** Returns the current velocity of the projectile. */
    public Vector velocity() {
        return vel.copy();
    }

    /** Returns the acceleration of the projectile. */
    public Vector acceleration() {
        return acc.copy();
    }

    @Override
    public String toString() {
        return "&{" + pos + " " + vel + " " + acc + " " + GoFormat.format(deltaTime) + "}";
    }
}
