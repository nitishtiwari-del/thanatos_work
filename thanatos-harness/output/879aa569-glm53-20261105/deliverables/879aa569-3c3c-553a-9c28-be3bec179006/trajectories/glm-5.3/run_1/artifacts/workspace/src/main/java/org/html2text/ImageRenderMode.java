package org.html2text;

/**
 * How images with missing or empty alt text are handled.
 */
public sealed interface ImageRenderMode {
    /** Ignore {@code <img>} without alt, or {@code <svg>} without a title. */
    record IgnoreEmpty() implements ImageRenderMode {
    }

    /** Always process images; they will be handled by the decorator. */
    record ShowAlways() implements ImageRenderMode {
    }

    /** Use a fixed replacement text. */
    record Replace(String text) implements ImageRenderMode {
    }

    /** Replace with the last component of the link filename, if any. */
    record Filename() implements ImageRenderMode {
    }
}
