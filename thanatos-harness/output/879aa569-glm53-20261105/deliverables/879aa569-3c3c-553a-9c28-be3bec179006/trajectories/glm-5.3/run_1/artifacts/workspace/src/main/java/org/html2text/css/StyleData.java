package org.html2text.css;

import java.util.ArrayList;
import java.util.List;

import org.jsoup.nodes.Element;
import org.jsoup.nodes.Node;
import org.html2text.Colour;
import org.html2text.ComputedStyle;
import org.html2text.dom.Dom;
import org.html2text.css.Css.Selector;
import org.html2text.css.Css.SelectorComponent;
import org.html2text.css.CssParser.Decl;
import org.html2text.css.CssParser.Declaration;

/**
 * The stylesheets used while building the render tree: the user agent's, the
 * user's and the document's own rules.
 */
public final class StyleData {
    private final List<Css.Ruleset> agentRules = new ArrayList<>();
    private final List<Css.Ruleset> userRules = new ArrayList<>();
    private final List<Css.Ruleset> authorRules = new ArrayList<>();

    /** Add some CSS source to be included as part of the user agent's rules. */
    public void addAgentCss(String css) {
        doAddCss(css, agentRules, true);
    }

    /** Add some CSS source to be included as part of the user's rules. */
    public void addUserCss(String css) {
        doAddCss(css, userRules, true);
    }

    /** Add some CSS source to be included as part of the document's rules. */
    public void addAuthorCss(String css) {
        doAddCss(css, authorRules, false);
    }

    /** Add some CSS source, parsed, keeping the rules the library supports. */
    private static void doAddCss(String css, List<Css.Ruleset> rules, boolean allowExtensions) {
        List<CssParser.RuleSet> ss = CssParser.parseStylesheet(css);
        for (CssParser.RuleSet rule : ss) {
            List<Css.StyleDecl> styles = stylesFromProperties(rule.declarations(), allowExtensions);
            if (!styles.isEmpty()) {
                for (Selector selector : rule.selectors()) {
                    rules.add(new Css.Ruleset(selector, new ArrayList<>(styles)));
                }
            }
        }
    }

    /** Add rules as part of the user agent's rules. */
    public void addAgentRules(List<Css.Ruleset> rules) {
        agentRules.addAll(rules);
    }

    /** Merge style data from other into this one; other's rules come last. */
    public void merge(StyleData other) {
        agentRules.addAll(other.agentRules);
        userRules.addAll(other.userRules);
        authorRules.addAll(other.authorRules);
    }

    /**
     * Turn a ruleset's declarations into the styles the library supports.
     *
     * <p>A height of zero with {@code overflow: hidden} means the element is
     * treated as {@code display: none}.
     */
    public static List<Css.StyleDecl> stylesFromProperties(List<Declaration> decls,
            boolean allowExtensions) {
        List<Css.StyleDecl> styles = new ArrayList<>();
        boolean overflowHidden = false;
        boolean heightZero = false;
        for (Declaration decl : decls) {
            boolean important = decl.important();
            if (decl.data() instanceof Decl.Color c) {
                styles.add(new Css.StyleDecl(new Css.Style.ColourStyle(c.value()), important));
            } else if (decl.data() instanceof Decl.BackgroundColor c) {
                styles.add(new Css.StyleDecl(new Css.Style.BgColourStyle(c.value()), important));
            } else if (decl.data() instanceof Decl.HeightDecl h) {
                if (h.value().length() == 0.0f) {
                    heightZero = true;
                }
            } else if (decl.data() instanceof Decl.MaxHeight h) {
                if (h.value().length() == 0.0f) {
                    heightZero = true;
                }
            } else if (decl.data() instanceof Decl.OverflowDecl o) {
                if (o.value() == CssParser.Overflow.HIDDEN) {
                    overflowHidden = true;
                }
            } else if (decl.data() instanceof Decl.OverflowYDecl o) {
                if (o.value() == CssParser.Overflow.HIDDEN) {
                    overflowHidden = true;
                }
            } else if (decl.data() instanceof Decl.DisplayDecl d) {
                if (d.value() == ComputedStyle.Display.NONE) {
                    styles.add(new Css.StyleDecl(new Css.Style.DisplayStyle(d.value()), important));
                }
            } else if (decl.data() instanceof Decl.WhiteSpaceDecl ws) {
                styles.add(new Css.StyleDecl(new Css.Style.WhiteSpaceStyle(ws.value()), important));
            } else if (decl.data() instanceof Decl.Content content) {
                styles.add(new Css.StyleDecl(
                        new Css.Style.ContentStyle(new ComputedStyle.PseudoContent(content.text())),
                        important));
            }
        }
        // If the height is set to zero and overflow hidden, treat as display: none
        if (heightZero && overflowHidden) {
            styles.add(new Css.StyleDecl(new Css.Style.DisplayStyle(ComputedStyle.Display.NONE),
                    false));
        }
        return styles;
    }

    /** The style computed for a node from its parent's style and the rules. */
    public ComputedStyle computedStyle(ComputedStyle parentStyle, Node handle, boolean useDocCss) {
        ComputedStyle result = parentStyle.inherit();

        for (OriginRules rules : new OriginRules[] {
                new OriginRules(ComputedStyle.StyleOrigin.AGENT, agentRules),
                new OriginRules(ComputedStyle.StyleOrigin.USER, userRules),
                new OriginRules(ComputedStyle.StyleOrigin.AUTHOR, authorRules)}) {
            for (Css.Ruleset rule : rules.rules) {
                if (matches(rule.selector(), handle)) {
                    for (Css.StyleDecl style : rule.styles()) {
                        result.mergeStyle(style, style.important(), rules.origin,
                                rule.selector().specificity(), rule.selector().pseudoElement());
                    }
                }
            }
        }

        if (useDocCss) {
            // Now look for a style attribute.
            if (handle instanceof Element element) {
                for (Dom.Attribute attr : Dom.attributes(element)) {
                    if (attr.name().equals("style")) {
                        List<Css.StyleDecl> styleRules = CssParser.parseStyleAttribute(attr.value());
                        for (Css.StyleDecl style : styleRules) {
                            result.mergeStyle(style, false, ComputedStyle.StyleOrigin.AUTHOR,
                                    ComputedStyle.Specificity.inline(), null);
                        }
                    } else if (attr.name().equals("color")) {
                        Colour colour = CssParser.parseColorAttribute(attr.value());
                        if (colour != null) {
                            result.mergeStyle(
                                    new Css.StyleDecl(new Css.Style.ColourStyle(colour), false),
                                    false, ComputedStyle.StyleOrigin.AUTHOR,
                                    ComputedStyle.Specificity.inline(), null);
                        }
                    } else if (attr.name().equals("bgcolor")) {
                        Colour colour = CssParser.parseColorAttribute(attr.value());
                        if (colour != null) {
                            result.mergeStyle(
                                    new Css.StyleDecl(new Css.Style.BgColourStyle(colour), false),
                                    false, ComputedStyle.StyleOrigin.AUTHOR,
                                    ComputedStyle.Specificity.inline(), null);
                        }
                    }
                }
            }
        }

        return result;
    }

    private record OriginRules(ComputedStyle.StyleOrigin origin, List<Css.Ruleset> rules) {
    }

    @Override
    public String toString() {
        StringBuilder sb = new StringBuilder();
        if (!agentRules.isEmpty()) {
            sb.append("Agent rules:\n");
            for (Css.Ruleset ruleset : agentRules) {
                sb.append(ruleset);
            }
        }
        if (!userRules.isEmpty()) {
            sb.append("User rules:\n");
            for (Css.Ruleset ruleset : userRules) {
                sb.append(ruleset);
            }
        }
        if (!authorRules.isEmpty()) {
            sb.append("Author rules:\n");
            for (Css.Ruleset ruleset : authorRules) {
                sb.append(ruleset);
            }
        }
        return sb.toString();
    }

    /**
     * Extract the stylesheet data from a document: the text of its
     * {@code <style>} elements, added as the document's own rules.
     */
    public static StyleData domToStylesheet(Node handle) {
        List<String> styles = new ArrayList<>();
        collectStyleText(handle, styles);
        StyleData result = new StyleData();
        for (String css : styles) {
            // Ignore CSS parse errors, as the original does.
            result.addAuthorCss(css);
        }
        return result;
    }

    /** Collect the text of every {@code <style>} element in the tree. */
    private static void collectStyleText(Node node, List<String> out) {
        switch (Dom.kind(node)) {
            case DOCUMENT:
                for (Node child : Dom.children(node)) {
                    collectStyleText(child, out);
                }
                break;
            case ELEMENT:
                if (node instanceof Element element && Dom.isHtmlElement(element, "style")) {
                    StringBuilder text = new StringBuilder();
                    // Assume just a flat text node.
                    for (Node child : Dom.children(element)) {
                        if (Dom.kind(child) == Dom.NodeKind.TEXT) {
                            text.append(Dom.text(child));
                        }
                    }
                    out.add(text.toString());
                } else {
                    for (Node child : Dom.children(node)) {
                        collectStyleText(child, out);
                    }
                }
                break;
            default:
                break;
        }
    }

    /** Whether a selector matches a node. */
    static boolean matches(Selector selector, Node node) {
        return doMatches(selector.components(), 0, node);
    }

    /**
     * Match the components from the given index (the leaf end) against the
     * node.
     */
    private static boolean doMatches(List<SelectorComponent> comps, int index, Node node) {
        if (index >= comps.size()) {
            return true;
        }
        SelectorComponent comp = comps.get(index);
        if (comp instanceof SelectorComponent.Cls cls) {
            if (!(node instanceof Element element)) {
                return false;
            }
            for (Dom.Attribute attr : Dom.attributes(element)) {
                if (attr.name().equals("class")) {
                    for (String one : org.html2text.util.Text.splitWhitespace(attr.value())) {
                        if (one.equals(cls.name())) {
                            return doMatches(comps, index + 1, node);
                        }
                    }
                }
            }
            return false;
        }
        if (comp instanceof SelectorComponent.Attr attr) {
            if (!(node instanceof Element element)) {
                return false;
            }
            for (Dom.Attribute one : Dom.attributes(element)) {
                if (one.name().equals(attr.name())) {
                    switch (attr.op()) {
                        case PRESENT:
                            return doMatches(comps, index + 1, node);
                        case EQUAL:
                        default:
                            if (one.value().equals(attr.value())) {
                                return doMatches(comps, index + 1, node);
                            }
                            return false;
                    }
                }
            }
            return false;
        }
        if (comp instanceof SelectorComponent.Hash hash) {
            if (node instanceof Element element) {
                for (Dom.Attribute attr : Dom.attributes(element)) {
                    if (attr.name().equals("id") && attr.value().equals(hash.value())) {
                        return doMatches(comps, index + 1, node);
                    }
                }
            }
            return false;
        }
        if (comp instanceof SelectorComponent.Element elt) {
            if (node instanceof Element element
                    && elt.name().equals(Dom.localName(element))) {
                return doMatches(comps, index + 1, node);
            }
            return false;
        }
        if (comp instanceof SelectorComponent.Star) {
            return doMatches(comps, index + 1, node);
        }
        if (comp instanceof SelectorComponent.CombChild) {
            Node parent = node.parentNode();
            if (parent != null) {
                return doMatches(comps, index + 1, parent);
            }
            return false;
        }
        if (comp instanceof SelectorComponent.CombDescendant) {
            Node parent = node.parentNode();
            if (parent != null) {
                return doMatches(comps, index + 1, parent)
                        || doMatches(comps, index, parent);
            }
            return false;
        }
        if (comp instanceof SelectorComponent.NthChild nth) {
            Node parent = node.parentNode();
            if (parent == null) {
                return false;
            }
            int idx = 0;
            for (Node child : Dom.children(parent)) {
                if (Dom.kind(child) == Dom.NodeKind.ELEMENT) {
                    if (matches(nth.sel(), child)) {
                        idx += 1;
                        if (child == node) {
                            break;
                        }
                    } else if (child == node) {
                        return false;
                    }
                }
            }
            if (idx == 0) {
                // The child wasn't found(?)
                return false;
            }
            // The selector matches if idx == a*n + b, where n >= 0
            int idxOffset = idx - nth.b();
            if (nth.a() == 0) {
                return idxOffset == 0 && doMatches(comps, index + 1, node);
            }
            if (idxOffset % nth.a() != 0) {
                // Not a multiple
                return false;
            }
            int n = idxOffset / nth.a();
            return n >= 0 && doMatches(comps, index + 1, node);
        }
        return false;
    }
}
