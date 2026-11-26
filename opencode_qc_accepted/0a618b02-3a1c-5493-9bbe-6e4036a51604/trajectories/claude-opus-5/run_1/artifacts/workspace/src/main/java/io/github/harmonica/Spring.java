package io.github.harmonica;

/*
 * This file defines a simplified damped harmonic oscillator, colloquially
 * known as a spring. This is ported from Ryan Juckett's simple damped harmonic
 * motion, originally written in C++.
 *
 * For background on the algorithm see:
 * https://www.ryanjuckett.com/damped-springs/
 */

/* *****************************************************************************

  Copyright (c) 2008-2012 Ryan Juckett
  http://www.ryanjuckett.com/

  This software is provided 'as-is', without any express or implied
  warranty. In no event will the authors be held liable for any damages
  arising from the use of this software.

  Permission is granted to anyone to use this software for any purpose,
  including commercial applications, and to alter it and redistribute it
  freely, subject to the following restrictions:

  1. The origin of this software must not be misrepresented; you must not
     claim that you wrote the original software. If you use this software
     in a product, an acknowledgment in the product documentation would be
     appreciated but is not required.

  2. Altered source versions must be plainly marked as such, and must not be
     misrepresented as being the original software.

  3. This notice may not be removed or altered from any source
     distribution.

*******************************************************************************

  Ported to Go by Charmbracelet, Inc. in 2021.
  Ported to Java from the Go source.

***************************************************************************** */

/**
 * A cached set of motion parameters that can be used to efficiently update
 * multiple springs using the same time step, angular frequency and damping
 * ratio.
 *
 * <p>To use a spring, construct one with the time delta (that's animation
 * frame length), frequency, and damping parameters, cache the result, then call
 * {@link #update(double, double, double)} to update position and velocity
 * values for each spring that needs updating.
 *
 * <p>Example:
 *
 * <pre>{@code
 * // First precompute spring coefficients based on your settings:
 * double x = 0;
 * double xVel = 0;
 * double deltaTime = Spring.fps(60);
 * Spring s = new Spring(deltaTime, 5.0, 0.2);
 *
 * // Then, in your update loop:
 * double[] state = s.update(x, xVel, 10); // update the X position
 * x = state[0];
 * xVel = state[1];
 * }</pre>
 */
public final class Spring {

    /**
     * In calculus ε is, in vague terms, an arbitrarily small positive number.
     * In the original C++ source ε is represented as such:
     *
     * <pre>{@code
     * const float epsilon = 0.0001
     * }</pre>
     *
     * <p>We can, however, calculate the machine's epsilon value.
     */
    private static final double EPSILON = Math.nextAfter(1.0, 2.0) - 1.0;

    /** Nanoseconds in a second; the resolution of the original's time deltas. */
    private static final long NANOS_PER_SECOND = 1_000_000_000L;

    private final double posPosCoef;
    private final double posVelCoef;
    private final double velPosCoef;
    private final double velVelCoef;

    /**
     * Initializes a new spring, computing the parameters needed to simulate a
     * damped spring over a given period of time.
     *
     * <p>The delta time is the time step to advance; essentially the framerate.
     *
     * <p>The angular frequency is the angular frequency of motion, which
     * affects the speed.
     *
     * <p>The damping ratio is the damping ratio of motion, which determines the
     * oscillation, or lack thereof. There are three categories of damping
     * ratios:
     *
     * <ul>
     *   <li>Damping ratio &gt; 1: over-damped.
     *   <li>Damping ratio = 1: critically-damped.
     *   <li>Damping ratio &lt; 1: under-damped.
     * </ul>
     *
     * <p>An over-damped spring will never oscillate, but reaches equilibrium at
     * a slower rate than a critically damped spring.
     *
     * <p>A critically damped spring will reach equilibrium as fast as possible
     * without oscillating.
     *
     * <p>An under-damped spring will reach equilibrium the fastest, but also
     * overshoots it and continues to oscillate as its amplitude decays over
     * time.
     *
     * @param deltaTime the time step to advance
     * @param angularFrequency the angular frequency of motion
     * @param dampingRatio the damping ratio of motion
     */
    public Spring(double deltaTime, double angularFrequency, double dampingRatio) {
        // Keep values in a legal range.
        double frequency = Math.max(0.0, angularFrequency);
        double damping = Math.max(0.0, dampingRatio);

        if (frequency < EPSILON) {
            // If there is no angular frequency, the spring will not move and we
            // can use identity coefficients.
            this.posPosCoef = 1.0;
            this.posVelCoef = 0.0;
            this.velPosCoef = 0.0;
            this.velVelCoef = 1.0;

        } else if (damping > 1.0 + EPSILON) {
            // Over-damped.
            double za = -frequency * damping;
            double zb = frequency * Math.sqrt(damping * damping - 1.0);
            double z1 = za - zb;
            double z2 = za + zb;

            double e1 = Math.exp(z1 * deltaTime);
            double e2 = Math.exp(z2 * deltaTime);

            double invTwoZb = 1.0 / (2.0 * zb); // = 1 / (z2 - z1)

            double e1OverTwoZb = e1 * invTwoZb;
            double e2OverTwoZb = e2 * invTwoZb;

            double z1e1OverTwoZb = z1 * e1OverTwoZb;
            double z2e2OverTwoZb = z2 * e2OverTwoZb;

            this.posPosCoef = e1OverTwoZb * z2 - z2e2OverTwoZb + e2;
            this.posVelCoef = -e1OverTwoZb + e2OverTwoZb;

            this.velPosCoef = (z1e1OverTwoZb - z2e2OverTwoZb + e2) * z2;
            this.velVelCoef = -z1e1OverTwoZb + z2e2OverTwoZb;

        } else if (damping < 1.0 - EPSILON) {
            // Under-damped.
            double omegaZeta = frequency * damping;
            double alpha = frequency * Math.sqrt(1.0 - damping * damping);

            double expTerm = Math.exp(-omegaZeta * deltaTime);
            double cosTerm = Math.cos(alpha * deltaTime);
            double sinTerm = Math.sin(alpha * deltaTime);

            double invAlpha = 1.0 / alpha;

            double expSin = expTerm * sinTerm;
            double expCos = expTerm * cosTerm;
            double expOmegaZetaSinOverAlpha = expTerm * omegaZeta * sinTerm * invAlpha;

            this.posPosCoef = expCos + expOmegaZetaSinOverAlpha;
            this.posVelCoef = expSin * invAlpha;

            this.velPosCoef = -expSin * alpha - omegaZeta * expOmegaZetaSinOverAlpha;
            this.velVelCoef = expCos - expOmegaZetaSinOverAlpha;

        } else {
            // Critically damped.
            double expTerm = Math.exp(-frequency * deltaTime);
            double timeExp = deltaTime * expTerm;
            double timeExpFreq = timeExp * frequency;

            this.posPosCoef = timeExpFreq + expTerm;
            this.posVelCoef = timeExp;

            this.velPosCoef = -frequency * timeExpFreq;
            this.velVelCoef = -timeExpFreq + expTerm;
        }
    }

    /**
     * Returns a time delta for a given number of frames per second. This value
     * can be used as the time delta when initializing a {@link Spring}. Note
     * that game engines often provide the time delta as well, which you should
     * use instead of this method, if possible.
     *
     * <p>Example:
     *
     * <pre>{@code
     * Spring spring = new Spring(Spring.fps(60), 5.0, 0.2);
     * }</pre>
     *
     * @param n the number of frames per second
     * @return the length of a single frame, in seconds
     * @throws ArithmeticException if {@code n} is zero
     */
    public static double fps(int n) {
        // The original divides a nanosecond resolution duration, which truncates,
        // and then converts that duration to seconds.
        long frame = NANOS_PER_SECOND / n;
        long seconds = frame / NANOS_PER_SECOND;
        long nanos = frame % NANOS_PER_SECOND;
        return (double) seconds + (double) nanos / 1e9;
    }

    /**
     * Updates position and velocity values against a given target value.
     *
     * @param pos the current position
     * @param vel the current velocity
     * @param equilibriumPos the target position
     * @return a two element array holding the new position and the new velocity
     */
    public double[] update(double pos, double vel, double equilibriumPos) {
        double oldPos = pos - equilibriumPos; // update in equilibrium relative space
        double oldVel = vel;

        double newPos = oldPos * posPosCoef + oldVel * posVelCoef + equilibriumPos;
        double newVel = oldPos * velPosCoef + oldVel * velVelCoef;

        return new double[] {newPos, newVel};
    }
}
