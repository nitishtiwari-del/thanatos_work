// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.List;

import org.junit.jupiter.api.Test;

import html2text.Colour;
import html2text.WhiteSpace;

/** The tests of the CSS parser of the original library. */
class CssParserTest {

    private static CssParser.Decl declaration(String text) {
        List<CssParser.Declaration> declarations = CssParser.parseRules(text);
        assertEquals(1, declarations.size(), text);
        return declarations.get(0).data();
    }

    private static Selector selector(String text) {
        return CssParser.parseSelector(text);
    }

    @Test
    void unknownDeclaration() {
        assertEquals(new CssParser.Decl.Unknown("foo"), declaration("foo:bar"));
    }

    @Test
    void overflow() {
        List<CssParser.Declaration> declarations =
                CssParser.parseRules("overflow: hidden; overflow-y: scroll");
        assertEquals(List.of(
                new CssParser.Declaration(
                        new CssParser.Decl.OverflowDecl(CssParser.Overflow.HIDDEN),
                        Importance.DEFAULT),
                new CssParser.Declaration(
                        new CssParser.Decl.OverflowY(CssParser.Overflow.SCROLL),
                        Importance.DEFAULT)), declarations);
    }

    @Test
    void colours() {
        assertEquals(List.of(
                new CssParser.Declaration(
                        new CssParser.Decl.Color(new Colour(0x11, 0x22, 0x33)),
                        Importance.DEFAULT),
                new CssParser.Declaration(
                        new CssParser.Decl.Color(new Colour(0xAB, 0xCD, 0xEF)),
                        Importance.DEFAULT)),
                CssParser.parseRules("color: #123; color: #abcdef"));
        assertEquals(new CssParser.Decl.Unknown("color"), declaration("color: inherit"));
        assertEquals(new CssParser.Decl.Color(new Colour(0xFF, 0xFF, 0xFF)),
                declaration("color: white"));
        assertEquals(new CssParser.Decl.Color(new Colour(1, 2, 3)),
                declaration("color: rgb(1, 2, 3)"));
    }

    @Test
    void heights() {
        assertEquals(List.of(
                new CssParser.Declaration(
                        new CssParser.Decl.HeightDecl(
                                new CssParser.Height.Length(0.0f, CssParser.LengthUnit.PX)),
                        Importance.DEFAULT),
                new CssParser.Declaration(
                        new CssParser.Decl.MaxHeight(
                                new CssParser.Height.Length(100.0f, CssParser.LengthUnit.CM)),
                        Importance.DEFAULT)),
                CssParser.parseRules("height: 0; max-height: 100cm"));
    }

    @Test
    void whiteSpace() {
        assertEquals(new CssParser.Decl.WhiteSpaceDecl(WhiteSpace.PRE),
                declaration("white-space: pre"));
        assertEquals(new CssParser.Decl.WhiteSpaceDecl(WhiteSpace.PRE_WRAP),
                declaration("white-space: pre-wrap"));
        assertEquals(new CssParser.Decl.WhiteSpaceDecl(WhiteSpace.NORMAL),
                declaration("white-space: nowrap"));
    }

    @Test
    void background() {
        assertEquals(new CssParser.Decl.BackgroundColor(new Colour(0xFF, 0xFF, 0xFF)),
                declaration("background: white"));
        assertEquals(new CssParser.Decl.BackgroundColor(new Colour(0xFF, 0xFF, 0xFF)),
                declaration("background: url('blah'), white"));
        assertEquals(new CssParser.Decl.Unknown("background"),
                declaration("background: url('blah'), foo"));
    }

    @Test
    void emptyStylesheet() {
        assertEquals(List.of(), CssParser.parseStylesheet(""));
    }

    @Test
    void stylesheetWithColour() {
        List<CssParser.RuleSet> rules = CssParser.parseStylesheet("""
                            foo {
                                color: #112233;
                            }
                            """);
        assertEquals(1, rules.size());
        assertEquals(List.of(new Selector(
                        List.of(new SelectorComponent.ElementName("foo")), null)),
                rules.get(0).selectors());
        assertEquals(List.of(new CssParser.Declaration(
                        new CssParser.Decl.Color(new Colour(0x11, 0x22, 0x33)),
                        Importance.DEFAULT)),
                rules.get(0).declarations());
    }

    @Test
    void stylesheetWithClass() {
        List<CssParser.RuleSet> rules = CssParser.parseStylesheet("""
                            .foo {
                                color: #112233;
                                background-color: #332211 !important;
                            }
                            """);
        assertEquals(1, rules.size());
        assertEquals(List.of(new Selector(
                        List.of(new SelectorComponent.ClassName("foo")), null)),
                rules.get(0).selectors());
        assertEquals(List.of(
                        new CssParser.Declaration(
                                new CssParser.Decl.Color(new Colour(0x11, 0x22, 0x33)),
                                Importance.DEFAULT),
                        new CssParser.Declaration(
                                new CssParser.Decl.BackgroundColor(new Colour(0x33, 0x22, 0x11)),
                                Importance.IMPORTANT)),
                rules.get(0).declarations());
    }

    @Test
    void atRulesAreSkipped() {
        List<CssParser.RuleSet> rules = CssParser.parseStylesheet("""
                            @media paper {
                            }

                            @blah asldfkjasfda;

                            @nested { lkasjfd alkdsjfa sldkfjas ( alksjdasfd ) [ alskdjfalskdf] }

                            @keyframes foo {
                                0% { transform: translateY(0); }
                               50% { opacity:0.8; }
                              100% { }
                            }


                            .foo {
                                color: #112233;
                            }
                            """);
        assertEquals(1, rules.size());
        assertEquals(List.of(new Selector(
                        List.of(new SelectorComponent.ClassName("foo")), null)),
                rules.get(0).selectors());
    }

    @Test
    void multipleSelectorComponents() {
        List<CssParser.RuleSet> rules = CssParser.parseStylesheet(
                ".foo a         .foo-bar2 { color: inherit; }\n"
                + ".foo a.foo-bar .foo-bar2 { color: #112233; }\n");
        assertEquals(2, rules.size());
        assertEquals(List.of(new Selector(List.of(
                        new SelectorComponent.ClassName("foo-bar2"),
                        SelectorComponent.CombDescendant.INSTANCE,
                        new SelectorComponent.ElementName("a"),
                        SelectorComponent.CombDescendant.INSTANCE,
                        new SelectorComponent.ClassName("foo")), null)),
                rules.get(0).selectors());
        assertEquals(List.of(new Selector(List.of(
                        new SelectorComponent.ClassName("foo-bar2"),
                        SelectorComponent.CombDescendant.INSTANCE,
                        new SelectorComponent.ClassName("foo-bar"),
                        new SelectorComponent.ElementName("a"),
                        SelectorComponent.CombDescendant.INSTANCE,
                        new SelectorComponent.ClassName("foo")), null)),
                rules.get(1).selectors());
    }

    @Test
    void commaSeparatedSelectors() {
        List<CssParser.RuleSet> rules = CssParser.parseStylesheet(".foo a, p  { color: #112233; }");
        assertEquals(1, rules.size());
        assertEquals(List.of(
                        new Selector(List.of(
                                new SelectorComponent.ElementName("a"),
                                SelectorComponent.CombDescendant.INSTANCE,
                                new SelectorComponent.ClassName("foo")), null),
                        new Selector(List.of(new SelectorComponent.ElementName("p")), null)),
                rules.get(0).selectors());
    }

    @Test
    void pseudoElements() {
        List<CssParser.RuleSet> rules =
                CssParser.parseStylesheet(".foo a::before, p::after  { color: #112233; }");
        assertEquals(1, rules.size());
        assertEquals(List.of(
                        new Selector(List.of(
                                new SelectorComponent.ElementName("a"),
                                SelectorComponent.CombDescendant.INSTANCE,
                                new SelectorComponent.ClassName("foo")), PseudoElement.BEFORE),
                        new Selector(List.of(new SelectorComponent.ElementName("p")),
                                PseudoElement.AFTER)),
                rules.get(0).selectors());
    }

    @Test
    void content() {
        List<CssParser.RuleSet> rules =
                CssParser.parseStylesheet(".foo a::before, p::after  { content: \"blah*#\"; }");
        assertEquals(1, rules.size());
        assertEquals(List.of(new CssParser.Declaration(
                        new CssParser.Decl.Content("blah*#"), Importance.DEFAULT)),
                rules.get(0).declarations());
    }

    @Test
    void nthChild() {
        Selector all = selector("*");
        assertEquals(new Selector(List.of(new SelectorComponent.NthChild(2, 0, all)), null),
                selector(":nth-child(even)"));
        assertEquals(new Selector(List.of(new SelectorComponent.NthChild(2, 1, all)), null),
                selector(":nth-child(odd)"));
        assertEquals(new Selector(List.of(new SelectorComponent.NthChild(0, 17, all)), null),
                selector(":nth-child(17)"));
        assertEquals(new Selector(List.of(new SelectorComponent.NthChild(17, 0, all)), null),
                selector(":nth-child(17n)"));
        assertEquals(new Selector(List.of(new SelectorComponent.NthChild(10, -1, all)), null),
                selector(":nth-child(10n-1)"));
        assertEquals(new Selector(List.of(new SelectorComponent.NthChild(10, 9, all)), null),
                selector(":nth-child(10n+9)"));
        assertEquals(new Selector(List.of(new SelectorComponent.NthChild(-1, 3, all)), null),
                selector(":nth-child(-n+3)"));
        assertEquals(new Selector(List.of(new SelectorComponent.NthChild(1, 0, all)), null),
                selector(":nth-child(n)"));
        assertEquals(new Selector(List.of(new SelectorComponent.NthChild(1, 0, all)), null),
                selector(":nth-child(+n)"));
        assertEquals(new Selector(List.of(new SelectorComponent.NthChild(-1, 0, all)), null),
                selector(":nth-child(-n)"));
    }

    @Test
    void attributeSelectors() {
        assertEquals(new Selector(List.of(
                        new SelectorComponent.Attr("foo", null, AttrOperator.PRESENT)), null),
                selector("[foo]"));
        assertEquals(new Selector(List.of(
                        new SelectorComponent.Attr("foo", "bar", AttrOperator.EQUAL)), null),
                selector("[foo=bar]"));
        assertEquals(new Selector(List.of(
                        new SelectorComponent.Attr("foo", "some string", AttrOperator.EQUAL)),
                        null),
                selector("[foo='some string']"));
        assertEquals(new Selector(List.of(
                        new SelectorComponent.Attr("foo", "some string", AttrOperator.EQUAL),
                        new SelectorComponent.ClassName("y"),
                        new SelectorComponent.ElementName("x")), null),
                selector("x.y[foo='some string']"));
    }

    @Test
    void hashToken() {
        assertEquals(new CssParser.Decl.Unknown("color"), declaration("color: #"));
        List<CssParser.RuleSet> rules = CssParser.parseStylesheet("p { color: #;}");
        assertEquals(1, rules.size());
        assertEquals(List.of(new CssParser.Declaration(
                        new CssParser.Decl.Unknown("color"), Importance.DEFAULT)),
                rules.get(0).declarations());
        assertEquals(rules, CssParser.parseStylesheet("p { color: #}"));
    }

    @Test
    void specificity() {
        Specificity id = selector("#foo").specificity();
        Specificity classes = selector(".foo .bar .baz").specificity();
        assertTrue(id.compareTo(classes) > 0);
        assertEquals(0, id.compareTo(selector("#bar").specificity()));
        assertTrue(classes.compareTo(selector(".foo").specificity()) > 0);
        assertTrue(selector("p").specificity().compareTo(selector("*").specificity()) > 0);
    }

    @Test
    void colourAttributes() {
        assertEquals(new Colour(0xFF, 0, 0), CssParser.parseColourAttribute("red"));
        assertEquals(new Colour(0x00, 0xAA, 0xBB), CssParser.parseColourAttribute("00aabb"));
        assertEquals(new Colour(0x11, 0x22, 0x33), CssParser.parseColourAttribute("#112233"));
        assertNull(CssParser.parseColourAttribute("nonsense"));
    }

    @Test
    void styleAttribute() {
        assertEquals(List.of(new StyleDecl(new Style.Fg(new Colour(0xFF, 0, 0)),
                        Importance.DEFAULT)),
                CssParser.parseStyleAttribute("color: red"));
        assertEquals(List.of(new StyleDecl(new Style.Disp(Display.NONE), Importance.DEFAULT)),
                CssParser.parseStyleAttribute("display: none"));
        assertEquals(List.of(), CssParser.parseStyleAttribute("nonsense"));
    }
}
