// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.dom;

/**
 * An attribute of an element.
 *
 * @param name the local name of the attribute, lowercased for HTML elements
 * @param value the attribute value
 */
public record Attribute(String name, String value) {
}
