package org.html2text.css;

import org.html2text.Colour;
import org.html2text.ComputedStyle;
import org.html2text.WhiteSpace;

/**
 * The types the CSS engine works with: selectors, and the styles a rule
 * carries.
 */
public final class Css {
    private Css() {
    }

    /** The operations of an attribute selector. */
    public enum AttrOperator {
        /** The attribute is present: {@code foo[href]}. */
        PRESENT,
        /** The attribute has the given value: {@code foo[href="foo"]}. */
        EQUAL
    }

    /** One part of a selector. */
    public sealed interface SelectorComponent {
        /** A class selector. */
        record Cls(String name) implements SelectorComponent {
            @Override
            public String toString() {
                return "." + name;
            }
        }

        /** An element name selector. */
        record Element(String name) implements SelectorComponent {
            @Override
            public String toString() {
                return name;
            }
        }

        /** An id selector. */
        record Hash(String value) implements SelectorComponent {
            @Override
            public String toString() {
                return "#" + value;
            }
        }

        /** Matches any element. */
        record Star() implements SelectorComponent {
            @Override
            public String toString() {
                return " * ";
            }
        }

        /** The child combinator. */
        record CombChild() implements SelectorComponent {
            @Override
            public String toString() {
                return " > ";
            }
        }

        /** The descendant combinator. */
        record CombDescendant() implements SelectorComponent {
            @Override
            public String toString() {
                return " ";
            }
        }

        /** An {@code :nth-child(An+B)} selector. */
        record NthChild(int a, int b, Selector sel) implements SelectorComponent {
            @Override
            public String toString() {
                return ":nth-child(" + a + "n+" + b + ")";
            }
        }

        /** An attribute selector. */
        record Attr(String name, String value, AttrOperator op) implements SelectorComponent {
            @Override
            public String toString() {
                return op == AttrOperator.PRESENT ? "[" + name + "]"
                        : "[" + name + " = \"" + value + "\"]";
            }
        }
    }

    /** A pseudo-element the library understands. */
    public enum PseudoElement {
        /** {@code ::before}. */
        BEFORE,
        /** {@code ::after}. */
        AFTER
    }

    /**
     * A selector: a list of components, rightmost first so matching starts
     * from the leaf, and an optional pseudo-element.
     */
    public record Selector(java.util.List<SelectorComponent> components,
            PseudoElement pseudoElement) {

        /** An empty selector with no pseudo-element. */
        public Selector() {
            this(new java.util.ArrayList<>(), null);
        }

        /** A selector with the given components and no pseudo-element. */
        public Selector(java.util.List<SelectorComponent> components) {
            this(components, null);
        }

        /** The specificity of this selector. */
        public ComputedStyle.Specificity specificity() {
            ComputedStyle.Specificity result = new ComputedStyle.Specificity();
            int id = 0;
            int cls = 0;
            int typ = 0;
            for (SelectorComponent component : components) {
                if (component instanceof SelectorComponent.Cls
                        || component instanceof SelectorComponent.Attr) {
                    cls += 1;
                } else if (component instanceof SelectorComponent.Element) {
                    typ += 1;
                } else if (component instanceof SelectorComponent.Hash) {
                    id += 1;
                } else if (component instanceof SelectorComponent.NthChild nth) {
                    cls += 1;
                    ComputedStyle.Specificity inner = nth.sel().specificity();
                    id += inner.idCount();
                    cls += inner.classCount();
                    typ += inner.typeCount();
                }
            }
            return new ComputedStyle.Specificity(false, id, cls, typ);
        }

        @Override
        public String toString() {
            StringBuilder sb = new StringBuilder();
            for (int i = components.size() - 1; i >= 0; i--) {
                sb.append(components.get(i));
            }
            if (pseudoElement != null) {
                sb.append(pseudoElement == PseudoElement.BEFORE ? "::before" : "::after");
            }
            return sb.toString();
        }
    }

    /** A style the library can apply, from one CSS property. */
    public sealed interface Style {
        /** A foreground colour. */
        record ColourStyle(Colour colour) implements Style {
        }

        /** A background colour. */
        record BgColourStyle(Colour colour) implements Style {
        }

        /** A display property. */
        record DisplayStyle(ComputedStyle.Display display) implements Style {
        }

        /** A white-space property. */
        record WhiteSpaceStyle(WhiteSpace whiteSpace) implements Style {
        }

        /** A {@code content} property. */
        record ContentStyle(ComputedStyle.PseudoContent content) implements Style {
        }
    }

    /** A style with its importance. */
    public record StyleDecl(Style style, boolean important) {
        @Override
        public String toString() {
            StringBuilder sb = new StringBuilder();
            if (style instanceof Style.ColourStyle c) {
                sb.append("color: ").append(c.colour());
            } else if (style instanceof Style.BgColourStyle c) {
                sb.append("background-color: ").append(c.colour());
            } else if (style instanceof Style.DisplayStyle d) {
                sb.append("display: ").append(d.display() == ComputedStyle.Display.NONE
                        ? "none" : "other");
            } else if (style instanceof Style.WhiteSpaceStyle ws) {
                sb.append("white-space: ").append(switch (ws.whiteSpace()) {
                    case NORMAL -> "normal";
                    case PRE -> "pre";
                    case PRE_WRAP -> "pre-wrap";
                });
            } else if (style instanceof Style.ContentStyle content) {
                sb.append("content: \"").append(content.content().text()).append("\"");
            }
            if (important) {
                sb.append(" !important");
            }
            return sb.toString();
        }
    }

    /** A selector and the styles which apply when it matches. */
    public record Ruleset(Selector selector, java.util.List<StyleDecl> styles) {
        @Override
        public String toString() {
            StringBuilder sb = new StringBuilder();
            sb.append("  ").append(selector).append(" {\n");
            for (StyleDecl decl : styles) {
                sb.append("    ").append(decl).append('\n');
            }
            sb.append("  }\n");
            return sb.toString();
        }
    }
}
