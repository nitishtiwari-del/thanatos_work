// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

/**
 * The specificity of a selector: whether it is inline, and how many id, class and type
 * components it has.
 */
public final class Specificity implements Comparable<Specificity> {

    private final boolean inline;
    private int id;
    private int className;
    private int type;

    /** Creates a specificity with no components. */
    public Specificity() {
        this(false);
    }

    private Specificity(boolean inline) {
        this.inline = inline;
    }

    /**
     * Returns the specificity of a style given in a {@code style} attribute.
     *
     * @return the inline specificity
     */
    public static Specificity inline() {
        return new Specificity(true);
    }

    /** Counts one more id component. */
    void addId() {
        id++;
    }

    /** Counts one more class or attribute component. */
    void addClass() {
        className++;
    }

    /** Counts one more element type component. */
    void addType() {
        type++;
    }

    /**
     * Adds the components of another specificity to this one.
     *
     * @param other the specificity to add
     */
    void add(Specificity other) {
        id += other.id;
        className += other.className;
        type += other.type;
    }

    @Override
    public int compareTo(Specificity other) {
        int result = Boolean.compare(inline, other.inline);
        if (result != 0) {
            return result;
        }
        result = Integer.compare(id, other.id);
        if (result != 0) {
            return result;
        }
        result = Integer.compare(className, other.className);
        if (result != 0) {
            return result;
        }
        return Integer.compare(type, other.type);
    }

    @Override
    public boolean equals(Object other) {
        return other instanceof Specificity specificity && compareTo(specificity) == 0;
    }

    @Override
    public int hashCode() {
        return (inline ? 1 : 0) * 31 * 31 * 31 + id * 31 * 31 + className * 31 + type;
    }

    @Override
    public String toString() {
        return "Specificity{inline=" + inline + ", id=" + id + ", class=" + className
                + ", type=" + type + "}";
    }
}
