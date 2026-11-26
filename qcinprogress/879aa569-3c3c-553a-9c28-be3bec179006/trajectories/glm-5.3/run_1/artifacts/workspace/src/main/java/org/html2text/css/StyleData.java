// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.css;

import java.util.ArrayList;
import java.util.List;

import org.html2text.Colour;
import org.html2text.ComputedStyle;
import org.html2text.Html2TextError;
import org.html2text.Specificity;
import org.html2text.StyleOrigin;
import org.html2text.WhiteSpace;
import org.html2text.dom.DomNode;

/**
 * Stylesheet data which can be used while building the render tree: rule
 * sets from the agent, user and author stylesheets, and the computation of
 * an element's style from them.
 */
public final class StyleData {
    private final List<Ruleset> agentRules = new ArrayList<>();
    private final List<Ruleset> userRules = new ArrayList<>();
    private final List<Ruleset> authorRules = new ArrayList<>();

    /** Empty style data. */
    public StyleData() {
    }

    /** Whether there are no rules at all. */
    public boolean isEmpty() {
        return agentRules.isEmpty() && userRules.isEmpty() && authorRules.isEmpty();
    }

    /** A copy of this style data, as the original's Clone derive. */
    public StyleData copy() {
        StyleData result = new StyleData();
        result.agentRules.addAll(agentRules);
        result.userRules.addAll(userRules);
        result.authorRules.addAll(authorRules);
        return result;
    }

    /**
     * Extract stylesheet data from a document: the contents of its
     * {@code <style>} elements, as author CSS.
     */
    public static StyleData domToStylesheet(DomNode handle) {
        // Collect the style texts in document order, without recursing.
        List<String> styles = new ArrayList<>();
        java.util.Deque<DomNode> pending = new java.util.ArrayDeque<>();
        pending.push(handle);
        while (!pending.isEmpty()) {
            DomNode node = pending.pop();
            if (node.kind == DomNode.Kind.ELEMENT && node.namespace == DomNode.Namespace.HTML
                    && node.name.equals("style")) {
                StringBuilder result = new StringBuilder();
                // Assume just a flat text node.
                for (DomNode child : node.children) {
                    if (child.kind == DomNode.Kind.TEXT) {
                        result.append(child.name);
                    }
                }
                styles.add(result.toString());
                continue;
            }
            for (int i = node.children.size() - 1; i >= 0; i--) {
                pending.push(node.children.get(i));
            }
        }
        StyleData result = new StyleData();
        for (String css : styles) {
            // Ignore CSS parse errors.
            try {
                result.addAuthorCss(css);
            } catch (Html2TextError e) {
                // Ignored: an unusable style sheet contributes no rules.
            }
        }
        return result;
    }

    /** Add pre-parsed rules as user agent rules. */
    public void addAgentRules(List<Ruleset> rules) {
        agentRules.addAll(rules);
    }

    /** Add CSS source to be included as part of the user agent ("browser") CSS rules. */
    public void addAgentCss(String css) throws Html2TextError {
        doAddCss(css, agentRules, true);
    }

    /** Add CSS source to be included as part of the user CSS rules. */
    public void addUserCss(String css) throws Html2TextError {
        doAddCss(css, userRules, true);
    }

    /** Add CSS source to be included as part of the document/author CSS rules. */
    public void addAuthorCss(String css) throws Html2TextError {
        doAddCss(css, authorRules, false);
    }

    /** Merge style data from other into this one; other's rules come later. */
    public void merge(StyleData other) {
        agentRules.addAll(other.agentRules);
        userRules.addAll(other.userRules);
        authorRules.addAll(other.authorRules);
    }

    private static void doAddCss(String css, List<Ruleset> rules,
            boolean allowExtensions) throws Html2TextError {
        List<CssParser.RuleSet> ss = CssParser.parseStylesheet(css);
        for (CssParser.RuleSet rule : ss) {
            List<StyleDecl> styles = stylesFromDeclarations(rule.declarations, allowExtensions);
            if (!styles.isEmpty()) {
                for (Selector selector : rule.selectors) {
                    rules.add(new Ruleset(selector, new ArrayList<>(styles)));
                }
            }
        }
    }

    /**
     * The styles the library supports, from parsed declarations; a zero
     * height with hidden overflow is treated as display: none.
     */
    public static List<StyleDecl> stylesFromProperties(
            List<CssParser.Declaration> decls, boolean allowExtensions) {
        return stylesFromDeclarations(decls, allowExtensions);
    }

    private static List<StyleDecl> stylesFromDeclarations(
            List<CssParser.Declaration> decls, boolean allowExtensions) {
        List<StyleDecl> styles = new ArrayList<>();
        boolean overflowHidden = false;
        boolean heightZero = false;
        for (CssParser.Declaration decl : decls) {
            CssParser.Decl data = decl.data;
            switch (data.kind) {
                case COLOR:
                    styles.add(StyleDecl.colour(data.colour, decl.important));
                    break;
                case BACKGROUND_COLOR:
                    styles.add(StyleDecl.bgColour(data.colour, decl.important));
                    break;
                case HEIGHT:
                case MAX_HEIGHT:
                    if (data.height.length == 0.0f) {
                        heightZero = true;
                    }
                    break;
                case OVERFLOW:
                case OVERFLOW_Y:
                    if (data.overflow == CssParser.Overflow.HIDDEN) {
                        overflowHidden = true;
                    }
                    break;
                case DISPLAY:
                    styles.add(StyleDecl.displayNone(decl.important));
                    break;
                case WHITE_SPACE:
                    styles.add(StyleDecl.whiteSpace(data.whiteSpace, decl.important));
                    break;
                case CONTENT:
                    styles.add(StyleDecl.content(new PseudoContent(data.content), decl.important));
                    break;
                default:
                    break;
            }
        }
        // If the height is set to zero and overflow hidden, treat as display: none.
        if (heightZero && overflowHidden) {
            styles.add(StyleDecl.displayNone(Importance.DEFAULT));
        }
        return styles;
    }

    /**
     * The computed style of a node: the inherited style, then every matching
     * rule set in agent, user and author order, then (if the document's CSS is
     * in use) the style, color and bgcolor attributes.
     */
    public ComputedStyle computedStyle(ComputedStyle parentStyle, DomNode handle,
            boolean useDocCss) {
        ComputedStyle result = parentStyle.inherit();

        for (StyleOrigin origin : new StyleOrigin[] {StyleOrigin.AGENT, StyleOrigin.USER,
                StyleOrigin.AUTHOR}) {
            for (Ruleset ruleset : rulesFor(origin)) {
                if (ruleset.selector.matches(handle)) {
                    for (StyleDecl style : ruleset.styles) {
                        mergeComputedStyle(result, style.importance == Importance.IMPORTANT,
                                origin, ruleset.selector.specificity(),
                                ruleset.selector.pseudoElement, style);
                    }
                }
            }
        }

        if (useDocCss) {
            // Now look for a style attribute.
            for (DomNode.Attribute attr : handle.attributes) {
                if (attr.name.equals("style")) {
                    List<StyleDecl> rules;
                    try {
                        rules = CssParser.parseStyleAttribute(attr.value);
                    } catch (Html2TextError e) {
                        rules = new ArrayList<>();
                    }
                    for (StyleDecl style : rules) {
                        mergeComputedStyle(result, false, StyleOrigin.AUTHOR,
                                Specificity.inline(), null, style);
                    }
                } else if (attr.name.equals("color")) {
                    Colour colour = CssParser.parseColorAttribute(attr.value);
                    if (colour != null) {
                        mergeComputedStyle(result, false, StyleOrigin.AUTHOR,
                                Specificity.inline(), null,
                                StyleDecl.colour(colour, Importance.DEFAULT));
                    }
                } else if (attr.name.equals("bgcolor")) {
                    Colour colour = CssParser.parseColorAttribute(attr.value);
                    if (colour != null) {
                        mergeComputedStyle(result, false, StyleOrigin.AUTHOR,
                                Specificity.inline(), null,
                                StyleDecl.bgColour(colour, Importance.DEFAULT));
                    }
                }
            }
        }

        return result;
    }

    private List<Ruleset> rulesFor(StyleOrigin origin) {
        switch (origin) {
            case AGENT:
                return agentRules;
            case USER:
                return userRules;
            case AUTHOR:
                return authorRules;
            default:
                return new ArrayList<>();
        }
    }

    private static void mergeComputedStyle(ComputedStyle result, boolean important,
            StyleOrigin origin, Specificity specificity, PseudoElement pseudo,
            StyleDecl style) {
        ComputedStyle target = result;
        if (pseudo == PseudoElement.BEFORE) {
            // Ideally this should inherit from the parent; however the parent
            // style has not finished computing yet.
            if (result.contentBefore == null) {
                result.contentBefore = new ComputedStyle();
            }
            target = result.contentBefore;
        } else if (pseudo == PseudoElement.AFTER) {
            if (result.contentAfter == null) {
                result.contentAfter = new ComputedStyle();
            }
            target = result.contentAfter;
        }
        switch (style.style) {
            case COLOUR:
                target.colour.maybeUpdate(important, origin, specificity, style.colour);
                break;
            case BG_COLOUR:
                target.bgColour.maybeUpdate(important, origin, specificity, style.colour);
                break;
            case DISPLAY_NONE:
                // There is no "not display: none" to cancel it.
                target.display.maybeUpdate(important, origin, specificity, Boolean.TRUE);
                break;
            case WHITE_SPACE:
                target.whiteSpace.maybeUpdate(important, origin, specificity, style.whiteSpace);
                break;
            case CONTENT:
                target.content.maybeUpdate(important, origin, specificity, style.content);
                break;
            default:
                break;
        }
    }

    /** The Display text, as the original's. */
    @Override
    public String toString() {
        StringBuilder sb = new StringBuilder();
        if (!agentRules.isEmpty()) {
            sb.append("Agent rules:\n");
            for (Ruleset ruleset : agentRules) {
                sb.append(ruleset.display());
            }
        }
        if (!userRules.isEmpty()) {
            sb.append("User rules:\n");
            for (Ruleset ruleset : userRules) {
                sb.append(ruleset.display());
            }
        }
        if (!authorRules.isEmpty()) {
            sb.append("Author rules:\n");
            for (Ruleset ruleset : authorRules) {
                sb.append(ruleset.display());
            }
        }
        return sb.toString();
    }
}
