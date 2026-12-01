// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
//
// A parser for the subset of CSS used by the library: a direct port of the
// original's nom-based parser, including its quirks, producing rule sets,
// declarations and colour values.

package org.html2text.css;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

import org.html2text.Chars;
import org.html2text.Colour;
import org.html2text.Html2TextError;
import org.html2text.RustPanic;
import org.html2text.WhiteSpace;

/** Parsing for the subset of CSS used by the library. */
public final class CssParser {
    private CssParser() {
    }

    /** A parse failure; the original's nom errors carry no useful detail. */
    static final class Fail extends RuntimeException {
        private static final long serialVersionUID = 1L;

        static final Fail INSTANCE = new Fail();

        Fail() {
            super("parse failure", null, false, false);
        }
    }

    /** Fail the current parse. */
    private static void fail() {
        throw Fail.INSTANCE;
    }

    // --- Tokens ------------------------------------------------------------

    /** A CSS token, as the CSS Syntax module defines them. */
    static final class Token {
        enum Kind {
            IDENT, FUNCTION, AT_KEYWORD, HASH, STRING, BAD_STRING, DELIM,
            NUMBER, DIMENSION, PERCENTAGE, CDO, CDC, COLON, SEMICOLON, COMMA,
            OPEN_SQUARE, CLOSE_SQUARE, OPEN_ROUND, CLOSE_ROUND, OPEN_BRACE, CLOSE_BRACE
        }

        final Kind kind;
        final String text;
        final String unit;
        final char delim;

        Token(Kind kind, String text, String unit, char delim) {
            this.kind = kind;
            this.text = text;
            this.unit = unit;
            this.delim = delim;
        }

        static Token simple(Kind kind, String text) {
            return new Token(kind, text, null, '\0');
        }

        static Token delim(char c) {
            return new Token(Kind.DELIM, null, null, c);
        }

        static Token punctuation(Kind kind) {
            return new Token(kind, null, null, '\0');
        }

        static Token dimension(String num, String unit) {
            return new Token(Kind.DIMENSION, num, unit, '\0');
        }
    }

    /** A raw, uninterpreted declaration value. */
    static final class RawValue {
        final List<Token> tokens;
        boolean important;

        RawValue(List<Token> tokens, boolean important) {
            this.tokens = tokens;
            this.important = important;
        }
    }

    /** A parsed declaration. */
    public static final class Declaration {
        /** What was declared. */
        public final Decl data;
        /** Whether it is marked !important. */
        public final Importance important;

        Declaration(Decl data, boolean important) {
            this.data = data;
            this.important = important ? Importance.IMPORTANT : Importance.DEFAULT;
        }
    }

    /** The kinds of declaration the parser recognises. */
    enum DeclKind {
        COLOR, BACKGROUND_COLOR, HEIGHT, MAX_HEIGHT, OVERFLOW, OVERFLOW_Y,
        DISPLAY, WHITE_SPACE, CONTENT, UNKNOWN
    }

    /** A parsed declaration. */
    static final class Decl {
        final DeclKind kind;
        final Colour colour;
        final Height height;
        final Overflow overflow;
        final WhiteSpace whiteSpace;
        final String content;
        final String name;

        Decl(DeclKind kind, Colour colour, Height height, Overflow overflow,
                WhiteSpace whiteSpace, String content, String name) {
            this.kind = kind;
            this.colour = colour;
            this.height = height;
            this.overflow = overflow;
            this.whiteSpace = whiteSpace;
            this.content = content;
            this.name = name;
        }

        static Decl unknown(String name) {
            return new Decl(DeclKind.UNKNOWN, null, null, null, null, null, name);
        }
    }

    /** A CSS height value: a length with a unit. */
    static final class Height {
        final float length;
        final String unit;

        Height(float length, String unit) {
            this.length = length;
            this.unit = unit;
        }
    }

    /** A CSS overflow value. */
    enum Overflow {
        VISIBLE, HIDDEN, SCROLL, AUTO
    }

    /** A parsed rule set: selectors and declarations. */
    static final class RuleSet {
        final List<Selector> selectors;
        final List<Declaration> declarations;

        RuleSet(List<Selector> selectors, List<Declaration> declarations) {
            this.selectors = selectors;
            this.declarations = declarations;
        }
    }

    // --- Cursor -----------------------------------------------------------

    /** A parse cursor over a string. */
    private static final class Cursor {
        final String s;
        int pos;

        Cursor(String s, int pos) {
            this.s = s;
            this.pos = pos;
        }

        boolean atEnd() {
            return pos >= s.length();
        }

        char peek() {
            return s.charAt(pos);
        }
    }

    /** A cursor at the start of the given text. */
    private static Cursor at(String s) {
        return new Cursor(s, 0);
    }

    /** Skip whitespace and comments, of which there may be none. */
    private static void skipOptionalWhitespace(Cursor c) {
        while (true) {
            if (c.atEnd()) {
                return;
            }
            char ch = c.peek();
            if (ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' || ch == '\u000c') {
                c.pos++;
                continue;
            }
            if (ch == '/' && c.pos + 1 < c.s.length() && c.s.charAt(c.pos + 1) == '*') {
                int end = c.s.indexOf("*/", c.pos + 2);
                if (end < 0) {
                    return;
                }
                c.pos = end + 2;
                continue;
            }
            return;
        }
    }

    /** Match a literal, or fail. */
    private static void tag(Cursor c, String tag) {
        if (!c.s.regionMatches(c.pos, tag, 0, tag.length())) {
            fail();
        }
        c.pos += tag.length();
    }

    /** Whether a literal matches at the cursor. */
    private static boolean peekTag(Cursor c, String tag) {
        return c.s.regionMatches(c.pos, tag, 0, tag.length());
    }

    private static boolean isDigit(char c) {
        return c >= '0' && c <= '9';
    }

    /** Match at least one ASCII digit, returning the matched digits. */
    private static String digit1(Cursor c) {
        int start = c.pos;
        while (!c.atEnd() && isDigit(c.peek())) {
            c.pos++;
        }
        if (c.pos == start) {
            fail();
        }
        return c.s.substring(start, c.pos);
    }

    /** Match zero or more ASCII digits, returning the matched digits. */
    private static String digit0(Cursor c) {
        int start = c.pos;
        while (!c.atEnd() && isDigit(c.peek())) {
            c.pos++;
        }
        return c.s.substring(start, c.pos);
    }

    // --- Identifiers ------------------------------------------------------

    private static boolean isIdentStart(char c) {
        return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c >= '\u0081';
    }

    private static boolean isNmstartChar(char c) {
        return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z');
    }

    private static boolean isNmcharChar(char c) {
        return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || isDigit(c)
                || c == '-';
    }

    private static boolean isHexDigit(char c) {
        return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F');
    }

    private static char nmstartChar(Cursor c) {
        if (c.atEnd() || !isNmstartChar(c.peek())) {
            fail();
        }
        char ch = c.peek();
        c.pos++;
        return Character.toLowerCase(ch);
    }

    private static char nmcharChar(Cursor c) {
        if (c.atEnd() || !isNmcharChar(c.peek())) {
            fail();
        }
        char ch = c.peek();
        c.pos++;
        return Character.toLowerCase(ch);
    }

    /**
     * An escape: a backslash followed by up to six hex digits, or by any other
     * character. If the hex digits run to the end of input, only the first
     * digit is consumed, as the original's loop does.
     */
    private static char identEscape(Cursor c) {
        if (c.atEnd() || c.peek() != '\\') {
            fail();
        }
        c.pos++;
        if (c.atEnd()) {
            return '\ufffd';
        }
        char ch = c.peek();
        if (!isHexDigit(ch)) {
            c.pos++;
            return ch;
        }
        int start = c.pos;
        int end = start + 1;
        c.pos++;
        int seen = 1;
        while (!c.atEnd() && isHexDigit(c.peek()) && seen < 6) {
            c.pos++;
            seen++;
            end = c.pos;
        }
        if (c.atEnd()) {
            // The original's loop ends without updating its end index when
            // every remaining character is a hex digit.
            end = start + 1;
            c.pos = end;
        }
        long val;
        try {
            val = Long.parseLong(c.s.substring(start, end), 16);
        } catch (NumberFormatException e) {
            throw new AssertionError(e);
        }
        if (val > Character.MAX_CODE_POINT) {
            return '\ufffd';
        }
        return (char) val;
    }

    private static char nmstart(Cursor c) {
        if (!c.atEnd() && isNmstartChar(c.peek())) {
            return nmstartChar(c);
        }
        return identEscape(c);
    }

    private static char nmchar(Cursor c) {
        if (!c.atEnd() && isNmcharChar(c.peek())) {
            return nmcharChar(c);
        }
        return identEscape(c);
    }

    /** An identifier, with an optional leading dash. */
    static String parseIdent(Cursor c) {
        skipOptionalWhitespace(c);
        StringBuilder name = new StringBuilder();
        if (peekTag(c, "-")) {
            c.pos++;
            name.append('-');
        }
        name.append(nmstart(c));
        return appendNmchars(c, name).toString();
    }

    /** An identifier string, as after a {@code #} in a value or selector. */
    private static String parseIdentString(Cursor c) {
        skipOptionalWhitespace(c);
        StringBuilder name = new StringBuilder();
        name.append(nmchar(c));
        return appendNmchars(c, name).toString();
    }

    private static StringBuilder appendNmchars(Cursor c, StringBuilder name) {
        while (true) {
            int save = c.pos;
            try {
                name.append(nmchar(c));
            } catch (Fail e) {
                c.pos = save;
                return name;
            }
        }
    }

    // --- Numbers ----------------------------------------------------------

    private static float parseFloat(String digits) {
        try {
            return Float.parseFloat(digits);
        } catch (NumberFormatException e) {
            return Float.POSITIVE_INFINITY;
        }
    }

    /** An integer: at least one digit, as a float. */
    private static float parseInteger(Cursor c) {
        return parseFloat(digit1(c));
    }

    /** A decimal: digits, a dot and at least one digit, as a float. */
    private static float parseDecimal(Cursor c) {
        int start = c.pos;
        digit0(c);
        if (c.atEnd() || c.peek() != '.') {
            fail();
        }
        c.pos++;
        digit1(c);
        return parseFloat(c.s.substring(start, c.pos));
    }

    /**
     * A number: an optional sign followed by an integer, or (if no integer
     * starts here) a decimal. As in the original's alternation, the integer
     * matches first, leaving any fraction for the next token.
     */
    private static float parseNumber(Cursor c) {
        skipOptionalWhitespace(c);
        boolean negative = false;
        if (peekTag(c, "-")) {
            c.pos++;
            negative = true;
        } else if (peekTag(c, "+")) {
            c.pos++;
        }
        float val;
        if (!c.atEnd() && isDigit(c.peek())) {
            val = parseInteger(c);
        } else {
            val = parseDecimal(c);
        }
        return negative ? -val : val;
    }

    /** A numeric token: a number, percentage or dimension. */
    private static Token parseNumericToken(Cursor c) {
        int start = c.pos;
        parseNumber(c);
        String num = c.s.substring(start, c.pos);
        if (peekTag(c, "%")) {
            c.pos++;
            return Token.simple(Token.Kind.PERCENTAGE, num);
        }
        int save = c.pos;
        try {
            String dim = parseIdent(c);
            return Token.dimension(num, dim);
        } catch (Fail e) {
            c.pos = save;
            return Token.simple(Token.Kind.NUMBER, num);
        }
    }

    // --- Tokens -----------------------------------------------------------

    /** An identifier-like token: an identifier, or a function name before a {@code (}. */
    private static Token parseIdentLike(Cursor c) {
        String ident = parseIdent(c);
        if (peekTag(c, "(")) {
            c.pos++;
            return Token.simple(Token.Kind.FUNCTION, ident);
        }
        return Token.simple(Token.Kind.IDENT, ident);
    }

    /**
     * A quoted string, with the cursor on the opening quote. A newline ends
     * the token as a bad string, leaving the newline unconsumed.
     */
    private static Token parseStringToken(Cursor c) {
        char endChar = c.peek();
        if (endChar != '"' && endChar != '\'') {
            fail();
        }
        c.pos++;
        StringBuilder s = new StringBuilder();
        while (true) {
            if (c.atEnd()) {
                return Token.simple(Token.Kind.STRING, s.toString());
            }
            char ch = c.peek();
            if (ch == endChar) {
                c.pos++;
                return Token.simple(Token.Kind.STRING, s.toString());
            }
            if (ch == '\n') {
                return Token.simple(Token.Kind.BAD_STRING, s.toString());
            }
            c.pos++;
            if (ch == '\\') {
                if (c.atEnd()) {
                    return Token.simple(Token.Kind.STRING, s.toString());
                }
                char next = c.peek();
                c.pos++;
                if (next != '\n') {
                    s.append(next);
                }
                continue;
            }
            s.append(ch);
        }
    }

    /** A quoted string, which must not be a bad string. */
    private static String parseQuotedString(Cursor c) {
        Token tok = parseStringToken(c);
        if (tok.kind != Token.Kind.STRING) {
            fail();
        }
        return tok.text;
    }

    /** One token. */
    private static Token parseToken(Cursor c) {
        skipOptionalWhitespace(c);
        if (c.atEnd()) {
            fail();
        }
        char ch = c.peek();
        switch (ch) {
            case '"':
            case '\'':
                return parseStringToken(c);
            case '#':
                c.pos++;
                if (c.atEnd()) {
                    return Token.delim('#');
                }
                int hashSave = c.pos;
                try {
                    return Token.simple(Token.Kind.HASH, parseIdentString(c));
                } catch (Fail e) {
                    c.pos = hashSave;
                    return Token.delim('#');
                }
            case ';':
                c.pos++;
                return Token.punctuation(Token.Kind.SEMICOLON);
            case '(':
                c.pos++;
                return Token.punctuation(Token.Kind.OPEN_ROUND);
            case ')':
                c.pos++;
                return Token.punctuation(Token.Kind.CLOSE_ROUND);
            case '+':
                c.pos++;
                if (c.atEnd()) {
                    return Token.delim('+');
                }
                int plusSave = c.pos;
                try {
                    return parseNumericToken(c);
                } catch (Fail e) {
                    c.pos = plusSave;
                    return Token.delim('+');
                }
            case ',':
                c.pos++;
                return Token.punctuation(Token.Kind.COMMA);
            case '-':
                int dashSave = c.pos;
                try {
                    return parseNumericToken(c);
                } catch (Fail e) {
                    c.pos = dashSave;
                }
                if (peekTag(c, "-->")) {
                    c.pos += 3;
                    return Token.punctuation(Token.Kind.CDC);
                }
                try {
                    return parseIdentLike(c);
                } catch (Fail e) {
                    c.pos = dashSave + 1;
                    return Token.delim('-');
                }
            case '.':
                int dotSave = c.pos;
                try {
                    return parseNumericToken(c);
                } catch (Fail e) {
                    c.pos = dotSave + 1;
                    return Token.delim('.');
                }
            case ':':
                c.pos++;
                return Token.punctuation(Token.Kind.COLON);
            case '<':
                if (peekTag(c, "<!--")) {
                    c.pos += 4;
                    return Token.punctuation(Token.Kind.CDO);
                }
                c.pos++;
                return Token.delim('<');
            case '@':
                int atSave = c.pos;
                try {
                    String ident = parseIdent(c);
                    return Token.simple(Token.Kind.AT_KEYWORD, ident);
                } catch (Fail e) {
                    c.pos = atSave + 1;
                    return Token.delim('@');
                }
            case '[':
                c.pos++;
                return Token.punctuation(Token.Kind.OPEN_SQUARE);
            case ']':
                c.pos++;
                return Token.punctuation(Token.Kind.CLOSE_SQUARE);
            case '{':
                c.pos++;
                return Token.punctuation(Token.Kind.OPEN_BRACE);
            case '}':
                c.pos++;
                return Token.punctuation(Token.Kind.CLOSE_BRACE);
            case '\\':
                int escSave = c.pos;
                try {
                    return parseIdentLike(c);
                } catch (Fail e) {
                    c.pos = escSave + 1;
                    return Token.delim('\\');
                }
            case '!':
                c.pos++;
                return Token.delim('!');
            default:
                if (isIdentStart(ch)) {
                    return parseIdentLike(c);
                }
                if (isDigit(ch)) {
                    return parseNumericToken(c);
                }
                c.pos++;
                return Token.delim(ch);
        }
    }

    /**
     * Parse the tokens of a statement. A token which fails to parse ends the
     * statement without being consumed; so does a semicolon, or an unmatched
     * closing brace.
     */
    private static void parseToEndOfStatement(Cursor c, List<Token> outTokens,
            boolean includeSemicolon) {
        List<Token.Kind> braStack = new ArrayList<>();
        while (true) {
            int rest = c.pos;
            Token tok;
            try {
                tok = parseToken(c);
            } catch (Fail e) {
                c.pos = rest;
                return;
            }
            switch (tok.kind) {
                case FUNCTION:
                case OPEN_ROUND:
                    braStack.add(Token.Kind.CLOSE_ROUND);
                    break;
                case CDO:
                    braStack.add(Token.Kind.CDC);
                    break;
                case OPEN_SQUARE:
                    braStack.add(Token.Kind.CLOSE_SQUARE);
                    break;
                case OPEN_BRACE:
                    braStack.add(Token.Kind.CLOSE_BRACE);
                    break;
                case SEMICOLON:
                    if (braStack.isEmpty()) {
                        if (includeSemicolon) {
                            outTokens.add(tok);
                            return;
                        }
                        c.pos = rest;
                        return;
                    }
                    break;
                case CLOSE_BRACE:
                    if (braStack.isEmpty()) {
                        c.pos = rest;
                        return;
                    }
                    // fall through to the closing bracket handling
                case CDC:
                case CLOSE_SQUARE:
                case CLOSE_ROUND:
                    if (!braStack.isEmpty() && braStack.get(braStack.size() - 1) == tok.kind) {
                        braStack.remove(braStack.size() - 1);
                        if (tok.kind == Token.Kind.CLOSE_BRACE && braStack.isEmpty()) {
                            outTokens.add(tok);
                            return;
                        }
                    } else {
                        // Unbalanced brackets.
                        c.pos = rest;
                        fail();
                    }
                    break;
                default:
                    break;
            }
            outTokens.add(tok);
        }
    }

    /** A declaration value: its tokens, and whether it ends !important. */
    static RawValue parseValue(Cursor c) {
        List<Token> tokens = new ArrayList<>();
        parseToEndOfStatement(c, tokens, false);
        boolean important = false;
        if (tokens.size() >= 2) {
            Token last = tokens.get(tokens.size() - 1);
            Token before = tokens.get(tokens.size() - 2);
            if (before.kind == Token.Kind.DELIM && before.delim == '!'
                    && last.kind == Token.Kind.IDENT && last.text.equals("important")) {
                tokens.remove(tokens.size() - 1);
                tokens.remove(tokens.size() - 1);
                important = true;
            }
        }
        return new RawValue(tokens, important);
    }

    // --- Values -----------------------------------------------------------

    /** Parse an unsigned byte, as Rust's {@code u8::from_str} does. */
    private static Integer parseU8(String text) {
        String s = text;
        if (s.isEmpty()) {
            return null;
        }
        if (s.charAt(0) == '+') {
            s = s.substring(1);
        } else if (s.charAt(0) == '-') {
            return null;
        }
        if (s.isEmpty()) {
            return null;
        }
        long val = 0;
        for (int i = 0; i < s.length(); i++) {
            char ch = s.charAt(i);
            if (!isDigit(ch)) {
                return null;
            }
            val = val * 10 + (ch - '0');
            if (val > 255) {
                return null;
            }
        }
        return (int) val;
    }

    /** Parse an unsigned 32-bit hex value, as Rust's {@code u32::from_str_radix} does. */
    private static Integer parseU32Hex(String text) {
        String s = text;
        if (s.isEmpty()) {
            return null;
        }
        if (s.charAt(0) == '+') {
            s = s.substring(1);
        } else if (s.charAt(0) == '-') {
            return null;
        }
        if (s.isEmpty()) {
            return null;
        }
        long val = 0;
        for (int i = 0; i < s.length(); i++) {
            char ch = s.charAt(i);
            int d;
            if (isDigit(ch)) {
                d = ch - '0';
            } else if (ch >= 'a' && ch <= 'f') {
                d = ch - 'a' + 10;
            } else if (ch >= 'A' && ch <= 'F') {
                d = ch - 'A' + 10;
            } else {
                return null;
            }
            val = val * 16 + d;
            if (val > 0xFFFFFFFFL) {
                return null;
            }
        }
        return (int) val;
    }

    /** A colour from a list of value tokens. */
    static Colour parseColor(List<Token> tokens) {
        if (tokens.isEmpty()) {
            fail();
        }
        if (tokens.size() == 1 && tokens.get(0).kind == Token.Kind.IDENT) {
            switch (tokens.get(0).text) {
                case "aqua":
                    return new Colour(0, 0xff, 0xff);
                case "black":
                    return new Colour(0, 0, 0);
                case "blue":
                    return new Colour(0, 0, 0xff);
                case "fuchsia":
                    return new Colour(0xff, 0, 0xff);
                case "gray":
                    return new Colour(0x80, 0x80, 0x80);
                case "green":
                    return new Colour(0, 0x80, 0);
                case "lime":
                    return new Colour(0, 0xff, 0);
                case "maroon":
                    return new Colour(0x80, 0, 0);
                case "navy":
                    return new Colour(0, 0, 0x80);
                case "olive":
                    return new Colour(0x80, 0x80, 0);
                case "orange":
                    return new Colour(0xff, 0xa5, 0);
                case "purple":
                    return new Colour(0x80, 0, 0x80);
                case "red":
                    return new Colour(0xff, 0, 0);
                case "silver":
                    return new Colour(0xc0, 0xc0, 0xc0);
                case "teal":
                    return new Colour(0, 0x80, 0x80);
                case "white":
                    return new Colour(0xff, 0xff, 0xff);
                case "yellow":
                    return new Colour(0xff, 0xff, 0);
                default:
                    fail();
            }
        }
        if (tokens.size() >= 2 && tokens.get(0).kind == Token.Kind.FUNCTION
                && tokens.get(tokens.size() - 1).kind == Token.Kind.CLOSE_ROUND) {
            if (tokens.get(0).text.equals("rgb") && tokens.size() == 6
                    && tokens.get(1).kind == Token.Kind.NUMBER
                    && tokens.get(2).kind == Token.Kind.COMMA
                    && tokens.get(3).kind == Token.Kind.NUMBER
                    && tokens.get(4).kind == Token.Kind.COMMA
                    && tokens.get(5).kind == Token.Kind.NUMBER) {
                Integer r = parseU8(tokens.get(1).text);
                Integer g = parseU8(tokens.get(3).text);
                Integer b = parseU8(tokens.get(5).text);
                if (r == null || g == null || b == null) {
                    fail();
                }
                return new Colour(r, g, b);
            }
            fail();
        }
        if (tokens.size() == 1 && tokens.get(0).kind == Token.Kind.HASH) {
            String s = tokens.get(0).text;
            if (s.length() == 3) {
                Integer v = parseU32Hex(s);
                if (v == null) {
                    fail();
                }
                int r = ((v >> 8) & 0xf) * 0x11;
                int g = ((v >> 4) & 0xf) * 0x11;
                int b = (v & 0xf) * 0x11;
                return new Colour(r, g, b);
            }
            if (s.length() == 6) {
                Integer v = parseU32Hex(s);
                if (v == null) {
                    fail();
                }
                return new Colour((v >> 16) & 0xff, (v >> 8) & 0xff, v & 0xff);
            }
            fail();
        }
        fail();
        return null;
    }

    /** The colour of a background shorthand: its last comma-separated part. */
    private static Colour parseBackgroundColor(RawValue value) {
        int start = 0;
        for (int i = 0; i < value.tokens.size(); i++) {
            if (value.tokens.get(i).kind == Token.Kind.COMMA) {
                start = i + 1;
            }
        }
        try {
            return parseColor(value.tokens.subList(start, value.tokens.size()));
        } catch (Fail e) {
            return null;
        }
    }

    /** A height value: a length with a known unit, or a zero number. */
    private static Height parseHeight(RawValue value) {
        if (value.tokens.size() == 1 && value.tokens.get(0).kind == Token.Kind.DIMENSION) {
            Token tok = value.tokens.get(0);
            float num;
            try {
                num = parseNumber(at(tok.text));
            } catch (Fail e) {
                throw e;
            }
            switch (tok.unit) {
                case "in":
                case "cm":
                case "mm":
                case "pt":
                case "pc":
                case "px":
                case "em":
                case "ex":
                    return new Height(num, tok.unit);
                default:
                    fail();
            }
        }
        if (value.tokens.size() == 1 && value.tokens.get(0).kind == Token.Kind.NUMBER) {
            float num;
            try {
                num = parseNumber(at(value.tokens.get(0).text));
            } catch (Fail e) {
                throw e;
            }
            if (num == 0.0f) {
                return new Height(0.0f, "px");
            }
            fail();
        }
        fail();
        return null;
    }

    /** An overflow value: the first recognised keyword. */
    private static Overflow parseOverflow(RawValue value) {
        for (Token tok : value.tokens) {
            if (tok.kind == Token.Kind.IDENT) {
                switch (tok.text) {
                    case "visible":
                        return Overflow.VISIBLE;
                    case "hidden":
                        return Overflow.HIDDEN;
                    case "scroll":
                        return Overflow.SCROLL;
                    case "auto":
                        return Overflow.AUTO;
                    default:
                        break;
                }
            }
        }
        fail();
        return null;
    }

    /** Whether a display value contains the keyword none. */
    private static boolean parseDisplayNone(RawValue value) {
        for (Token tok : value.tokens) {
            if (tok.kind == Token.Kind.IDENT && tok.text.equals("none")) {
                return true;
            }
        }
        return false;
    }

    /** A white-space value, defaulting to normal. */
    private static WhiteSpace parseWhiteSpace(RawValue value) {
        for (Token tok : value.tokens) {
            if (tok.kind == Token.Kind.IDENT) {
                switch (tok.text) {
                    case "normal":
                        return WhiteSpace.NORMAL;
                    case "pre":
                        return WhiteSpace.PRE;
                    case "pre-wrap":
                        return WhiteSpace.PRE_WRAP;
                    default:
                        break;
                }
            }
        }
        return WhiteSpace.NORMAL;
    }

    /** A content value: a concatenation of quoted strings. */
    private static String parseContent(RawValue value) {
        StringBuilder result = new StringBuilder();
        for (Token tok : value.tokens) {
            if (tok.kind != Token.Kind.STRING) {
                fail();
            }
            result.append(tok.text);
        }
        return result.toString();
    }

    /** One declaration: a property name, a colon and a value. */
    static Declaration parseDeclaration(Cursor c) {
        String prop = parseIdent(c);
        skipOptionalWhitespace(c);
        tag(c, ":");
        skipOptionalWhitespace(c);
        RawValue value = parseValue(c);

        Decl decl;
        switch (prop) {
            case "background-color": {
                Colour colour = tryColor(value);
                decl = colour != null
                        ? new Decl(DeclKind.BACKGROUND_COLOR, colour, null, null, null, null, prop)
                        : Decl.unknown(prop);
                break;
            }
            case "background": {
                Colour colour = null;
                try {
                    colour = parseBackgroundColor(value);
                } catch (Fail e) {
                    colour = null;
                }
                decl = colour != null
                        ? new Decl(DeclKind.BACKGROUND_COLOR, colour, null, null, null, null, prop)
                        : Decl.unknown(prop);
                break;
            }
            case "color": {
                Colour colour = tryColor(value);
                decl = colour != null
                        ? new Decl(DeclKind.COLOR, colour, null, null, null, null, prop)
                        : Decl.unknown(prop);
                break;
            }
            case "height":
            case "max-height": {
                Height height = null;
                try {
                    height = parseHeight(value);
                } catch (Fail e) {
                    height = null;
                }
                decl = height != null
                        ? new Decl(prop.equals("height") ? DeclKind.HEIGHT : DeclKind.MAX_HEIGHT,
                                null, height, null, null, null, prop)
                        : Decl.unknown(prop);
                break;
            }
            case "overflow":
            case "overflow-y": {
                Overflow overflow = null;
                try {
                    overflow = parseOverflow(value);
                } catch (Fail e) {
                    overflow = null;
                }
                decl = overflow != null
                        ? new Decl(prop.equals("overflow") ? DeclKind.OVERFLOW : DeclKind.OVERFLOW_Y,
                                null, null, overflow, null, null, prop)
                        : Decl.unknown(prop);
                break;
            }
            case "display": {
                boolean none = parseDisplayNone(value);
                decl = new Decl(none ? DeclKind.DISPLAY : DeclKind.UNKNOWN, null, null, null,
                        null, null, prop);
                break;
            }
            case "white-space":
                decl = new Decl(DeclKind.WHITE_SPACE, null, null, null, parseWhiteSpace(value),
                        null, prop);
                break;
            case "content": {
                String content = null;
                try {
                    content = parseContent(value);
                } catch (Fail e) {
                    content = null;
                }
                decl = content != null
                        ? new Decl(DeclKind.CONTENT, null, null, null, null, content, prop)
                        : Decl.unknown(prop);
                break;
            }
            default:
                decl = Decl.unknown(prop);
        }
        return new Declaration(decl, value.important);
    }

    /** A colour value, or null if the tokens are not one. */
    private static Colour tryColor(RawValue value) {
        try {
            return parseColor(value.tokens);
        } catch (Fail e) {
            return null;
        }
    }

    // --- Declarations and rules -------------------------------------------

    /** Declarations separated by semicolons. */
    static List<Declaration> parseRules(Cursor c) {
        List<Declaration> result = new ArrayList<>();
        int save = c.pos;
        try {
            result.add(parseDeclaration(c));
        } catch (Fail e) {
            c.pos = save;
            return result;
        }
        while (true) {
            int sepStart = c.pos;
            try {
                tag(c, ";");
                skipOptionalWhitespace(c);
            } catch (Fail e) {
                c.pos = sepStart;
                return result;
            }
            try {
                result.add(parseDeclaration(c));
            } catch (Fail e) {
                // The separator matched but the element did not: as
                // separated_list0, leave the separator unconsumed.
                c.pos = sepStart;
                return result;
            }
        }
    }

    // --- Selectors --------------------------------------------------------

    /** A class selector. */
    private static SelectorComponent parseClass(Cursor c) {
        tag(c, ".");
        return SelectorComponent.ofClass(parseIdent(c));
    }

    /** An attribute selector. */
    private static SelectorComponent parseAttr(Cursor c) {
        tag(c, "[");
        String name = parseIdent(c);
        if (peekTag(c, "]")) {
            c.pos++;
            return SelectorComponent.ofAttr(name, null, AttrOperator.PRESENT);
        }
        if (peekTag(c, "=")) {
            c.pos++;
            String value;
            int save = c.pos;
            try {
                value = parseQuotedString(c);
            } catch (Fail e) {
                c.pos = save;
                value = parseIdent(c);
            }
            tag(c, "]");
            return SelectorComponent.ofAttr(name, value, AttrOperator.EQUAL);
        }
        fail();
        return null;
    }

    /** An optional sign character, defaulting to plus. */
    private static int optSign(Cursor c) {
        if (peekTag(c, "-")) {
            c.pos++;
            return -1;
        }
        if (peekTag(c, "+")) {
            c.pos++;
            return 1;
        }
        return 1;
    }

    /** A required sign character. */
    private static int sign(Cursor c) {
        if (peekTag(c, "-")) {
            c.pos++;
            return -1;
        }
        if (peekTag(c, "+")) {
            c.pos++;
            return 1;
        }
        fail();
        return 0;
    }

    /** Parse an i32 as Rust does, panicking on overflow. */
    private static int parseI32(String digits) {
        try {
            return Integer.parseInt(digits);
        } catch (NumberFormatException e) {
            // The digits are always non-negative here, as the sign is handled
            // separately, so only a positive overflow is possible.
            throw RustPanic.of("called `Result::unwrap()` on an `Err` value: "
                    + "ParseIntError { kind: PosOverflow }");
        }
    }

    /** The arguments of an :nth-child() selector. */
    private static SelectorComponent parseNthChildArgs(Cursor c) {
        tag(c, "(");
        skipOptionalWhitespace(c);
        int a;
        int b;
        if (peekTag(c, "even")) {
            c.pos += 4;
            a = 2;
            b = 0;
        } else if (peekTag(c, "odd")) {
            c.pos += 3;
            a = 2;
            b = 1;
        } else {
            int save = c.pos;
            try {
                // Both a and b: [sign][digits]n [sign] digits
                int aSign = optSign(c);
                String aDigits = c.atEnd() || !isDigit(c.peek()) ? null : digit1(c);
                tag(c, "n");
                skipOptionalWhitespace(c);
                int bSign = sign(c);
                String bDigits = digit1(c);
                a = parseI32(aDigits == null ? "1" : aDigits) * aSign;
                b = parseI32(bDigits) * bSign;
            } catch (Fail e) {
                c.pos = save;
                try {
                    // Just a: [sign][digits]n
                    int aSign = optSign(c);
                    String aDigits = c.atEnd() || !isDigit(c.peek()) ? null : digit1(c);
                    tag(c, "n");
                    a = parseI32(aDigits == null ? "1" : aDigits) * aSign;
                    b = 0;
                } catch (Fail e2) {
                    c.pos = save;
                    // Just b: [sign] digits
                    int bSign = optSign(c);
                    String bDigits = digit1(c);
                    a = 0;
                    b = parseI32(bDigits) * bSign;
                }
            }
        }
        skipOptionalWhitespace(c);
        tag(c, ")");
        List<SelectorComponent> comps = new ArrayList<>();
        comps.add(SelectorComponent.star());
        return SelectorComponent.nthChild(a, b, new Selector(comps, null));
    }

    /** A pseudo-class, of which only nth-child is supported. */
    private static SelectorComponent parsePseudoClass(Cursor c) {
        int save = c.pos;
        tag(c, ":");
        String name = parseIdent(c);
        if (name.equals("nth-child")) {
            return parseNthChildArgs(c);
        }
        c.pos = save;
        fail();
        return null;
    }

    /** An id selector. */
    private static SelectorComponent parseHash(Cursor c) {
        tag(c, "#");
        return SelectorComponent.ofHash(parseIdentString(c));
    }

    /** Some (not zero) whitespace or comments, as the descendant combinator. */
    private static void parseWs(Cursor c) {
        int seen = 0;
        while (true) {
            if (c.atEnd()) {
                if (seen == 0) {
                    fail();
                }
                return;
            }
            char ch = c.peek();
            if (ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' || ch == '\u000c') {
                c.pos++;
                seen++;
                continue;
            }
            if (ch == '/' && c.pos + 1 < c.s.length() && c.s.charAt(c.pos + 1) == '*') {
                int end = c.s.indexOf("*/", c.pos + 2);
                if (end < 0) {
                    if (seen == 0) {
                        fail();
                    }
                    return;
                }
                c.pos = end + 2;
                seen++;
                continue;
            }
            if (seen == 0) {
                fail();
            }
            return;
        }
    }

    /** One simple selector component, trying the combinators first. */
    private static SelectorComponent parseSimpleSelectorComponent(Cursor c) {
        int save = c.pos;
        skipOptionalWhitespace(c);
        if (peekTag(c, ">")) {
            c.pos++;
            skipOptionalWhitespace(c);
            return SelectorComponent.combChild();
        }
        if (peekTag(c, "*")) {
            c.pos++;
            skipOptionalWhitespace(c);
            return SelectorComponent.star();
        }
        c.pos = save;
        try {
            parseWs(c);
            return SelectorComponent.combDescendant();
        } catch (Fail e) {
            c.pos = save;
        }
        try {
            return parseClass(c);
        } catch (Fail e) {
            c.pos = save;
        }
        try {
            return parseAttr(c);
        } catch (Fail e) {
            c.pos = save;
        }
        try {
            return parseHash(c);
        } catch (Fail e) {
            c.pos = save;
        }
        try {
            return SelectorComponent.ofElement(parseIdent(c));
        } catch (Fail e) {
            c.pos = save;
        }
        return parsePseudoClass(c);
    }

    /** A selector with an element name: the name, then other components. */
    private static List<SelectorComponent> parseSelectorWithElement(Cursor c) {
        List<SelectorComponent> result = new ArrayList<>();
        result.add(SelectorComponent.ofElement(parseIdent(c)));
        appendSimpleComponents(c, result);
        return result;
    }

    /** A selector with no element name. */
    private static List<SelectorComponent> parseSelectorWithoutElement(Cursor c) {
        List<SelectorComponent> result = new ArrayList<>();
        result.add(parseSimpleSelectorComponent(c));
        appendSimpleComponents(c, result);
        return result;
    }

    private static void appendSimpleComponents(Cursor c, List<SelectorComponent> result) {
        while (true) {
            int save = c.pos;
            try {
                result.add(parseSimpleSelectorComponent(c));
            } catch (Fail e) {
                c.pos = save;
                return;
            }
        }
    }

    /** An optional pseudo-element. */
    static PseudoElement parsePseudoElement(Cursor c) {
        if (peekTag(c, "::before")) {
            c.pos += 8;
            return PseudoElement.BEFORE;
        }
        if (peekTag(c, "::after")) {
            c.pos += 7;
            return PseudoElement.AFTER;
        }
        return null;
    }

    /**
     * A selector, with its components reversed so that matching starts at the
     * leaf; leading and trailing descendant combinators are dropped.
     */
    static Selector parseSelector(Cursor c) {
        List<SelectorComponent> components;
        int save = c.pos;
        try {
            components = parseSelectorWithElement(c);
        } catch (Fail e) {
            c.pos = save;
            components = parseSelectorWithoutElement(c);
        }
        if (!components.isEmpty()
                && components.get(components.size() - 1).kind
                        == SelectorComponent.Kind.COMB_DESCENDANT) {
            components.remove(components.size() - 1);
        }
        Collections.reverse(components);
        if (!components.isEmpty()
                && components.get(components.size() - 1).kind
                        == SelectorComponent.Kind.COMB_DESCENDANT) {
            components.remove(components.size() - 1);
        }
        PseudoElement pseudo = parsePseudoElement(c);
        return new Selector(components, pseudo);
    }

    /** A rule set: selectors, then a block of declarations. */
    static RuleSet parseRuleSet(Cursor c) {
        skipOptionalWhitespace(c);
        List<Selector> selectors = new ArrayList<>();
        int save = c.pos;
        try {
            selectors.add(parseSelector(c));
        } catch (Fail e) {
            c.pos = save;
        }
        while (true) {
            int sepStart = c.pos;
            try {
                tag(c, ",");
                skipOptionalWhitespace(c);
            } catch (Fail e) {
                c.pos = sepStart;
                break;
            }
            try {
                selectors.add(parseSelector(c));
            } catch (Fail e) {
                c.pos = sepStart;
                break;
            }
        }
        skipOptionalWhitespace(c);
        tag(c, "{");
        skipOptionalWhitespace(c);
        List<Declaration> declarations = parseRules(c);
        skipOptionalWhitespace(c);
        if (peekTag(c, ";")) {
            c.pos++;
        }
        skipOptionalWhitespace(c);
        tag(c, "}");
        skipOptionalWhitespace(c);
        return new RuleSet(selectors, declarations);
    }

    /** An at-rule, which is skipped. */
    private static void parseAtRule(Cursor c) {
        skipOptionalWhitespace(c);
        tag(c, "@");
        skipOptionalWhitespace(c);
        parseIdent(c);
        parseToEndOfStatement(c, new ArrayList<>(), true);
    }

    /** A statement: a rule set, or an at-rule to skip. */
    private static RuleSet parseStatement(Cursor c) {
        int save = c.pos;
        try {
            return parseRuleSet(c);
        } catch (Fail e) {
            c.pos = save;
        }
        parseAtRule(c);
        return null;
    }

    /** A stylesheet: as many statements as parse. */
    static List<RuleSet> parseStylesheet(Cursor c) {
        List<RuleSet> result = new ArrayList<>();
        while (true) {
            int save = c.pos;
            RuleSet ruleset;
            try {
                ruleset = parseStatement(c);
            } catch (Fail e) {
                c.pos = save;
                return result;
            }
            if (ruleset != null) {
                result.add(ruleset);
            }
            if (c.pos == save) {
                // No progress: the original's many0 stops here.
                return result;
            }
        }
    }

    // --- Public API -------------------------------------------------------

    /** The rule sets of a stylesheet, or a CSS parse error. */
    public static List<RuleSet> parseStylesheet(String css) throws Html2TextError {
        try {
            return parseStylesheet(at(css));
        } catch (Fail e) {
            throw Html2TextError.cssParseError();
        }
    }

    /** The styles of an inline style attribute, or a CSS parse error. */
    public static List<StyleDecl> parseStyleAttribute(String text) throws Html2TextError {
        List<Declaration> decls;
        try {
            decls = parseRules(at(text));
        } catch (Fail e) {
            throw Html2TextError.cssParseError();
        }
        return StyleData.stylesFromProperties(decls, false);
    }

    /**
     * A colour from an attribute value: a CSS colour, or (as browsers do) a
     * six digit hex value; null if neither parses.
     */
    public static Colour parseColorAttribute(String text) {
        RawValue value;
        try {
            value = parseValue(at(text));
        } catch (Fail e) {
            return null;
        }
        try {
            return parseColor(value.tokens);
        } catch (Fail e) {
            return parseFaultyColor(text);
        }
    }

    /**
     * Both Firefox and Chromium accept "00aabb" as a colour. It is not legal,
     * but emails have been seen which are unreadable without doing this.
     */
    private static Colour parseFaultyColor(String text) {
        String trimmed = Chars.trim(text);
        Integer r = faultyPart(trimmed, 0, 2);
        Integer g = faultyPart(trimmed, 2, 4);
        Integer b = faultyPart(trimmed, 4, 6);
        if (r == null || g == null || b == null) {
            return null;
        }
        return new Colour(r, g, b);
    }

    /** A hex byte at a character position, as the original slices bytes. */
    private static Integer faultyPart(String text, int start, int end) {
        if (end > text.length()) {
            return null;
        }
        // Slicing must not split a character, as Rust's str::get does.
        if (Character.isLowSurrogate(text.charAt(start))
                || (end < text.length() && Character.isHighSurrogate(text.charAt(end - 1)))) {
            return null;
        }
        String s = text.substring(start, end);
        if (s.isEmpty() || s.charAt(0) == '-') {
            return null;
        }
        if (s.charAt(0) == '+') {
            s = s.substring(1);
            if (s.isEmpty()) {
                return null;
            }
        }
        int val = 0;
        for (int i = 0; i < s.length(); i++) {
            char ch = s.charAt(i);
            int d;
            if (isDigit(ch)) {
                d = ch - '0';
            } else if (ch >= 'a' && ch <= 'f') {
                d = ch - 'a' + 10;
            } else if (ch >= 'A' && ch <= 'F') {
                d = ch - 'A' + 10;
            } else {
                return null;
            }
            val = val * 16 + d;
            if (val > 255) {
                return null;
            }
        }
        return val;
    }
}
