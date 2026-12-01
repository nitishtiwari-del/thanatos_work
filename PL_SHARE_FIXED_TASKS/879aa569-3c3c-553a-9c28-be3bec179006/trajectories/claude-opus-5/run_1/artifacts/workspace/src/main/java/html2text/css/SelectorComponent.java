// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

/** One component of a selector, such as a class, an element name or a combinator. */
public sealed interface SelectorComponent {

    /**
     * A class selector.
     *
     * @param name the class name
     */
    record ClassName(String name) implements SelectorComponent {
        @Override
        public String toString() {
            return "." + name;
        }
    }

    /**
     * An element name selector.
     *
     * @param name the element name
     */
    record ElementName(String name) implements SelectorComponent {
        @Override
        public String toString() {
            return name;
        }
    }

    /**
     * An id selector.
     *
     * @param value the id
     */
    record Hash(String value) implements SelectorComponent {
        @Override
        public String toString() {
            return "#" + value;
        }
    }

    /** The universal selector. */
    record Star() implements SelectorComponent {
        /** The single universal selector component. */
        public static final Star INSTANCE = new Star();

        @Override
        public String toString() {
            return " * ";
        }
    }

    /** The child combinator. */
    record CombChild() implements SelectorComponent {
        /** The single child combinator component. */
        public static final CombChild INSTANCE = new CombChild();

        @Override
        public String toString() {
            return " > ";
        }
    }

    /** The descendant combinator. */
    record CombDescendant() implements SelectorComponent {
        /** The single descendant combinator component. */
        public static final CombDescendant INSTANCE = new CombDescendant();

        @Override
        public String toString() {
            return " ";
        }
    }

    /**
     * An {@code :nth-child(an+b)} selector.
     *
     * @param a the step
     * @param b the offset
     * @param selector the selector the children are counted with
     */
    record NthChild(int a, int b, Selector selector) implements SelectorComponent {
        @Override
        public String toString() {
            return ":nth-child(" + a + "n+" + b + ")";
        }
    }

    /**
     * An attribute selector.
     *
     * @param name the attribute name
     * @param value the value to compare with, or null
     * @param operator the comparison
     */
    record Attr(String name, String value, AttrOperator operator) implements SelectorComponent {
        @Override
        public String toString() {
            if (operator == AttrOperator.PRESENT) {
                return "[" + name + "]";
            }
            if (value == null) {
                throw new IllegalStateException("Missing value for attribute equality comparison");
            }
            return "[" + name + " = \"" + value + "\"]";
        }
    }
}
