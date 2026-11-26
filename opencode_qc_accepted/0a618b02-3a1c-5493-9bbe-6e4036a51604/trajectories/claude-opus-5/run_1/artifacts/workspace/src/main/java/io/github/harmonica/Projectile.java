package io.github.harmonica;

/*
 * This file defines simple physics projectile motion.
 *
 * For background on projectile motion see:
 * https://en.wikipedia.org/wiki/Projectile_motion
 */

/**
 * A projectile that has a position on a plane, an acceleration, and velocity.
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
 * someUpdateLoop(() -> {
 *     Point pos = projectile.update();
 * });
 * }</pre>
 */
public final class Projectile {

    /**
     * A utility vector that represents gravity in 2D and 3D contexts, assuming
     * that your coordinate plane looks like in 2D or 3D:
     *
     * <pre>
     *   y             y ±z
     *   │             │ /
     *   │             │/
     *   └───── ±x     └───── ±x
     * </pre>
     *
     * <p>(i.e. origin is located in the bottom-left corner)
     */
    public static final Vector GRAVITY = new Vector(0, -9.81, 0);

    /**
     * A utility vector that represents gravity where the coordinate plane's
     * origin is on the top-right corner.
     */
    public static final Vector TERMINAL_GRAVITY = new Vector(0, 9.81, 0);

    private final Point pos;
    private final Vector vel;
    private final Vector acc;
    private final double deltaTime;

    /**
     * Creates a new projectile. It accepts a frame rate and initial values for
     * position, velocity, and acceleration. The given values are copied, so
     * changing them afterwards does not affect the projectile.
     *
     * @param deltaTime the time step to advance on every update
     * @param initialPosition the initial position
     * @param initialVelocity the initial velocity
     * @param initialAcceleration the initial acceleration
     */
    public Projectile(double deltaTime, Point initialPosition, Vector initialVelocity, Vector initialAcceleration) {
        this.pos = initialPosition.copy();
        this.vel = initialVelocity.copy();
        this.acc = initialAcceleration.copy();
        this.deltaTime = deltaTime;
    }

    /**
     * Updates the position and velocity values for this projectile.
     *
     * @return the new position
     */
    public Point update() {
        pos.x += vel.x * deltaTime;
        pos.y += vel.y * deltaTime;
        pos.z += vel.z * deltaTime;

        vel.x += acc.x * deltaTime;
        vel.y += acc.y * deltaTime;
        vel.z += acc.z * deltaTime;

        return pos.copy();
    }

    /**
     * Returns the position of the projectile.
     *
     * @return a copy of the current position
     */
    public Point position() {
        return pos.copy();
    }

    /**
     * Returns the velocity of the projectile.
     *
     * @return a copy of the current velocity
     */
    public Vector velocity() {
        return vel.copy();
    }

    /**
     * Returns the acceleration of the projectile.
     *
     * @return a copy of the current acceleration
     */
    public Vector acceleration() {
        return acc.copy();
    }

    @Override
    public String toString() {
        return "&{" + pos + " " + vel + " " + acc + " " + Values.format(deltaTime) + "}";
    }
}
