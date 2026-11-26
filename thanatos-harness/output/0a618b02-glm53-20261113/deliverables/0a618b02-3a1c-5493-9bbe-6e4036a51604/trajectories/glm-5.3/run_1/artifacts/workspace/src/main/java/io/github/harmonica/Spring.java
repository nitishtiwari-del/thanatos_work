package io.github.harmonica;

/*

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

  Ported to Go by Charmbracelet, Inc. in 2021.
  Ported to Java in 2026.

*/

/**
 * A simplified damped harmonic oscillator, colloquially known as a spring.
 * This is ported from Ryan Juckett's simple damped harmonic motion,
 * originally written in C++.
 *
 * <p>A spring contains a cached set of motion parameters that can be used to
 * efficiently update multiple springs using the same time step, angular
 * frequency and damping ratio. To use a spring call the constructor with the
 * time delta (that's animation frame length), frequency, and damping
 * parameters, cache the result, then call {@link #update} to update position
 * and velocity values for each spring that needs updating.
 *
 * <p>Example usage:
 *
 * <pre>{@code
 * // First precompute spring coefficients based on your settings:
 * double x = 0.0, xVel = 0.0, y = 0.0, yVel = 0.0;
 * double deltaTime = Spring.fps(60);
 * Spring s = new Spring(deltaTime, 5.0, 0.2);
 *
 * // Then, in your update loop:
 * double[] xState = s.update(x, xVel, 10); // update the X position
 * x = xState[0];
 * xVel = xState[1];
 * double[] yState = s.update(y, yVel, 20); // update the Y position
 * y = yState[0];
 * yVel = yState[1];
 * }</pre>
 *
 * <p>For background on the algorithm see
 * <a href="https://www.ryanjuckett.com/damped-springs/">Damped springs</a> on
 * Ryan Juckett's website.
 */
public final class Spring {

    /**
     * In calculus ε is, in vague terms, an arbitrarily small positive number.
     * Here it is the machine's epsilon value:
     * {@code Math.nextUp(1.0) - 1.0}.
     */
    private static final double EPSILON = Math.nextUp(1.0) - 1.0;

    private final double posPosCoef;
    private final double posVelCoef;
    private final double velPosCoef;
    private final double velVelCoef;

    /**
     * Initializes a new spring, computing the parameters needed to simulate a
     * damped spring over a given period of time.
     *
     * <p>The delta time is the time step to advance; essentially the
     * framerate. The angular frequency is the angular frequency of motion,
     * which affects the speed. The damping ratio is the damping ratio of
     * motion, which determines the oscillation, or lack thereof. There are
     * three categories of damping ratios:
     *
     * <ul>
     *   <li>Damping ratio &gt; 1: over-damped.
     *   <li>Damping ratio = 1: critically-damped.
     *   <li>Damping ratio &lt; 1: under-damped.
     * </ul>
     *
     * <p>An over-damped spring will never oscillate, but reaches equilibrium
     * at a slower rate than a critically damped spring.
     *
     * <p>A critically damped spring will reach equilibrium as fast as possible
     * without oscillating.
     *
     * <p>An under-damped spring will reach equilibrium the fastest, but also
     * overshoots it and continues to oscillate as its amplitude decays over
     * time.
     */
    public Spring(double deltaTime, double angularFrequency, double dampingRatio) {
        // Keep values in a legal range.
        double frequency = Math.max(0.0, angularFrequency);
        double damping = Math.max(0.0, dampingRatio);

        // If there is no angular frequency, the spring will not move and we
        // can return identity.
        if (frequency < EPSILON) {
            posPosCoef = 1.0;
            posVelCoef = 0.0;
            velPosCoef = 0.0;
            velVelCoef = 1.0;
            return;
        }

        if (damping > 1.0 + EPSILON) {
            // Over-damped.
            double za = -frequency * damping;
            double sqrtDD = Math.sqrt(Math.fma(damping, damping, -1.0));
            double zb = frequency * sqrtDD;
            double z1 = Math.fma(-frequency, sqrtDD, za);
            double z2 = Math.fma(frequency, sqrtDD, za);

            double e1 = Math.exp(z1 * deltaTime);
            double e2 = Math.exp(z2 * deltaTime);

            // = 1 / (z2 - z1)
            double invTwoZb = 1.0 / Math.fma(frequency, sqrtDD, zb);

            double e1OverTwoZb = e1 * invTwoZb;
            double e2OverTwoZb = e2 * invTwoZb;

            double z1e1OverTwoZb = z1 * e1OverTwoZb;

            posPosCoef = Math.fma(-z2, e2OverTwoZb, z2 * e1OverTwoZb) + e2;
            posVelCoef = Math.fma(e2, invTwoZb, -e1OverTwoZb);

            velPosCoef = (Math.fma(-z2, e2OverTwoZb, z1e1OverTwoZb) + e2) * z2;
            velVelCoef = Math.fma(z2, e2OverTwoZb, -z1e1OverTwoZb);
        } else if (damping < 1.0 - EPSILON) {
            // Under-damped.
            double omegaZeta = frequency * damping;
            double alpha = frequency * Math.sqrt(Math.fma(-damping, damping, 1.0));

            double expTerm = Math.exp(-omegaZeta * deltaTime);
            double cosTerm = Math.cos(alpha * deltaTime);
            double sinTerm = Math.sin(alpha * deltaTime);

            double invAlpha = 1.0 / alpha;

            double expSin = expTerm * sinTerm;
            double expCos = expTerm * cosTerm;
            double expOmegaZetaSinOverAlpha = expTerm * omegaZeta * sinTerm * invAlpha;

            posPosCoef = Math.fma(expTerm, cosTerm, expOmegaZetaSinOverAlpha);
            posVelCoef = expSin * invAlpha;

            velPosCoef = Math.fma(-omegaZeta, expOmegaZetaSinOverAlpha, -expSin * alpha);
            velVelCoef = Math.fma(-invAlpha, expTerm * omegaZeta * sinTerm, expCos);
        } else {
            // Critically damped.
            double expTerm = Math.exp(-frequency * deltaTime);
            double timeExp = deltaTime * expTerm;
            double timeExpFreq = timeExp * frequency;

            posPosCoef = Math.fma(timeExp, frequency, expTerm);
            posVelCoef = timeExp;

            velPosCoef = -frequency * timeExpFreq;
            velVelCoef = Math.fma(-timeExp, frequency, expTerm);
        }
    }

    /**
     * Returns a time delta for a given number of frames per second. This value
     * can be used as the time delta when initializing a {@link Spring}. Note
     * that game engines often provide the time delta as well, which you
     * should use instead of this function, if possible.
     *
     * <p>Example:
     *
     * <pre>{@code
     * Spring spring = new Spring(Spring.fps(60), 5.0, 0.2);
     * }</pre>
     *
     * @param n the frame rate in frames per second
     * @return the length of a frame in seconds
     * @throws ArithmeticException if {@code n} is zero
     */
    public static double fps(int n) {
        // A whole number of nanoseconds per frame, truncated towards zero,
        // like the integer division of Go's time.Duration arithmetic.
        long nanoseconds = 1_000_000_000L / n;
        // The exact conversion of the whole nanoseconds to seconds.
        return nanoseconds / 1.0e9;
    }

    /**
     * Updates position and velocity values against a given target value. Call
     * this after constructing a spring to update values. The spring simulates
     * in equilibrium-relative space, so the given position is measured against
     * the equilibrium position. Returns the new position and the new velocity
     * as {@code {newPos, newVel}}.
     */
    public double[] update(double pos, double vel, double equilibriumPos) {
        double oldPos = pos - equilibriumPos; // update in equilibrium relative space
        double oldVel = vel;

        double newPos = Math.fma(oldPos, posPosCoef, oldVel * posVelCoef) + equilibriumPos;
        double newVel = Math.fma(oldPos, velPosCoef, oldVel * velVelCoef);

        return new double[] {newPos, newVel};
    }

    @Override
    public String toString() {
        return "{" + GoFormat.format(posPosCoef) + " " + GoFormat.format(posVelCoef) + " "
                + GoFormat.format(velPosCoef) + " " + GoFormat.format(velVelCoef) + "}";
    }
}
