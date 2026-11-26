// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

/**
 * An annotation which a {@link TextDecorator} attaches to a span of text.
 *
 * <p>The plain and trivial decorators have no annotations to add and use {@link Unit}; the rich
 * decorator uses {@link RichAnnotation}.
 */
public sealed interface Annotation permits Unit, RichAnnotation {
}
