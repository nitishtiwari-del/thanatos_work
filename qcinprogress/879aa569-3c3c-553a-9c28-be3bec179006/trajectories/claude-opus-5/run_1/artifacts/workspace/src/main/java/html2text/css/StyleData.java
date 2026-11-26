// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

import java.util.ArrayList;
import java.util.List;

import html2text.Colour;
import html2text.Html2TextException;
import html2text.dom.Attribute;
import html2text.dom.DomNode;

/** Stylesheet data which can be used while building the render tree. */
public final class StyleData {

    private final List<Ruleset> agentRules = new ArrayList<>();
    private final List<Ruleset> userRules = new ArrayList<>();
    private final List<Ruleset> authorRules = new ArrayList<>();

    /** Creates empty style data. */
    public StyleData() {
    }

    /**
     * Returns a copy of this style data.
     *
     * @return the copy
     */
    public StyleData copy() {
        StyleData result = new StyleData();
        result.agentRules.addAll(agentRules);
        result.userRules.addAll(userRules);
        result.authorRules.addAll(authorRules);
        return result;
    }

    /**
     * Turns parsed declarations into the styles the library supports.
     *
     * @param declarations the declarations of one block
     * @return the styles
     */
    static List<StyleDecl> stylesFromProperties(List<CssParser.Declaration> declarations) {
        List<StyleDecl> styles = new ArrayList<>();
        boolean overflowHidden = false;
        boolean heightZero = false;
        for (CssParser.Declaration declaration : declarations) {
            CssParser.Decl data = declaration.data();
            Importance importance = declaration.important();
            if (data instanceof CssParser.Decl.Color colour) {
                styles.add(new StyleDecl(new Style.Fg(colour.value()), importance));
            } else if (data instanceof CssParser.Decl.BackgroundColor colour) {
                styles.add(new StyleDecl(new Style.Bg(colour.value()), importance));
            } else if (data instanceof CssParser.Decl.HeightDecl height) {
                if (isZeroLength(height.value())) {
                    heightZero = true;
                }
            } else if (data instanceof CssParser.Decl.MaxHeight height) {
                if (isZeroLength(height.value())) {
                    heightZero = true;
                }
            } else if (data instanceof CssParser.Decl.OverflowDecl overflow) {
                if (overflow.value() == CssParser.Overflow.HIDDEN) {
                    overflowHidden = true;
                }
            } else if (data instanceof CssParser.Decl.OverflowY overflow) {
                if (overflow.value() == CssParser.Overflow.HIDDEN) {
                    overflowHidden = true;
                }
            } else if (data instanceof CssParser.Decl.DisplayDecl display) {
                if (display.value() == CssParser.DisplayValue.NONE) {
                    styles.add(new StyleDecl(new Style.Disp(Display.NONE), importance));
                }
            } else if (data instanceof CssParser.Decl.WhiteSpaceDecl whiteSpace) {
                styles.add(new StyleDecl(new Style.Ws(whiteSpace.value()), importance));
            } else if (data instanceof CssParser.Decl.Content content) {
                styles.add(new StyleDecl(
                        new Style.Content(new PseudoContent(content.text())), importance));
            }
        }
        // If the height is set to zero and overflow hidden, treat as display: none.
        if (heightZero && overflowHidden) {
            styles.add(new StyleDecl(new Style.Disp(Display.NONE), Importance.DEFAULT));
        }
        return styles;
    }

    private static boolean isZeroLength(CssParser.Height height) {
        return height instanceof CssParser.Height.Length length && length.value() == 0.0f;
    }

    private static void doAddCss(String css, List<Ruleset> rules) {
        for (CssParser.RuleSet rule : CssParser.parseStylesheet(css)) {
            List<StyleDecl> styles = stylesFromProperties(rule.declarations());
            if (!styles.isEmpty()) {
                for (Selector selector : rule.selectors()) {
                    rules.add(new Ruleset(selector, styles));
                }
            }
        }
    }

    /**
     * Adds rules to the user agent stylesheet.
     *
     * @param rules the rules to add
     */
    public void addAgentRules(List<Ruleset> rules) {
        agentRules.addAll(rules);
    }

    /**
     * Adds CSS source to the user agent stylesheet.
     *
     * @param css the source
     * @throws Html2TextException if the CSS cannot be parsed
     */
    public void addAgentCss(String css) throws Html2TextException {
        doAddCss(css, agentRules);
    }

    /**
     * Adds CSS source to the user stylesheet.
     *
     * @param css the source
     * @throws Html2TextException if the CSS cannot be parsed
     */
    public void addUserCss(String css) throws Html2TextException {
        doAddCss(css, userRules);
    }

    /**
     * Adds CSS source to the document's stylesheet.
     *
     * @param css the source
     * @throws Html2TextException if the CSS cannot be parsed
     */
    public void addAuthorCss(String css) throws Html2TextException {
        doAddCss(css, authorRules);
    }

    /**
     * Merges style data from another set into this one, with the other taking precedence.
     *
     * @param other the style data to merge in
     */
    public void merge(StyleData other) {
        agentRules.addAll(other.agentRules);
        userRules.addAll(other.userRules);
        authorRules.addAll(other.authorRules);
    }

    /**
     * Computes the style of a node.
     *
     * @param parentStyle the style inherited from the parent
     * @param node the node to compute the style of
     * @param useDocCss whether the document's own styles (including the style attribute) are used
     * @return the computed style
     */
    public ComputedStyle computedStyle(ComputedStyle parentStyle, DomNode node, boolean useDocCss) {
        ComputedStyle result = parentStyle.inherit();

        applyRules(result, StyleOrigin.AGENT, agentRules, node);
        applyRules(result, StyleOrigin.USER, userRules, node);
        applyRules(result, StyleOrigin.AUTHOR, authorRules, node);

        if (useDocCss && node.kind() == DomNode.Kind.ELEMENT) {
            for (Attribute attribute : node.attributes()) {
                if (attribute.name().equals("style")) {
                    for (StyleDecl style : CssParser.parseStyleAttribute(attribute.value())) {
                        mergeComputedStyle(result, false, StyleOrigin.AUTHOR,
                                Specificity.inline(), null, style);
                    }
                } else if (attribute.name().equals("color")) {
                    Colour colour = CssParser.parseColourAttribute(attribute.value());
                    if (colour != null) {
                        mergeComputedStyle(result, false, StyleOrigin.AUTHOR, Specificity.inline(),
                                null, new StyleDecl(new Style.Fg(colour), Importance.DEFAULT));
                    }
                } else if (attribute.name().equals("bgcolor")) {
                    Colour colour = CssParser.parseColourAttribute(attribute.value());
                    if (colour != null) {
                        mergeComputedStyle(result, false, StyleOrigin.AUTHOR, Specificity.inline(),
                                null, new StyleDecl(new Style.Bg(colour), Importance.DEFAULT));
                    }
                }
            }
        }

        return result;
    }

    private static void applyRules(ComputedStyle result, StyleOrigin origin, List<Ruleset> rules,
            DomNode node) {
        for (Ruleset rule : rules) {
            if (rule.selector().matches(node)) {
                for (StyleDecl style : rule.styles()) {
                    mergeComputedStyle(result, style.importance() == Importance.IMPORTANT, origin,
                            rule.selector().specificity(), rule.selector().pseudoElement(), style);
                }
            }
        }
    }

    private static void mergeComputedStyle(ComputedStyle result, boolean important,
            StyleOrigin origin, Specificity specificity, PseudoElement pseudoElement,
            StyleDecl style) {
        ComputedStyle target = switch (pseudoElement == null ? PseudoTarget.SELF
                : pseudoElement == PseudoElement.BEFORE ? PseudoTarget.BEFORE
                        : PseudoTarget.AFTER) {
            case SELF -> result;
            case BEFORE -> result.contentBeforeOrCreate();
            case AFTER -> result.contentAfterOrCreate();
        };
        Style value = style.style();
        if (value instanceof Style.Fg fg) {
            target.colour().maybeUpdate(important, origin, specificity, fg.colour());
        } else if (value instanceof Style.Bg bg) {
            target.bgColour().maybeUpdate(important, origin, specificity, bg.colour());
        } else if (value instanceof Style.Disp display) {
            target.display().maybeUpdate(important, origin, specificity, display.display());
        } else if (value instanceof Style.Ws whiteSpace) {
            target.whiteSpace().maybeUpdate(important, origin, specificity, whiteSpace.whiteSpace());
        } else if (value instanceof Style.Content content) {
            target.content().maybeUpdate(important, origin, specificity, content.content());
        }
    }

    /** Which style a declaration applies to. */
    private enum PseudoTarget {
        SELF,
        BEFORE,
        AFTER,
    }

    @Override
    public String toString() {
        StringBuilder result = new StringBuilder();
        if (!agentRules.isEmpty()) {
            result.append("Agent rules:\n");
            for (Ruleset ruleset : agentRules) {
                result.append(ruleset);
            }
        }
        if (!userRules.isEmpty()) {
            result.append("User rules:\n");
            for (Ruleset ruleset : userRules) {
                result.append(ruleset);
            }
        }
        if (!authorRules.isEmpty()) {
            result.append("Author rules:\n");
            for (Ruleset ruleset : authorRules) {
                result.append(ruleset);
            }
        }
        return result.toString();
    }
}
