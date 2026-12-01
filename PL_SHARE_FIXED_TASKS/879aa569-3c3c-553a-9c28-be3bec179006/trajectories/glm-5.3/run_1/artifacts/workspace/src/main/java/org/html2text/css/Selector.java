// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.css;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

import org.html2text.Chars;
import org.html2text.Specificity;
import org.html2text.dom.DomNode;

/**
 * A CSS selector: its components, right-most first, so that matching starts
 * at the node and walks up, plus an optional pseudo-element.
 */
public final class Selector {
    /** The components, right first. */
    public final List<SelectorComponent> components;
    /** The pseudo-element, or null. */
    public final PseudoElement pseudoElement;

    /** An empty selector. */
    public Selector() {
        components = Collections.emptyList();
        pseudoElement = null;
    }

    /** A selector from its components and pseudo-element. */
    public Selector(List<SelectorComponent> components, PseudoElement pseudoElement) {
        this.components = components;
        this.pseudoElement = pseudoElement;
    }

    /** The Display text, as the original's. */
    public String display() {
        StringBuilder sb = new StringBuilder();
        for (int i = components.size() - 1; i >= 0; i--) {
            sb.append(components.get(i).display());
        }
        if (pseudoElement == PseudoElement.BEFORE) {
            sb.append("::before");
        } else if (pseudoElement == PseudoElement.AFTER) {
            sb.append("::after");
        }
        return sb.toString();
    }

    /** Whether this selector matches a node. */
    public boolean matches(DomNode node) {
        return doMatches(components, 0, node);
    }

    private static boolean doMatches(List<SelectorComponent> comps, int index, DomNode node) {
        if (index >= comps.size()) {
            return true;
        }
        SelectorComponent comp = comps.get(index);
        switch (comp.kind) {
            case CLASS:
                if (node.kind != DomNode.Kind.ELEMENT) {
                    return false;
                }
                for (DomNode.Attribute attr : node.attributes) {
                    if (attr.name.equals("class")) {
                        for (String cls : Chars.splitWhitespace(attr.value)) {
                            if (cls.equals(comp.value)) {
                                return doMatches(comps, index + 1, node);
                            }
                        }
                    }
                }
                return false;
            case ATTR:
                if (node.kind != DomNode.Kind.ELEMENT) {
                    return false;
                }
                for (DomNode.Attribute attr : node.attributes) {
                    if (attr.name.equals(comp.name)) {
                        if (comp.operator == AttrOperator.PRESENT) {
                            return doMatches(comps, index + 1, node);
                        }
                        if (attr.value.equals(comp.value)) {
                            return doMatches(comps, index + 1, node);
                        }
                        return false;
                    }
                }
                return false;
            case HASH:
                if (node.kind == DomNode.Kind.ELEMENT) {
                    for (DomNode.Attribute attr : node.attributes) {
                        if (attr.name.equals("id") && attr.value.equals(comp.value)) {
                            return doMatches(comps, index + 1, node);
                        }
                    }
                }
                return false;
            case ELEMENT:
                return node.kind == DomNode.Kind.ELEMENT
                        && node.name.equals(comp.value)
                        && doMatches(comps, index + 1, node);
            case STAR:
                return doMatches(comps, index + 1, node);
            case COMB_CHILD:
                return node.parent != null && doMatches(comps, index + 1, node.parent);
            case COMB_DESCENDANT:
                if (node.parent == null) {
                    return false;
                }
                return doMatches(comps, index + 1, node.parent)
                        || doMatches(comps, index, node.parent);
            case NTH_CHILD:
                DomNode parent = node.parent;
                if (parent == null) {
                    return false;
                }
                int idx = 0;
                for (DomNode child : parent.children) {
                    if (child.kind == DomNode.Kind.ELEMENT) {
                        if (comp.sel.matches(child)) {
                            idx++;
                            if (child == node) {
                                break;
                            }
                        } else if (child == node) {
                            return false;
                        }
                    }
                }
                if (idx == 0) {
                    return false;
                }
                // The selector matches if idx == a*n + b for some n >= 0.
                int idxOffset = idx - comp.b;
                if (comp.a == 0) {
                    return idxOffset == 0 && doMatches(comps, index + 1, node);
                }
                if (idxOffset % comp.a != 0) {
                    return false;
                }
                int n = idxOffset / comp.a;
                return n >= 0 && doMatches(comps, index + 1, node);
            default:
                return false;
        }
    }

    /** The specificity of this selector. */
    public Specificity specificity() {
        int id = 0;
        int cls = 0;
        int typ = 0;
        for (SelectorComponent component : components) {
            switch (component.kind) {
                case CLASS:
                case ATTR:
                    cls++;
                    break;
                case ELEMENT:
                    typ++;
                    break;
                case HASH:
                    id++;
                    break;
                case NTH_CHILD:
                    cls++;
                    Specificity sub = component.sel.specificity();
                    id += sub.idCount();
                    cls += sub.classCount();
                    typ += sub.typeCount();
                    break;
                default:
                    break;
            }
        }
        return Specificity.of(id, cls, typ);
    }

    @Override
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        if (!(other instanceof Selector)) {
            return false;
        }
        Selector o = (Selector) other;
        return components.equals(o.components) && pseudoElement == o.pseudoElement;
    }

    @Override
    public int hashCode() {
        return components.hashCode() * 31 + (pseudoElement == null ? 0 : pseudoElement.hashCode());
    }

    @Override
    public String toString() {
        return display();
    }
}
