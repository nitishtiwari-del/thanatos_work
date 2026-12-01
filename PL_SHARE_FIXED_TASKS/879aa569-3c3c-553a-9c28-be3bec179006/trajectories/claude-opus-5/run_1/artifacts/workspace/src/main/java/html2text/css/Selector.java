// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

import java.util.List;

import html2text.dom.Attribute;
import html2text.dom.DomNode;

/**
 * A selector: a list of components with the rightmost first, so that matching starts at the
 * element and walks up the tree, and an optional pseudo element.
 *
 * @param components the components, rightmost first
 * @param pseudoElement the pseudo element, or null
 */
public record Selector(List<SelectorComponent> components, PseudoElement pseudoElement) {

    /**
     * Returns whether this selector matches a node.
     *
     * @param node the node to test
     * @return true if the selector matches
     */
    public boolean matches(DomNode node) {
        return matches(components, 0, node);
    }

    private static boolean matches(List<SelectorComponent> components, int index, DomNode node) {
        if (index >= components.size()) {
            return true;
        }
        SelectorComponent component = components.get(index);
        if (component instanceof SelectorComponent.ClassName className) {
            if (node.kind() != DomNode.Kind.ELEMENT) {
                return false;
            }
            for (Attribute attribute : node.attributes()) {
                if (attribute.name().equals("class")) {
                    for (String candidate : html2text.Chars.splitWhitespace(attribute.value())) {
                        if (candidate.equals(className.name())) {
                            return matches(components, index + 1, node);
                        }
                    }
                }
            }
            return false;
        }
        if (component instanceof SelectorComponent.Attr attr) {
            if (node.kind() != DomNode.Kind.ELEMENT) {
                return false;
            }
            for (Attribute attribute : node.attributes()) {
                if (attribute.name().equals(attr.name())) {
                    if (attr.operator() == AttrOperator.PRESENT) {
                        return matches(components, index + 1, node);
                    }
                    if (attr.value() == null) {
                        throw new IllegalStateException("No value in Attr equality comparison");
                    }
                    return attribute.value().equals(attr.value())
                            && matches(components, index + 1, node);
                }
            }
            return false;
        }
        if (component instanceof SelectorComponent.Hash hash) {
            if (node.kind() == DomNode.Kind.ELEMENT) {
                for (Attribute attribute : node.attributes()) {
                    if (attribute.name().equals("id") && attribute.value().equals(hash.value())) {
                        return matches(components, index + 1, node);
                    }
                }
            }
            return false;
        }
        if (component instanceof SelectorComponent.ElementName element) {
            if (node.kind() == DomNode.Kind.ELEMENT && element.name().equals(node.name())) {
                return matches(components, index + 1, node);
            }
            return false;
        }
        if (component instanceof SelectorComponent.Star) {
            return matches(components, index + 1, node);
        }
        if (component instanceof SelectorComponent.CombChild) {
            DomNode parent = node.parent();
            return parent != null && matches(components, index + 1, parent);
        }
        if (component instanceof SelectorComponent.CombDescendant) {
            DomNode parent = node.parent();
            if (parent == null) {
                return false;
            }
            return matches(components, index + 1, parent) || matches(components, index, parent);
        }
        if (component instanceof SelectorComponent.NthChild nth) {
            DomNode parent = node.parent();
            if (parent == null) {
                return false;
            }
            int childIndex = 0;
            for (DomNode child : parent.children()) {
                if (child.kind() == DomNode.Kind.ELEMENT) {
                    if (nth.selector().matches(child)) {
                        childIndex++;
                        if (child == node) {
                            break;
                        }
                    } else if (child == node) {
                        return false;
                    }
                }
            }
            if (childIndex == 0) {
                // The child wasn't found.
                return false;
            }
            // The selector matches if the index is a*n + b for some n >= 0.
            int offset = childIndex - nth.b();
            if (nth.a() == 0) {
                return offset == 0 && matches(components, index + 1, node);
            }
            if (offset % nth.a() != 0) {
                return false;
            }
            return offset / nth.a() >= 0 && matches(components, index + 1, node);
        }
        return false;
    }

    /**
     * Returns the specificity of this selector.
     *
     * @return the specificity
     */
    public Specificity specificity() {
        Specificity result = new Specificity();
        for (SelectorComponent component : components) {
            if (component instanceof SelectorComponent.ClassName
                    || component instanceof SelectorComponent.Attr) {
                result.addClass();
            } else if (component instanceof SelectorComponent.ElementName) {
                result.addType();
            } else if (component instanceof SelectorComponent.Hash) {
                result.addId();
            } else if (component instanceof SelectorComponent.NthChild nth) {
                result.addClass();
                result.add(nth.selector().specificity());
            }
        }
        return result;
    }

    @Override
    public String toString() {
        StringBuilder result = new StringBuilder();
        for (int i = components.size() - 1; i >= 0; i--) {
            result.append(components.get(i));
        }
        if (pseudoElement != null) {
            result.append(pseudoElement);
        }
        return result.toString();
    }
}
