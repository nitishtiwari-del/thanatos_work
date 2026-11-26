package org.html2text.render;

/**
 * The annotation of the plain and trivial decorators, which carry no
 * information: the Rust library's unit type.
 */
public final class Unit {
    /** The one annotation. */
    public static final Unit INSTANCE = new Unit();

    private Unit() {
    }

    @Override
    public String toString() {
        return "()";
    }
}
