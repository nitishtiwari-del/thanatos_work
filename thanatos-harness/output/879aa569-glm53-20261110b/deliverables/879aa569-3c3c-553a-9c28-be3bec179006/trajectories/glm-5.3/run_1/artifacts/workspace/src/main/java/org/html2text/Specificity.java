// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

/**
 * The specificity of a CSS selector, with the inline style taking priority
 * over ids, classes and types in that order.
 */
public final class Specificity implements Comparable<Specificity> {
    private final boolean inline;
    private final int id;
    private final int cls;
    private final int typ;

    private Specificity(boolean inline, int id, int cls, int typ) {
        this.inline = inline;
        this.id = id;
        this.cls = cls;
        this.typ = typ;
    }

    /** The specificity of a style attribute. */
    public static Specificity inline() {
        return new Specificity(true, 0, 0, 0);
    }

    /** The specificity of a stylesheet selector. */
    public static Specificity of(int id, int cls, int typ) {
        return new Specificity(false, id, cls, typ);
    }

    /** The default (least specific) value. */
    public static Specificity none() {
        return new Specificity(false, 0, 0, 0);
    }

    /** The number of id selectors. */
    public int idCount() {
        return id;
    }

    /** The number of class and attribute selectors. */
    public int classCount() {
        return cls;
    }

    /** The number of element selectors. */
    public int typeCount() {
        return typ;
    }

    /** Add another specificity, as CSS does for compound selectors. */
    public Specificity add(Specificity other) {
        return new Specificity(inline || other.inline, id + other.id, cls + other.cls,
                typ + other.typ);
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
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        if (!(other instanceof Specificity)) {
            return false;
        }
        return compareTo((Specificity) other) == 0;
    }

    @Override
    public int hashCode() {
        int result = (inline ? 1 : 0);
        result = 31 * result + id;
        result = 31 * result + cls;
        result = 31 * result + typ;
        return result;
    }
}
