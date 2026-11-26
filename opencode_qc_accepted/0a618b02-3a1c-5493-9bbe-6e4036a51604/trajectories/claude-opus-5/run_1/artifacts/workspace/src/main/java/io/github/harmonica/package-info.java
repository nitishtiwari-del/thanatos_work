/**
 * Harmonica is a set of physics-based animation tools for 2D and 3D
 * applications. There's a spring animation simulator for smooth, realistic
 * motion and a projectile simulator well suited for projectiles and particles.
 *
 * <p>Example spring usage:
 *
 * <pre>{@code
 * // Run once to initialize.
 * Spring spring = new Spring(Spring.fps(60), 6.0, 0.2);
 *
 * // Update on every frame.
 * double pos = 0.0;
 * double velocity = 0.0;
 * double targetPos = 100.0;
 * someUpdateLoop(() -> {
 *     double[] state = spring.update(pos, velocity, targetPos);
 *     pos = state[0];
 *     velocity = state[1];
 * });
 * }</pre>
 *
 * <p>Example projectile usage:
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
package io.github.harmonica;
