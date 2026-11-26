package org.html2text;

import java.util.Objects;
import java.util.Optional;

import org.html2text.css.Css;

/**
 * The style computed for a node: the CSS properties the library understands,
 * inherited from its parent and overridden by the rules which match it.
 */
public final class ComputedStyle {
    /** The computed foreground colour, if any. */
    WithSpec<Colour> colour = WithSpec.unset();
    /** The computed background colour, if any. */
    WithSpec<Colour> bgColour = WithSpec.unset();
    /** If set, indicates that {@code display: none} or something equivalent applies. */
    WithSpec<Display> display = WithSpec.unset();
    /** The CSS white-space property. */
    WithSpec<WhiteSpace> whiteSpace = WithSpec.unset();
    /** The CSS content property. */
    WithSpec<PseudoContent> content = WithSpec.unset();
    /** The CSS content property for {@code ::before}. */
    ComputedStyle contentBefore;
    /** The CSS content property for {@code ::after}. */
    ComputedStyle contentAfter;
    /** A non-CSS flag indicating we're inside a {@code <pre>}. */
    boolean internalPre;

    /** Return the style data inherited by children. */
    public ComputedStyle inherit() {
        ComputedStyle out = new ComputedStyle();
        out.colour = colour.copy();
        out.bgColour = bgColour.copy();
        out.display = display.copy();
        out.whiteSpace = whiteSpace.copy();
        out.content = content.copy();
        out.contentBefore = contentBefore == null ? null : contentBefore.inherit();
        out.contentAfter = contentAfter == null ? null : contentAfter.inherit();
        out.internalPre = internalPre;
        return out;
    }

    /** The computed foreground colour. */
    public Optional<Colour> colour() {
        return Optional.ofNullable(colour.val());
    }

    /** The computed background colour. */
    public Optional<Colour> bgColour() {
        return Optional.ofNullable(bgColour.val());
    }

    /** The computed display property. */
    public Optional<Display> display() {
        return Optional.ofNullable(display.val());
    }

    /** The computed white-space property. */
    public Optional<WhiteSpace> whiteSpace() {
        return Optional.ofNullable(whiteSpace.val());
    }

    /** The content property of this style, or null. */
    public PseudoContent content() {
        return content.val();
    }

    /** The styles of the before pseudo-element, or null. */
    public ComputedStyle contentBefore() {
        return contentBefore;
    }

    /** The styles of the after pseudo-element, or null. */
    public ComputedStyle contentAfter() {
        return contentAfter;
    }

    /** Whether we are inside a {@code <pre>} element. */
    public boolean internalPre() {
        return internalPre;
    }

    /** Set whether we are inside a {@code <pre>} element. */
    public void setInternalPre(boolean value) {
        internalPre = value;
    }

    /** Set the white-space mode to pre, as a rule from the user agent would. */
    public void pushPre() {
        whiteSpace.maybeUpdate(false, StyleOrigin.AGENT, new Specificity(), WhiteSpace.PRE);
    }

    /**
     * Apply one style to this computed style, following the cascade, as the
     * library's {@code merge_computed_style} does it.
     *
     * @param style the style to apply
     * @param important whether it was set with {@code !important}
     * @param origin where it came from
     * @param specificity how specific its selector was
     * @param pseudoSelector the pseudo-element it applies to, if any
     */
    public void mergeStyle(Css.StyleDecl style, boolean important, StyleOrigin origin,
            Specificity specificity, Css.PseudoElement pseudoSelector) {
        ComputedStyle target = switch (pseudoSelector) {
            case null -> this;
            case Css.PseudoElement.BEFORE -> {
                // Ideally we should inherit from the parent; however we
                // haven't finished computing the parent yet.
                if (contentBefore == null) {
                    contentBefore = new ComputedStyle();
                }
                yield contentBefore;
            }
            case Css.PseudoElement.AFTER -> {
                if (contentAfter == null) {
                    contentAfter = new ComputedStyle();
                }
                yield contentAfter;
            }
        };
        if (style.style() instanceof Css.Style.ColourStyle c) {
            target.colour.maybeUpdate(important, origin, specificity, c.colour());
        } else if (style.style() instanceof Css.Style.BgColourStyle c) {
            target.bgColour.maybeUpdate(important, origin, specificity, c.colour());
        } else if (style.style() instanceof Css.Style.DisplayStyle d) {
            target.display.maybeUpdate(important, origin, specificity, d.display());
        } else if (style.style() instanceof Css.Style.WhiteSpaceStyle ws) {
            target.whiteSpace.maybeUpdate(important, origin, specificity, ws.whiteSpace());
        } else if (style.style() instanceof Css.Style.ContentStyle content) {
            target.content.maybeUpdate(important, origin, specificity, content.content());
        }
    }

    /** The display property, with the value the library understands. */
    public enum Display {
        /** The element is not shown at all. */
        NONE,
        /** Some other display value. */
        OTHER
    }

    /** A {@code content} value: the library only understands a plain string. */
    public record PseudoContent(String text) {
    }

    /** Where a style came from. */
    public enum StyleOrigin {
        /** No style set. */
        NONE,
        /** The user agent's own rules. */
        AGENT,
        /** The user's rules. */
        USER,
        /** The document's rules and attributes. */
        AUTHOR
    }

    /**
     * A style value with the information needed to apply the cascade: whether
     * it was set with {@code !important}, where it came from and how specific
     * its selector was.
     */
    public static final class WithSpec<T> {
        private T val;
        private StyleOrigin origin = StyleOrigin.NONE;
        private Specificity specificity = new Specificity();
        private boolean important;

        /** An unset value. */
        public static <T> WithSpec<T> unset() {
            return new WithSpec<>();
        }

        /**
         * Replace the value if the new one wins the cascade, as the library's
         * {@code maybe_update} does it.
         */
        public void maybeUpdate(boolean important, StyleOrigin origin, Specificity specificity,
                T val) {
            if (this.val != null) {
                // We already have a value, so we need to check.
                if (this.important && !important) {
                    // Important takes priority over not important.
                    return;
                }
                // The importance is the same; next is the origin.
                if (this.origin != origin) {
                    if (important) {
                        if (origin.ordinal() > this.origin.ordinal()) {
                            return;
                        }
                    } else if (this.origin.ordinal() > origin.ordinal()) {
                        return;
                    }
                }
                // We're now from the same origin and importance.
                if (specificity.compareTo(this.specificity) < 0) {
                    return;
                }
            }
            this.val = val;
            this.origin = origin;
            this.specificity = specificity;
            this.important = important;
        }

        /** The value, or null if it was never set. */
        public T val() {
            return val;
        }

        /** A copy of this value, as the library's {@code inherit} does it. */
        WithSpec<T> copy() {
            WithSpec<T> out = new WithSpec<>();
            out.val = val;
            out.origin = origin;
            out.specificity = specificity;
            out.important = important;
            return out;
        }

        @Override
        public String toString() {
            return (val == null ? "unset" : val.toString()) + " (" + origin + ", " + important + ")";
        }
    }

    /**
     * The specificity of a selector: inline styles beat ids, which beat
     * classes, which beat types.
     */
    public static final class Specificity implements Comparable<Specificity> {
        private final boolean inline;
        private final int id;
        private final int cls;
        private final int typ;

        /** The specificity of a selector with no parts. */
        public Specificity() {
            this(false, 0, 0, 0);
        }

        /** A specificity with the given parts. */
        public Specificity(boolean inline, int id, int cls, int typ) {
            this.inline = inline;
            this.id = id;
            this.cls = cls;
            this.typ = typ;
        }

        /** The specificity of an inline style attribute or a presentational attribute. */
        public static Specificity inline() {
            return new Specificity(true, 0, 0, 0);
        }

        /** The sum of two specificities, as the library's {@code Add} does it. */
        public Specificity plus(Specificity other) {
            return new Specificity(inline || other.inline, id + other.id, cls + other.cls,
                    typ + other.typ);
        }

        /** The number of id parts. */
        public int idCount() {
            return id;
        }

        /** The number of class parts. */
        public int classCount() {
            return cls;
        }

        /** The number of type parts. */
        public int typeCount() {
            return typ;
        }

        @Override
        public int compareTo(Specificity other) {
            int c = Boolean.compare(inline, other.inline);
            if (c != 0) {
                return c;
            }
            c = Integer.compare(id, other.id);
            if (c != 0) {
                return c;
            }
            c = Integer.compare(cls, other.cls);
            if (c != 0) {
                return c;
            }
            return Integer.compare(typ, other.typ);
        }

        @Override
        public boolean equals(Object o) {
            return o instanceof Specificity other && compareTo(other) == 0;
        }

        @Override
        public int hashCode() {
            return Objects.hash(inline, id, cls, typ);
        }

        @Override
        public String toString() {
            return (inline ? "inline " : "") + id + "," + cls + "," + typ;
        }
    }
}
