package org.html2text.css;

import java.util.ArrayList;
import java.util.List;

import org.html2text.Colour;
import org.html2text.ComputedStyle;
import org.html2text.HtmlError;
import org.html2text.WhiteSpace;
import org.html2text.css.Css.SelectorComponent;
import org.html2text.util.Text;

/**
 * Parsing for the subset of CSS used in html2text.
 *
 * <p>The parsers are written in the same style as the original's: each one
 * takes the text and a position, and returns the position after the parsed
 * part together with its value, or null if it does not match there.
 */
public final class CssParser {
    private CssParser() {
    }

    /** A successful parse: the position after the parsed part and its value. */
    private record P<T>(int pos, T value) {
    }

    /** A CSS token, as the CSS Syntax Module Level 3 defines the ones used here. */
    public sealed interface Token {
        /** A plain identifier. */
        record Ident(String value) implements Token {
        }

        /** The start of a function call: an identifier followed by "(". */
        record Function(String name) implements Token {
        }

        /** "@ident". */
        record AtKeyword(String name) implements Token {
        }

        /** "#abcd12". */
        record Hash(String value) implements Token {
        }

        /** A quoted string. */
        record Str(String value) implements Token {
        }

        /** A {@code <bad-string-token>}. */
        record BadString(String value) implements Token {
        }

        /** A delim character. */
        record Delim(char c) implements Token {
        }

        /** A number. */
        record Number(String value) implements Token {
        }

        /** A dimension: a number and its unit. */
        record Dimension(String number, String unit) implements Token {
        }

        /** A percentage. */
        record Percentage(String value) implements Token {
        }

        /** "&lt;!--". */
        record Cdo() implements Token {
        }

        /** "--&gt;". */
        record Cdc() implements Token {
        }

        /** ":". */
        record Colon() implements Token {
        }

        /** ";". */
        record Semicolon() implements Token {
        }

        /** ",". */
        record Comma() implements Token {
        }

        /** "[". */
        record OpenSquare() implements Token {
        }

        /** "]". */
        record CloseSquare() implements Token {
        }

        /** "(". */
        record OpenRound() implements Token {
        }

        /** ")". */
        record CloseRound() implements Token {
        }

        /** "{". */
        record OpenBrace() implements Token {
        }

        /** "}". */
        record CloseBrace() implements Token {
        }
    }

    /** A raw, uninterpreted declaration value. */
    private record RawValue(List<Token> tokens, boolean important) {
    }

    /** The height property, as the parser reads it. */
    public record Height(float length, LengthUnit unit) {
    }

    /** A length unit, as the parser reads it. */
    public enum LengthUnit {
        /** Inches. */
        IN,
        /** Centimetres. */
        CM,
        /** Millimetres. */
        MM,
        /** Points. */
        PT,
        /** Picas. */
        PC,
        /** Pixels. */
        PX,
        /** Relative to the font size. */
        EM,
        /** Relative to the x-height. */
        EX
    }

    /** The overflow property, as the parser reads it. */
    public enum Overflow {
        /** overflow: visible */
        VISIBLE,
        /** overflow: hidden */
        HIDDEN,
        /** overflow: scroll */
        SCROLL,
        /** overflow: auto */
        AUTO
    }

    /** A parsed declaration, before it is turned into styles. */
    public sealed interface Decl {
        /** color */
        record Color(Colour value) implements Decl {
        }

        /** background-color */
        record BackgroundColor(Colour value) implements Decl {
        }

        /** height */
        record HeightDecl(Height value) implements Decl {
        }

        /** max-height */
        record MaxHeight(Height value) implements Decl {
        }

        /** overflow */
        record OverflowDecl(Overflow value) implements Decl {
        }

        /** overflow-y */
        record OverflowYDecl(Overflow value) implements Decl {
        }

        /** display */
        record DisplayDecl(ComputedStyle.Display value) implements Decl {
        }

        /** white-space */
        record WhiteSpaceDecl(WhiteSpace value) implements Decl {
        }

        /** content */
        record Content(String text) implements Decl {
        }

        /** A property the library does not use. */
        record Unknown(String name) implements Decl {
        }
    }

    /** A parsed declaration with its importance. */
    public record Declaration(Decl data, boolean important) {
    }

    /** A ruleset: its selectors and its declarations. */
    public record RuleSet(List<Css.Selector> selectors, List<Declaration> declarations) {
    }

    // ---------------------------------------------------------------------------------------------------------------

    /** Match a comment, which starts with "{@code /*}" and ends with "{@code *&#47;}". */
    private static Integer matchComment(String s, int pos) {
        if (!startsWith(s, pos, "/*")) {
            return null;
        }
        int end = s.indexOf("*/", pos + 2);
        if (end < 0) {
            return null;
        }
        return end + 2;
    }

    /** Match one whitespace character or a comment. */
    private static Integer matchWhitespaceItem(String s, int pos) {
        if (pos >= s.length()) {
            return null;
        }
        char c = s.charAt(pos);
        if (c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f') {
            return pos + 1;
        }
        return matchComment(s, pos);
    }

    /** Skip any whitespace and comments. */
    private static int skipWs(String s, int pos) {
        while (true) {
            Integer next = matchWhitespaceItem(s, pos);
            if (next == null) {
                return pos;
            }
            // A comment which is not closed stops the skipping, as take_until does.
            if (next == pos) {
                return pos;
            }
            pos = next;
        }
    }

    private static boolean startsWith(String s, int pos, String tag) {
        return s.startsWith(tag, pos);
    }

    /** The first character of an identifier, without an escape. */
    private static P<Character> nmStartChar(String s, int pos) {
        if (pos >= s.length()) {
            return null;
        }
        char c = s.charAt(pos);
        if (c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
            return new P<>(pos + 1, Character.toLowerCase(c));
        }
        return null;
    }

    /** A later character of an identifier, without an escape. */
    private static P<Character> nmCharChar(String s, int pos) {
        if (pos >= s.length()) {
            return null;
        }
        char c = s.charAt(pos);
        if (c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
                || (c >= '0' && c <= '9') || c == '-') {
            return new P<>(pos + 1, Character.toLowerCase(c));
        }
        return null;
    }

    /** An escaped character in an identifier. */
    private static P<Character> identEscape(String s, int pos) {
        if (!startsWith(s, pos, "\\")) {
            return null;
        }
        int rest = pos + 1;
        if (rest >= s.length()) {
            // EOF: return the replacement character.
            return new P<>(rest, '\uFFFD');
        }
        char c = s.charAt(rest);
        if (isHexDigit(c)) {
            // Up to 6 hex digits.  As the original does, the end is only
            // found when a character which is not part of the escape turns up;
            // if the escape runs to the end of the text, only the first digit
            // is used.
            int start = rest;
            int end = rest + 1;
            int i = rest + 1;
            while (i < s.length()) {
                char next = s.charAt(i);
                if (!(isHexDigit(next) && i - start < 6)) {
                    end = i;
                    break;
                }
                i++;
            }
            int val = Integer.parseInt(s.substring(start, end), 16);
            char out = val <= 0xFFFF && !Character.isSurrogate((char) val)
                    ? (char) val : '\uFFFD';
            if (val > 0x10FFFF) {
                out = '\uFFFD';
            }
            return new P<>(end, out);
        }
        return new P<>(rest + Character.charCount(c), c);
    }

    private static boolean isHexDigit(char c) {
        return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F');
    }

    private static P<Character> nmStart(String s, int pos) {
        P<Character> r = nmStartChar(s, pos);
        if (r == null) {
            r = identEscape(s, pos);
        }
        return r;
    }

    private static P<Character> nmChar(String s, int pos) {
        P<Character> r = nmCharChar(s, pos);
        if (r == null) {
            r = identEscape(s, pos);
        }
        return r;
    }

    /** Parse an identifier, with an optional leading dash. */
    public static P<String> parseIdent(String s, int pos) {
        pos = skipWs(s, pos);
        StringBuilder name = new StringBuilder();
        if (pos < s.length() && s.charAt(pos) == '-') {
            name.append('-');
            pos++;
        }
        P<Character> start = nmStart(s, pos);
        if (start == null) {
            return null;
        }
        name.append(start.value());
        pos = start.pos();
        P<Character> c = nmChar(s, pos);
        while (c != null) {
            name.append(c.value());
            pos = c.pos();
            c = nmChar(s, pos);
        }
        return new P<>(pos, name.toString());
    }

    /** Parse a run of identifier characters, as after a "#". */
    public static P<String> parseIdentString(String s, int pos) {
        pos = skipWs(s, pos);
        StringBuilder name = new StringBuilder();
        P<Character> c = nmChar(s, pos);
        if (c == null) {
            return null;
        }
        while (c != null) {
            name.append(c.value());
            pos = c.pos();
            c = nmChar(s, pos);
        }
        return new P<>(pos, name.toString());
    }

    /** A property name, which is an identifier. */
    private static P<String> parsePropertyName(String s, int pos) {
        return parseIdent(s, pos);
    }

    /** Parse one token. */
    public static P<Token> parseToken(String s, int pos) {
        pos = skipWs(s, pos);
        if (pos >= s.length()) {
            return null;
        }
        char c = s.charAt(pos);
        switch (c) {
            case '"':
            case '\'':
                return parseStringToken(s, pos);
            case '#': {
                P<String> id = parseIdentString(s, pos + 1);
                if (id == null) {
                    return new P<>(pos + 1, (Token) new Token.Delim('#'));
                }
                return new P<>(id.pos(), new Token.Hash(id.value()));
            }
            case ';':
                return new P<>(pos + 1, (Token) new Token.Semicolon());
            case '(':
                return new P<>(pos + 1, (Token) new Token.OpenRound());
            case ')':
                return new P<>(pos + 1, (Token) new Token.CloseRound());
            case '+': {
                P<Token> num = parseNumericToken(s, pos + 1);
                if (num != null) {
                    return num;
                }
                return new P<>(pos + 1, (Token) new Token.Delim('+'));
            }
            case ',':
                return new P<>(pos + 1, (Token) new Token.Comma());
            case '-': {
                P<Token> num = parseNumericToken(s, pos);
                if (num != null) {
                    return num;
                }
                if (startsWith(s, pos, "-->")) {
                    return new P<>(pos + 3, (Token) new Token.Cdc());
                }
                P<Token> id = parseIdentLike(s, pos);
                if (id != null) {
                    return id;
                }
                return new P<>(pos + 1, (Token) new Token.Delim('-'));
            }
            case '.': {
                P<Token> num = parseNumericToken(s, pos);
                if (num != null) {
                    return num;
                }
                return new P<>(pos + 1, (Token) new Token.Delim('.'));
            }
            case ':':
                return new P<>(pos + 1, (Token) new Token.Colon());
            case '<': {
                if (startsWith(s, pos, "<!--")) {
                    return new P<>(pos + 4, (Token) new Token.Cdo());
                }
                return new P<>(pos + 1, (Token) new Token.Delim('<'));
            }
            case '@': {
                P<String> id = parseIdent(s, pos);
                if (id != null) {
                    return new P<>(id.pos(), (Token) new Token.AtKeyword(id.value()));
                }
                return new P<>(pos + 1, (Token) new Token.Delim('@'));
            }
            case '[':
                return new P<>(pos + 1, (Token) new Token.OpenSquare());
            case '\\': {
                P<Token> id = parseIdentLike(s, pos);
                if (id != null) {
                    return id;
                }
                return new P<>(pos + 1, (Token) new Token.Delim('\\'));
            }
            case ']':
                return new P<>(pos + 1, (Token) new Token.CloseSquare());
            case '{':
                return new P<>(pos + 1, (Token) new Token.OpenBrace());
            case '}':
                return new P<>(pos + 1, (Token) new Token.CloseBrace());
            case '!':
                return new P<>(pos + 1, (Token) new Token.Delim('!'));
            default:
                if (isIdentStart(c)) {
                    return parseIdentLike(s, pos);
                }
                if (c >= '0' && c <= '9') {
                    return parseNumericToken(s, pos);
                }
                return new P<>(pos + Character.charCount(c), (Token) new Token.Delim(c));
        }
    }

    private static boolean isIdentStart(char c) {
        return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c >= '\u0081';
    }

    private static P<Token> parseIdentLike(String s, int pos) {
        P<String> ident = parseIdent(s, pos);
        if (ident == null) {
            return null;
        }
        int rest = ident.pos();
        if (startsWith(s, rest, "(")) {
            return new P<>(rest + 1, (Token) new Token.Function(ident.value()));
        }
        return new P<>(rest, (Token) new Token.Ident(ident.value()));
    }

    private static P<Token> parseStringToken(String s, int pos) {
        if (pos >= s.length()) {
            return null;
        }
        char endChar = s.charAt(pos);
        if (endChar != '"' && endChar != '\'') {
            return null;
        }
        StringBuilder out = new StringBuilder();
        int i = pos + 1;
        while (true) {
            if (i >= s.length()) {
                return new P<>(s.length(), (Token) new Token.Str(out.toString()));
            }
            char c = s.charAt(i);
            if (c == endChar) {
                return new P<>(i + 1, (Token) new Token.Str(out.toString()));
            }
            if (c == '\n') {
                return new P<>(i, (Token) new Token.BadString(out.toString()));
            }
            if (c == '\\') {
                if (i + 1 >= s.length()) {
                    // Backslash at end.
                    return new P<>(i + 1, (Token) new Token.Str(out.toString()));
                }
                char next = s.charAt(i + 1);
                if (next != '\n') {
                    out.append(next);
                }
                i += 2;
                continue;
            }
            out.append(c);
            i++;
        }
    }

    /** Parse a quoted string, failing on bad strings. */
    private static P<String> parseQuotedString(String s, int pos) {
        P<Token> tok = parseStringToken(s, pos);
        if (tok == null) {
            return null;
        }
        if (tok.value() instanceof Token.Str str) {
            return new P<>(tok.pos(), str.value());
        }
        return null;
    }

    /** A number: an integer or a decimal, with an optional sign. */
    private static P<Float> parseNumber(String s, int pos) {
        pos = skipWs(s, pos);
        int sign = 1;
        if (pos < s.length() && (s.charAt(pos) == '-' || s.charAt(pos) == '+')) {
            if (s.charAt(pos) == '-') {
                sign = -1;
            }
            pos++;
        }
        P<Float> val = parseInteger(s, pos);
        if (val == null) {
            val = parseDecimal(s, pos);
        }
        if (val == null) {
            return null;
        }
        return new P<>(val.pos(), sign * val.value());
    }

    private static P<Float> parseInteger(String s, int pos) {
        int i = pos;
        while (i < s.length() && s.charAt(i) >= '0' && s.charAt(i) <= '9') {
            i++;
        }
        if (i == pos) {
            return null;
        }
        return new P<>(i, Float.parseFloat(s.substring(pos, i)));
    }

    private static P<Float> parseDecimal(String s, int pos) {
        int i = pos;
        while (i < s.length() && s.charAt(i) >= '0' && s.charAt(i) <= '9') {
            i++;
        }
        if (i >= s.length() || s.charAt(i) != '.') {
            return null;
        }
        i++;
        int digits = i;
        while (i < s.length() && s.charAt(i) >= '0' && s.charAt(i) <= '9') {
            i++;
        }
        if (i == digits) {
            return null;
        }
        return new P<>(i, Float.parseFloat(s.substring(pos, i)));
    }

    /** A number, percentage or dimension token. */
    private static P<Token> parseNumericToken(String s, int pos) {
        // The number's text is the part the number parser matched, which
        // includes any whitespace it skipped.
        int start = pos;
        P<Float> num = parseNumber(s, pos);
        if (num == null) {
            return null;
        }
        String numText = s.substring(start, num.pos());
        int rest = num.pos();
        if (startsWith(s, rest, "%")) {
            return new P<>(rest + 1, (Token) new Token.Percentage(numText));
        }
        P<String> dim = parseIdent(s, rest);
        if (dim != null) {
            return new P<>(dim.pos(), (Token) new Token.Dimension(numText, dim.value()));
        }
        return new P<>(rest, (Token) new Token.Number(numText));
    }

    /** The value of a declaration, up to the end of the statement. */
    private static P<RawValue> parseValue(String s, int pos) {
        List<Token> tokens = new ArrayList<>();
        Integer result = parseToEndOfStatement(s, pos, tokens, false);
        if (result == null) {
            return null;
        }
        boolean important = false;
        int n = tokens.size();
        if (n >= 2 && tokens.get(n - 1) instanceof Token.Ident x && "important".equals(x.value())
                && tokens.get(n - 2) instanceof Token.Delim d && d.c() == '!') {
            tokens.remove(n - 1);
            tokens.remove(n - 2);
            important = true;
        }
        return new P<>(result, new RawValue(tokens, important));
    }

    /**
     * The tokens up to the end of the statement: a semicolon or a closing
     * brace at the top level.  Returns the new position, or null if the
     * brackets are unbalanced.
     */
    private static Integer parseToEndOfStatement(String s, int pos, List<Token> out,
            boolean includeSemicolon) {
        int rest = pos;
        List<Token> stack = new ArrayList<>();
        while (true) {
            P<Token> tok = parseToken(s, rest);
            if (tok == null) {
                return rest;
            }
            Token t = tok.value();
            int remain = tok.pos();
            if (t instanceof Token.OpenRound || t instanceof Token.Function) {
                stack.add(new Token.CloseRound());
            } else if (t instanceof Token.Cdo) {
                stack.add(new Token.Cdc());
            } else if (t instanceof Token.OpenSquare) {
                stack.add(new Token.CloseSquare());
            } else if (t instanceof Token.OpenBrace) {
                stack.add(new Token.CloseBrace());
            } else if (t instanceof Token.Semicolon) {
                if (stack.isEmpty()) {
                    if (includeSemicolon) {
                        if (out != null) {
                            out.add(t);
                        }
                        return remain;
                    }
                    return rest;
                }
            } else if (t instanceof Token.CloseBrace && stack.isEmpty()) {
                // The stack is empty, so don't include the closing brace.
                return rest;
            } else if (t instanceof Token.Cdc || t instanceof Token.CloseSquare
                    || t instanceof Token.CloseRound || t instanceof Token.CloseBrace) {
                if (!stack.isEmpty() && stack.get(stack.size() - 1).equals(t)) {
                    stack.remove(stack.size() - 1);
                    if (t instanceof Token.CloseBrace && stack.isEmpty()) {
                        // The rule lasted until the end of the next block;
                        // eat this closing brace.
                        if (out != null) {
                            out.add(t);
                        }
                        return remain;
                    }
                } else {
                    // Unbalanced brackets.
                    return null;
                }
            }
            if (out != null) {
                out.add(t);
            }
            rest = remain;
        }
    }

    /** The colour of a {@code color} or {@code bgcolor} attribute. */
    public static Colour parseColorAttribute(String text) {
        P<RawValue> value = parseValue(text, 0);
        if (value == null) {
            return null;
        }
        Colour colour = parseColor(value.value().tokens());
        if (colour != null) {
            return colour;
        }
        return parseFaultyColor(text);
    }

    private static int hexPart(String text, int start, int end) {
        // u8::from_str_radix on the slice, if the slice is that long.
        if (end > text.length() || start >= end) {
            return -1;
        }
        String part = text.substring(start, end);
        if (part.isEmpty()) {
            return -1;
        }
        int i = 0;
        if (part.charAt(0) == '+') {
            i = 1;
            if (part.length() == 1) {
                return -1;
            }
        }
        int val = 0;
        for (; i < part.length(); i++) {
            char c = part.charAt(i);
            int digit = Character.digit(c, 16);
            if (digit < 0) {
                return -1;
            }
            val = val * 16 + digit;
            if (val > 255) {
                return -1;
            }
        }
        return val;
    }

    /**
     * Both Firefox and Chromium accept "00aabb" as a bgcolor - I'm not sure
     * this has ever been legal, but regrettably I've had e-mails which were
     * unreadable without doing this.
     */
    private static Colour parseFaultyColor(String text) {
        String trimmed = Text.trim(text);
        int r = hexPart(trimmed, 0, 2);
        int g = hexPart(trimmed, 2, 4);
        int b = hexPart(trimmed, 4, 6);
        if (r < 0 || g < 0 || b < 0) {
            return null;
        }
        return new Colour(r, g, b);
    }

    /** Parse a declaration. */
    public static P<Declaration> parseDeclaration(String s, int pos) {
        P<String> prop = parsePropertyName(s, pos);
        if (prop == null) {
            return null;
        }
        pos = prop.pos();
        pos = skipWs(s, pos);
        if (!startsWith(s, pos, ":")) {
            return null;
        }
        pos = skipWs(s, pos + 1);
        P<RawValue> value = parseValue(s, pos);
        if (value == null) {
            return null;
        }
        RawValue raw = value.value();
        Decl decl = declFor(prop.value(), raw);
        return new P<>(value.pos(),
                new Declaration(decl, raw.important()));
    }

    private static Decl declFor(String prop, RawValue value) {
        switch (prop) {
            case "background-color": {
                Colour colour = parseColor(value.tokens());
                return colour != null ? new Decl.BackgroundColor(colour) : new Decl.Unknown(prop);
            }
            case "background": {
                Colour colour = parseBackgroundColor(value);
                return colour != null ? new Decl.BackgroundColor(colour) : new Decl.Unknown(prop);
            }
            case "color": {
                Colour colour = parseColor(value.tokens());
                return colour != null ? new Decl.Color(colour) : new Decl.Unknown(prop);
            }
            case "height":
            case "max-height": {
                Height height = parseHeight(value);
                if (height == null) {
                    return new Decl.Unknown(prop);
                }
                return prop.equals("height") ? new Decl.HeightDecl(height)
                        : new Decl.MaxHeight(height);
            }
            case "overflow":
            case "overflow-y": {
                Overflow overflow = parseOverflow(value);
                if (overflow == null) {
                    return new Decl.Unknown(prop);
                }
                return prop.equals("overflow") ? new Decl.OverflowDecl(overflow)
                        : new Decl.OverflowYDecl(overflow);
            }
            case "display": {
                return new Decl.DisplayDecl(parseDisplay(value));
            }
            case "white-space": {
                return new Decl.WhiteSpaceDecl(parseWhiteSpace(value));
            }
            case "content": {
                String text = parseContent(value);
                return text != null ? new Decl.Content(text) : new Decl.Unknown(prop);
            }
            default:
                return new Decl.Unknown(prop);
        }
    }

    /** A colour from a list of tokens. */
    public static Colour parseColor(List<Token> tokens) {
        if (tokens.isEmpty()) {
            return null;
        }
        if (tokens.size() == 1 && tokens.get(0) instanceof Token.Ident ident) {
            return switch (ident.value()) {
                case "aqua" -> new Colour(0, 0xff, 0xff);
                case "black" -> new Colour(0, 0, 0);
                case "blue" -> new Colour(0, 0, 0xff);
                case "fuchsia" -> new Colour(0xff, 0, 0xff);
                case "gray" -> new Colour(0x80, 0x80, 0x80);
                case "green" -> new Colour(0, 0x80, 0);
                case "lime" -> new Colour(0, 0xff, 0);
                case "maroon" -> new Colour(0x80, 0, 0);
                case "navy" -> new Colour(0, 0, 0x80);
                case "olive" -> new Colour(0x80, 0x80, 0);
                case "orange" -> new Colour(0xff, 0xa5, 0);
                case "purple" -> new Colour(0x80, 0, 0x80);
                case "red" -> new Colour(0xff, 0, 0);
                case "silver" -> new Colour(0xc0, 0xc0, 0xc0);
                case "teal" -> new Colour(0, 0x80, 0x80);
                case "white" -> new Colour(0xff, 0xff, 0xff);
                case "yellow" -> new Colour(0xff, 0xff, 0);
                default -> null;
            };
        }
        if (tokens.size() >= 2 && tokens.get(0) instanceof Token.Function f
                && tokens.get(tokens.size() - 1) instanceof Token.CloseRound) {
            List<Token> args = tokens.subList(1, tokens.size() - 1);
            if ("rgb".equals(f.name())) {
                if (args.size() == 5 && args.get(0) instanceof Token.Number r
                        && args.get(1) instanceof Token.Comma
                        && args.get(2) instanceof Token.Number g
                        && args.get(3) instanceof Token.Comma
                        && args.get(4) instanceof Token.Number b) {
                    Integer rv = parseByte(r.value());
                    Integer gv = parseByte(g.value());
                    Integer bv = parseByte(b.value());
                    if (rv == null || gv == null || bv == null) {
                        return null;
                    }
                    return new Colour(rv, gv, bv);
                }
                return null;
            }
            return null;
        }
        if (tokens.size() == 1 && tokens.get(0) instanceof Token.Hash hash) {
            String h = hash.value();
            if (h.length() == 3) {
                int v = hexValue(h);
                if (v < 0) {
                    return null;
                }
                return new Colour(((v >> 8) & 0xf) * 0x11, ((v >> 4) & 0xf) * 0x11,
                        (v & 0xf) * 0x11);
            }
            if (h.length() == 6) {
                int v = hexValue(h);
                if (v < 0) {
                    return null;
                }
                return new Colour((v >> 16) & 0xff, (v >> 8) & 0xff, v & 0xff);
            }
            return null;
        }
        return null;
    }

    /** A u8 parsed as decimal, as Rust's {@code str::parse::<u8>()} does it. */
    private static Integer parseByte(String text) {
        int i = 0;
        if (i >= text.length()) {
            return null;
        }
        if (text.charAt(i) == '+') {
            i++;
            if (i >= text.length()) {
                return null;
            }
        }
        int val = 0;
        for (; i < text.length(); i++) {
            char c = text.charAt(i);
            if (c < '0' || c > '9') {
                return null;
            }
            val = val * 10 + (c - '0');
            if (val > 255) {
                return null;
            }
        }
        return val;
    }

    private static int hexValue(String text) {
        if (text.isEmpty()) {
            return -1;
        }
        int val = 0;
        for (int i = 0; i < text.length(); i++) {
            int digit = Character.digit(text.charAt(i), 16);
            if (digit < 0) {
                return -1;
            }
            val = val * 16 + digit;
            if (val > 0xffffff) {
                return -1;
            }
        }
        return val;
    }

    /** Parse a {@code background:} value, extracting only the colour. */
    private static Colour parseBackgroundColor(RawValue value) {
        // Only the part after the last comma is a colour.
        int last = -1;
        for (int i = 0; i < value.tokens().size(); i++) {
            if (value.tokens().get(i) instanceof Token.Comma) {
                last = i;
            }
        }
        List<Token> tokens = value.tokens().subList(last + 1, value.tokens().size());
        return parseColor(tokens);
    }

    private static Height parseHeight(RawValue value) {
        if (value.tokens().size() == 1 && value.tokens().get(0) instanceof Token.Dimension dim) {
            P<Float> num = parseNumber(dim.number(), 0);
            if (num == null) {
                return null;
            }
            LengthUnit unit = switch (dim.unit()) {
                case "in" -> LengthUnit.IN;
                case "cm" -> LengthUnit.CM;
                case "mm" -> LengthUnit.MM;
                case "pt" -> LengthUnit.PT;
                case "pc" -> LengthUnit.PC;
                case "px" -> LengthUnit.PX;
                case "em" -> LengthUnit.EM;
                case "ex" -> LengthUnit.EX;
                default -> null;
            };
            if (unit == null) {
                return null;
            }
            return new Height(num.value(), unit);
        }
        if (value.tokens().size() == 1 && value.tokens().get(0) instanceof Token.Number n) {
            P<Float> num = parseNumber(n.value(), 0);
            if (num == null) {
                return null;
            }
            if (num.value() == 0.0f) {
                return new Height(0.0f, LengthUnit.PX);
            }
            return null;
        }
        return null;
    }

    private static Overflow parseOverflow(RawValue value) {
        for (Token tok : value.tokens()) {
            if (tok instanceof Token.Ident word) {
                switch (word.value()) {
                    case "visible":
                        return Overflow.VISIBLE;
                    case "hidden":
                        return Overflow.HIDDEN;
                    case "scroll":
                        return Overflow.SCROLL;
                    case "auto":
                        return Overflow.AUTO;
                    default:
                }
            }
        }
        return null;
    }

    private static ComputedStyle.Display parseDisplay(RawValue value) {
        for (Token tok : value.tokens()) {
            if (tok instanceof Token.Ident word) {
                if ("none".equals(word.value())) {
                    return ComputedStyle.Display.NONE;
                }
            }
        }
        return ComputedStyle.Display.OTHER;
    }

    private static WhiteSpace parseWhiteSpace(RawValue value) {
        for (Token tok : value.tokens()) {
            if (tok instanceof Token.Ident word) {
                switch (word.value()) {
                    case "normal":
                        return WhiteSpace.NORMAL;
                    case "pre":
                        return WhiteSpace.PRE;
                    case "pre-wrap":
                        return WhiteSpace.PRE_WRAP;
                    default:
                }
            }
        }
        return WhiteSpace.NORMAL;
    }

    /** Parse content: currently only a single string is supported. */
    private static String parseContent(RawValue value) {
        StringBuilder result = new StringBuilder();
        for (Token tok : value.tokens()) {
            if (tok instanceof Token.Str word) {
                result.append(word.value());
            } else {
                return null;
            }
        }
        return result.toString();
    }

    /** The declarations of a ruleset body. */
    public static P<List<Declaration>> parseRules(String s, int pos) {
        List<Declaration> out = new ArrayList<>();
        P<Declaration> first = parseDeclaration(s, pos);
        if (first == null) {
            return new P<>(pos, out);
        }
        out.add(first.value());
        pos = first.pos();
        while (true) {
            int sep = pos;
            if (!startsWith(s, sep, ";")) {
                return new P<>(pos, out);
            }
            sep = skipWs(s, sep + 1);
            P<Declaration> next = parseDeclaration(s, sep);
            if (next == null) {
                return new P<>(pos, out);
            }
            out.add(next.value());
            pos = next.pos();
        }
    }

    /** The styles of a style attribute. */
    public static List<Css.StyleDecl> parseStyleAttribute(String text) {
        P<List<Declaration>> decls = parseRules(text, 0);
        return StyleData.stylesFromProperties(decls.value(), false);
    }

    // ---------------------------------------------------------------------------------------------------------------
    // Selectors

    private static P<SelectorComponent> parseClass(String s, int pos) {
        if (!startsWith(s, pos, ".")) {
            return null;
        }
        P<String> name = parseIdent(s, pos + 1);
        if (name == null) {
            return null;
        }
        return new P<>(name.pos(), new SelectorComponent.Cls(name.value()));
    }

    private static P<SelectorComponent> parseAttr(String s, int pos) {
        if (!startsWith(s, pos, "[")) {
            return null;
        }
        P<String> name = parseIdent(s, pos + 1);
        if (name == null) {
            return null;
        }
        int p = name.pos();
        if (startsWith(s, p, "]")) {
            return new P<>(p + 1, new SelectorComponent.Attr(name.value(), null,
                    Css.AttrOperator.PRESENT));
        }
        if (!startsWith(s, p, "=")) {
            return null;
        }
        p = p + 1;
        P<String> value = parseQuotedString(s, p);
        if (value == null) {
            value = parseIdent(s, p);
        }
        if (value == null) {
            return null;
        }
        if (!startsWith(s, value.pos(), "]")) {
            return null;
        }
        return new P<>(value.pos() + 1, new SelectorComponent.Attr(name.value(), value.value(),
                Css.AttrOperator.EQUAL));
    }

    private static P<SelectorComponent> parseHashComponent(String s, int pos) {
        if (!startsWith(s, pos, "#")) {
            return null;
        }
        P<String> word = parseIdentString(s, pos + 1);
        if (word == null) {
            return null;
        }
        return new P<>(word.pos(), new SelectorComponent.Hash(word.value()));
    }

    /** A sign, which may be absent. */
    private static int[] optSign(String s, int pos) {
        if (pos < s.length() && (s.charAt(pos) == '-' || s.charAt(pos) == '+')) {
            return new int[] { pos + 1, s.charAt(pos) == '-' ? -1 : 1 };
        }
        return new int[] { pos, 1 };
    }

    /** A sign, which must be present. */
    private static int[] sign(String s, int pos) {
        if (pos < s.length() && (s.charAt(pos) == '-' || s.charAt(pos) == '+')) {
            return new int[] { pos + 1, s.charAt(pos) == '-' ? -1 : 1 };
        }
        return null;
    }

    /** A run of digits, as an integer. */
    private static int[] digits(String s, int pos) {
        int i = pos;
        while (i < s.length() && s.charAt(i) >= '0' && s.charAt(i) <= '9') {
            i++;
        }
        if (i == pos) {
            return null;
        }
        return new int[] { i, Text.parseInt32(s.substring(pos, i)) };
    }

    private static P<SelectorComponent> parseNthChildArgs(String s, int pos) {
        if (!startsWith(s, pos, "(")) {
            return null;
        }
        pos = skipWs(s, pos + 1);
        int a;
        int b;
        if (startsWith(s, pos, "even")) {
            a = 2;
            b = 0;
            pos += 4;
        } else if (startsWith(s, pos, "odd")) {
            a = 2;
            b = 1;
            pos += 3;
        } else {
            int[] first = optSign(s, pos);
            int[] num = digits(s, first[0]);
            int afterNum = num == null ? first[0] : num[0];
            if (startsWith(s, afterNum, "n")) {
                // "An", "An + B" or just "n".
                a = (num == null ? 1 : num[1]) * first[1];
                pos = skipWs(s, afterNum + 1);
                int[] bSign = sign(s, pos);
                if (bSign != null) {
                    // There is a sign, so a B is required.
                    int[] bNum = digits(s, bSign[0]);
                    if (bNum == null) {
                        return null;
                    }
                    b = bNum[1] * bSign[1];
                    pos = bNum[0];
                } else {
                    b = 0;
                }
            } else if (num != null) {
                // Just B.
                a = 0;
                b = num[1] * first[1];
                pos = num[0];
            } else {
                return null;
            }
        }
        pos = skipWs(s, pos);
        if (!startsWith(s, pos, ")")) {
            return null;
        }
        pos++;
        Css.Selector sel = new Css.Selector(List.of(new SelectorComponent.Star()));
        return new P<>(pos, new SelectorComponent.NthChild(a, b, sel));
    }

    private static P<SelectorComponent> parsePseudoClass(String s, int pos) {
        if (!startsWith(s, pos, ":")) {
            return null;
        }
        P<String> name = parseIdent(s, pos + 1);
        if (name == null) {
            return null;
        }
        if ("nth-child".equals(name.value())) {
            return parseNthChildArgs(s, name.pos());
        }
        return null;
    }

    /** Some (not zero) whitespace. */
    private static Integer parseWs(String s, int pos) {
        Integer next = matchWhitespaceItem(s, pos);
        if (next == null) {
            return null;
        }
        return skipWs(s, next);
    }

    private static P<SelectorComponent> parseSimpleSelectorComponent(String s, int pos) {
        // A child combinator, with optional whitespace around it.
        int p = skipWs(s, pos);
        if (startsWith(s, p, ">")) {
            return new P<>(skipWs(s, p + 1), new SelectorComponent.CombChild());
        }
        if (startsWith(s, p, "*")) {
            return new P<>(skipWs(s, p + 1), new SelectorComponent.Star());
        }
        Integer ws = parseWs(s, pos);
        if (ws != null) {
            return new P<>(ws, new SelectorComponent.CombDescendant());
        }
        P<SelectorComponent> r = parseClass(s, pos);
        if (r == null) {
            r = parseAttr(s, pos);
        }
        if (r == null) {
            r = parseHashComponent(s, pos);
        }
        if (r == null) {
            P<String> ident = parseIdent(s, pos);
            if (ident != null) {
                return new P<>(ident.pos(), new SelectorComponent.Element(ident.value()));
            }
        }
        if (r == null) {
            r = parsePseudoClass(s, pos);
        }
        return r;
    }

    private static P<List<SelectorComponent>> parseSelectorWithElement(String s, int pos) {
        P<String> ident = parseIdent(s, pos);
        if (ident == null) {
            return null;
        }
        List<SelectorComponent> result = new ArrayList<>();
        result.add(new SelectorComponent.Element(ident.value()));
        pos = ident.pos();
        P<SelectorComponent> extra = parseSimpleSelectorComponent(s, pos);
        while (extra != null) {
            result.add(extra.value());
            pos = extra.pos();
            extra = parseSimpleSelectorComponent(s, pos);
        }
        return new P<>(pos, result);
    }

    private static P<List<SelectorComponent>> parseSelectorWithoutElement(String s, int pos) {
        P<SelectorComponent> first = parseSimpleSelectorComponent(s, pos);
        if (first == null) {
            return null;
        }
        List<SelectorComponent> result = new ArrayList<>();
        result.add(first.value());
        pos = first.pos();
        P<SelectorComponent> next = parseSimpleSelectorComponent(s, pos);
        while (next != null) {
            result.add(next.value());
            pos = next.pos();
            next = parseSimpleSelectorComponent(s, pos);
        }
        return new P<>(pos, result);
    }

    /** A pseudo-element at the end of a selector. */
    public static P<Css.PseudoElement> parsePseudoElement(String s, int pos) {
        if (startsWith(s, pos, "::before")) {
            return new P<>(pos + 8, Css.PseudoElement.BEFORE);
        }
        if (startsWith(s, pos, "::after")) {
            return new P<>(pos + 7, Css.PseudoElement.AFTER);
        }
        return null;
    }

    /** A whole selector. */
    public static P<Css.Selector> parseSelector(String s, int pos) {
        P<List<SelectorComponent>> comps = parseSelectorWithElement(s, pos);
        if (comps == null) {
            comps = parseSelectorWithoutElement(s, pos);
        }
        if (comps == null) {
            return null;
        }
        List<SelectorComponent> components = comps.value();
        pos = comps.pos();
        // Reverse.  Also remove any leading/trailing descendant combinators,
        // as leading/trailing whitespace shouldn't count as a descendant
        // combinator.
        if (!components.isEmpty()
                && components.get(components.size() - 1) instanceof SelectorComponent.CombDescendant) {
            components.remove(components.size() - 1);
        }
        java.util.Collections.reverse(components);
        if (!components.isEmpty()
                && components.get(components.size() - 1) instanceof SelectorComponent.CombDescendant) {
            components.remove(components.size() - 1);
        }
        P<Css.PseudoElement> pseudo = parsePseudoElement(s, pos);
        if (pseudo == null) {
            return new P<>(pos, new Css.Selector(components, null));
        }
        return new P<>(pseudo.pos(), new Css.Selector(components, pseudo.value()));
    }

    private static P<RuleSet> parseRuleset(String s, int pos) {
        pos = skipWs(s, pos);
        List<Css.Selector> selectors = new ArrayList<>();
        P<Css.Selector> first = parseSelector(s, pos);
        if (first != null) {
            selectors.add(first.value());
            pos = first.pos();
            while (true) {
                int sep = pos;
                if (!startsWith(s, sep, ",")) {
                    break;
                }
                sep = skipWs(s, sep + 1);
                P<Css.Selector> next = parseSelector(s, sep);
                if (next == null) {
                    break;
                }
                selectors.add(next.value());
                pos = next.pos();
            }
        }
        int p = skipWs(s, pos);
        if (!startsWith(s, p, "{")) {
            return null;
        }
        p = skipWs(s, p + 1);
        P<List<Declaration>> decls = parseRules(s, p);
        if (decls == null) {
            return null;
        }
        p = decls.pos();
        p = skipWs(s, p);
        if (startsWith(s, p, ";")) {
            p = skipWs(s, p + 1);
        }
        if (!startsWith(s, p, "}")) {
            return null;
        }
        p = skipWs(s, p + 1);
        return new P<>(p, new RuleSet(selectors, decls.value()));
    }

    /** An at-rule, which is parsed and ignored. */
    private static Integer parseAtRule(String s, int pos) {
        int p = skipWs(s, pos);
        if (!startsWith(s, p, "@")) {
            return null;
        }
        p = skipWs(s, p + 1);
        P<String> ident = parseIdent(s, p);
        if (ident == null) {
            return null;
        }
        p = ident.pos();
        Integer end = parseToEndOfStatement(s, p, null, true);
        if (end == null) {
            return null;
        }
        return end;
    }

    /** A statement: a ruleset, or an at-rule which gives none. */
    private static P<RuleSet> parseStatement(String s, int pos) {
        P<RuleSet> ruleset = parseRuleset(s, pos);
        if (ruleset != null) {
            return ruleset;
        }
        Integer at = parseAtRule(s, pos);
        if (at != null) {
            return new P<>(at, null);
        }
        return null;
    }

    /**
     * A whole stylesheet.  Parsing stops at the first statement which does
     * not parse; the rest is ignored, as the original's {@code many0} does.
     */
    public static List<RuleSet> parseStylesheet(String css) {
        List<RuleSet> out = new ArrayList<>();
        int pos = 0;
        while (true) {
            P<RuleSet> statement = parseStatement(css, pos);
            if (statement == null) {
                return out;
            }
            if (statement.value() != null) {
                out.add(statement.value());
            }
            pos = statement.pos();
        }
    }
}
