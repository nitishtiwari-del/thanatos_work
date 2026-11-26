// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.config;

import java.util.Objects;

/** Specify how images with missing or empty alt text are handled. */
public final class ImageRenderMode {
    /** Ignore {@code <img>} without alt, or {@code <svg>} without a {@code <title>}. */
    public static final ImageRenderMode IGNORE_EMPTY = new ImageRenderMode(Kind.IGNORE_EMPTY, null);
    /** Always process images (will be handled by the decorator). */
    public static final ImageRenderMode SHOW_ALWAYS = new ImageRenderMode(Kind.SHOW_ALWAYS, null);
    /** Replace with the last component of the link filename, if any. */
    public static final ImageRenderMode FILENAME = new ImageRenderMode(Kind.FILENAME, null);

    /** The kinds of image render mode. */
    public enum Kind {
        /** Ignore images with no alt text. */
        IGNORE_EMPTY,
        /** Always process images. */
        SHOW_ALWAYS,
        /** Use a fixed replacement text. */
        REPLACE,
        /** Replace with the last component of the link filename, if any. */
        FILENAME
    }

    private final Kind kind;
    private final String replaceText;

    private ImageRenderMode(Kind kind, String replaceText) {
        this.kind = kind;
        this.replaceText = replaceText;
    }

    /** Use a fixed replacement text (e.g. emoji). */
    public static ImageRenderMode replace(String text) {
        return new ImageRenderMode(Kind.REPLACE, text);
    }

    /** Which kind of mode this is. */
    public Kind kind() {
        return kind;
    }

    /** The fixed replacement text, for the REPLACE mode. */
    public String replaceText() {
        return replaceText;
    }

    /** Whether two modes are the same. */
    @Override
    public boolean equals(Object other) {
        if (!(other instanceof ImageRenderMode)) {
            return false;
        }
        ImageRenderMode o = (ImageRenderMode) other;
        return kind == o.kind && Objects.equals(replaceText, o.replaceText);
    }

    /** A hash code for the mode. */
    @Override
    public int hashCode() {
        return kind.hashCode() * 31 + Objects.hashCode(replaceText);
    }
}
