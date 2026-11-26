// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

/**
 * A computed value together with where it came from, so that the cascade can decide whether a
 * new value replaces it.
 *
 * @param <T> the type of the value
 */
public final class WithSpec<T> {

    private T value;
    private StyleOrigin origin = StyleOrigin.NONE;
    private Specificity specificity = new Specificity();
    private boolean important;

    /** Creates an unset value. */
    public WithSpec() {
    }

    private WithSpec(WithSpec<T> other) {
        this.value = other.value;
        this.origin = other.origin;
        this.specificity = other.specificity;
        this.important = other.important;
    }

    /**
     * Returns a copy of this value.
     *
     * @return the copy
     */
    public WithSpec<T> copy() {
        return new WithSpec<>(this);
    }

    /**
     * Returns the value, or null if it has not been set.
     *
     * @return the value or null
     */
    public T value() {
        return value;
    }

    /**
     * Returns whether a value has been set.
     *
     * @return true if there is a value
     */
    public boolean isSet() {
        return value != null;
    }

    /**
     * Sets the value if the new declaration wins the cascade.
     *
     * <p>The increasing priority is: agent, user, author, author important, user important,
     * agent important; within the same origin and importance, the more specific selector wins,
     * and the later rule wins ties.
     *
     * @param newImportant whether the new declaration is important
     * @param newOrigin where the new declaration came from
     * @param newSpecificity the specificity of the new declaration's selector
     * @param newValue the new value
     */
    public void maybeUpdate(boolean newImportant, StyleOrigin newOrigin,
            Specificity newSpecificity, T newValue) {
        if (value != null) {
            if (important && !newImportant) {
                return;
            }
            if (origin != newOrigin) {
                boolean theirsHigher = newOrigin.compareTo(origin) > 0;
                if ((newImportant && theirsHigher) || (!newImportant && !theirsHigher)) {
                    return;
                }
            }
            if (newSpecificity.compareTo(specificity) < 0) {
                return;
            }
        }
        value = newValue;
        origin = newOrigin;
        specificity = newSpecificity;
        important = newImportant;
    }
}
