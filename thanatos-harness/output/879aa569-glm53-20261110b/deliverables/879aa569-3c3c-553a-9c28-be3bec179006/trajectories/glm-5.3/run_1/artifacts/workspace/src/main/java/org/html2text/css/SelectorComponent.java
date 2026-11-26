// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.css;

/** One component of a CSS selector. */
public final class SelectorComponent {
    /** The kinds of selector component. */
    public enum Kind {
        /** A class selector. */
        CLASS,
        /** An element name selector. */
        ELEMENT,
        /** An id selector. */
        HASH,
        /** Matches anything. */
        STAR,
        /** The {@code >} combinator. */
        COMB_CHILD,
        /** The descendant combinator. */
        COMB_DESCENDANT,
        /** An {@code :nth-child()} selector. */
        NTH_CHILD,
        /** An attribute selector. */
        ATTR
    }

    /** The kind of this component. */
    public final Kind kind;
    /** A class name, element name or id, depending on the kind. */
    public final String value;
    /** The attribute name, for ATTR. */
    public final String name;
    /** The attribute value, for ATTR with EQUAL. */
    public final String attrValue;
    /** The attribute operator, for ATTR. */
    public final AttrOperator operator;
    /** The multiplier {@code a} in {@code an+b}, for NTH_CHILD. */
    public final int a;
    /** The offset {@code b} in {@code an+b}, for NTH_CHILD. */
    public final int b;
    /** The nested selector, for NTH_CHILD. */
    public final Selector sel;

    private SelectorComponent(Kind kind, String value, String name, String attrValue,
            AttrOperator operator, int a, int b, Selector sel) {
        this.kind = kind;
        this.value = value;
        this.name = name;
        this.attrValue = attrValue;
        this.operator = operator;
        this.a = a;
        this.b = b;
        this.sel = sel;
    }

    /** A class selector. */
    public static SelectorComponent ofClass(String name) {
        return new SelectorComponent(Kind.CLASS, name, null, null, null, 0, 0, null);
    }

    /** An element name selector. */
    public static SelectorComponent ofElement(String name) {
        return new SelectorComponent(Kind.ELEMENT, name, null, null, null, 0, 0, null);
    }

    /** An id selector. */
    public static SelectorComponent ofHash(String value) {
        return new SelectorComponent(Kind.HASH, value, null, null, null, 0, 0, null);
    }

    /** The universal selector. */
    public static SelectorComponent star() {
        return new SelectorComponent(Kind.STAR, null, null, null, null, 0, 0, null);
    }

    /** The {@code >} combinator. */
    public static SelectorComponent combChild() {
        return new SelectorComponent(Kind.COMB_CHILD, null, null, null, null, 0, 0, null);
    }

    /** The descendant combinator. */
    public static SelectorComponent combDescendant() {
        return new SelectorComponent(Kind.COMB_DESCENDANT, null, null, null, null, 0, 0, null);
    }

    /** An {@code :nth-child()} selector. */
    public static SelectorComponent nthChild(int a, int b, Selector sel) {
        return new SelectorComponent(Kind.NTH_CHILD, null, null, null, null, a, b, sel);
    }

    /** An attribute selector. */
    public static SelectorComponent ofAttr(String name, String value, AttrOperator op) {
        return new SelectorComponent(Kind.ATTR, null, name, value, op, 0, 0, null);
    }

    /** The Display text, as the original's. */
    public String display() {
        switch (kind) {
            case CLASS:
                return "." + value;
            case ELEMENT:
                return value;
            case HASH:
                return "#" + value;
            case STAR:
                return " * ";
            case COMB_CHILD:
                return " > ";
            case COMB_DESCENDANT:
                return " ";
            case NTH_CHILD:
                return ":nth-child(" + a + "n+" + b + ")";
            case ATTR:
                if (operator == AttrOperator.PRESENT) {
                    return "[" + name + "]";
                }
                return "[" + name + " = \"" + attrValue + "\"]";
            default:
                return "";
        }
    }

    @Override
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        if (!(other instanceof SelectorComponent)) {
            return false;
        }
        SelectorComponent o = (SelectorComponent) other;
        if (kind != o.kind) {
            return false;
        }
        switch (kind) {
            case CLASS:
            case ELEMENT:
            case HASH:
                return value.equals(o.value);
            case STAR:
            case COMB_CHILD:
            case COMB_DESCENDANT:
                return true;
            case NTH_CHILD:
                return a == o.a && b == o.b && sel.equals(o.sel);
            case ATTR:
                return name.equals(o.name) && operator == o.operator
                        && (attrValue == null ? o.attrValue == null : attrValue.equals(o.attrValue));
            default:
                return false;
        }
    }

    @Override
    public int hashCode() {
        int result = kind.hashCode();
        if (value != null) {
            result = 31 * result + value.hashCode();
        }
        if (name != null) {
            result = 31 * result + name.hashCode();
        }
        return result;
    }

    @Override
    public String toString() {
        return display();
    }
}
