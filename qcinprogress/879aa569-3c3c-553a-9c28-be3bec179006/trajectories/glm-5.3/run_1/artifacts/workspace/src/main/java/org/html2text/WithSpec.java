// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

/**
 * A style value together with its importance, origin and specificity, so
 * that the cascade can decide which value wins.
 *
 * @param <T> the value type
 */
public final class WithSpec<T> {
    private T val;
    private StyleOrigin origin = StyleOrigin.NONE;
    private Specificity specificity = Specificity.none();
    private boolean important;

    /** An empty value. */
    public WithSpec() {
    }

    /** A copy of another value with its cascade information. */
    private WithSpec(WithSpec<T> other) {
        this.val = other.val;
        this.origin = other.origin;
        this.specificity = other.specificity;
        this.important = other.important;
    }

    /** A deep copy, as the original's Clone derive produces. */
    public WithSpec<T> copy() {
        return new WithSpec<>(this);
    }

    /** The current value, or null if none has been set. */
    public T val() {
        return val;
    }

    /**
     * Update the value if the new declaration wins the cascade: an important
     * declaration beats a non-important one, then the origin, then the
     * specificity (later rules of equal weight win).
     */
    public void maybeUpdate(boolean important, StyleOrigin origin, Specificity specificity,
            T val) {
        if (this.val != null) {
            if (this.important && !important) {
                // An important value takes priority over a non-important one.
                return;
            }
            if (this.origin != origin) {
                // The increasing priority is agent, user, author (reversed
                // when important).
                if ((important && origin.ordinal() > this.origin.ordinal())
                        || (!important && this.origin.ordinal() > origin.ordinal())) {
                    return;
                }
            }
            if (this.specificity.compareTo(specificity) > 0) {
                return;
            }
        }
        this.val = val;
        this.origin = origin;
        this.specificity = specificity;
        this.important = important;
    }

    @Override
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        if (!(other instanceof WithSpec)) {
            return false;
        }
        WithSpec<?> o = (WithSpec<?>) other;
        return val != null ? val.equals(o.val) : o.val == null;
    }

    @Override
    public int hashCode() {
        return val == null ? 0 : val.hashCode();
    }
}
