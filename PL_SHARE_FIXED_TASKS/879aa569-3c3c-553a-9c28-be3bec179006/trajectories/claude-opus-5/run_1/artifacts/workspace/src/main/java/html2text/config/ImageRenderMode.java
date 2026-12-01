// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.config;

/** How images with missing or empty alt text are handled. */
public final class ImageRenderMode {

    /** Which of the modes this is. */
    public enum Kind {
        /** Ignore {@code <img>} without alt, or {@code <svg>} without a title. */
        IGNORE_EMPTY,
        /** Always process images; the decorator handles them. */
        SHOW_ALWAYS,
        /** Use a fixed replacement text, such as an emoji. */
        REPLACE,
        /** Replace with the last component of the link filename, if any. */
        FILENAME,
    }

    private static final ImageRenderMode IGNORE_EMPTY = new ImageRenderMode(Kind.IGNORE_EMPTY, null);
    private static final ImageRenderMode SHOW_ALWAYS = new ImageRenderMode(Kind.SHOW_ALWAYS, null);
    private static final ImageRenderMode FILENAME = new ImageRenderMode(Kind.FILENAME, null);

    private final Kind kind;
    private final String replacement;

    private ImageRenderMode(Kind kind, String replacement) {
        this.kind = kind;
        this.replacement = replacement;
    }

    /**
     * Returns the mode which ignores images with no alt text.
     *
     * @return the mode
     */
    public static ImageRenderMode ignoreEmpty() {
        return IGNORE_EMPTY;
    }

    /**
     * Returns the mode which always renders images.
     *
     * @return the mode
     */
    public static ImageRenderMode showAlways() {
        return SHOW_ALWAYS;
    }

    /**
     * Returns the mode which renders the filename of the image source.
     *
     * @return the mode
     */
    public static ImageRenderMode filename() {
        return FILENAME;
    }

    /**
     * Returns the mode which renders a fixed replacement text.
     *
     * @param text the replacement text
     * @return the mode
     */
    public static ImageRenderMode replace(String text) {
        return new ImageRenderMode(Kind.REPLACE, text);
    }

    /**
     * Returns which mode this is.
     *
     * @return the kind of mode
     */
    public Kind kind() {
        return kind;
    }

    /**
     * Returns the replacement text of a {@link Kind#REPLACE} mode.
     *
     * @return the replacement text, or null
     */
    public String replacement() {
        return replacement;
    }
}
