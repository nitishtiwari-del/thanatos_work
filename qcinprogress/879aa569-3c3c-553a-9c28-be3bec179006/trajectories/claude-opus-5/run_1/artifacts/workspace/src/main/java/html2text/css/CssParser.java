// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

import java.util.ArrayList;
import java.util.List;
import java.util.Optional;

import html2text.Colour;
import html2text.WhiteSpace;

/**
 * Parsing for the subset of CSS used in html2text.
 *
 * <p>The grammar is the one of the original parser: a stylesheet is a sequence of rulesets and
 * at-rules, a ruleset is a comma separated list of selectors followed by a block of declarations,
 * and a declaration value is a list of CSS tokens from which the supported properties are
 * recognised.  Anything which is not understood is kept as an unknown declaration rather than
 * failing the parse.
 */
public final class CssParser {

    private CssParser() {
    }

    // ---------------------------------------------------------------- tokens

    /** A CSS token, as defined in the CSS Syntax Module Level 3. */
    sealed interface Token {
        /** A plain identifier. */
        record Ident(String value) implements Token {
        }

        /** The start of a function call, {@code <ident>(}. */
        record Function(String value) implements Token {
        }

        /** An at-keyword, {@code @<ident>}. */
        record AtKeyword(String value) implements Token {
        }

        /** A hash, {@code #abcd12}. */
        record Hash(String value) implements Token {
        }

        /** A quoted string. */
        record Str(String value) implements Token {
        }

        /** An unterminated string. */
        record BadString(String value) implements Token {
        }

        /** A single delimiter character, held as a code point. */
        record Delim(int value) implements Token {
        }

        /** A number. */
        record Number(String value) implements Token {
        }

        /** A dimension: a number with a unit. */
        record Dimension(String value, String unit) implements Token {
        }

        /** A percentage. */
        record Percentage(String value) implements Token {
        }

        /** A punctuation token. */
        enum Punct implements Token {
            /** {@code <!--} */
            CDO,
            /** {@code -->} */
            CDC,
            /** {@code :} */
            COLON,
            /** {@code ;} */
            SEMICOLON,
            /** {@code ,} */
            COMMA,
            /** {@code [} */
            OPEN_SQUARE,
            /** {@code ]} */
            CLOSE_SQUARE,
            /** {@code (} */
            OPEN_ROUND,
            /** {@code )} */
            CLOSE_ROUND,
            /** <code>{</code> */
            OPEN_BRACE,
            /** <code>}</code> */
            CLOSE_BRACE,
        }
    }

    /** A raw, uninterpreted declaration value. */
    record RawValue(List<Token> tokens, boolean important) {
    }

    /** A length unit. */
    enum LengthUnit {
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
        /** Em. */
        EM,
        /** Ex. */
        EX,
    }

    /** A value of the {@code height} property. */
    sealed interface Height {
        /** {@code height: auto}. */
        record Auto() implements Height {
        }

        /** A length; if the length is zero the unit is pixels. */
        record Length(float value, LengthUnit unit) implements Height {
        }
    }

    /** A value of the {@code overflow} property. */
    enum Overflow {
        /** {@code visible} */
        VISIBLE,
        /** {@code hidden} */
        HIDDEN,
        /** {@code scroll} */
        SCROLL,
        /** {@code auto} */
        AUTO,
    }

    /** A value of the {@code display} property. */
    enum DisplayValue {
        /** {@code display: none} */
        NONE,
        /** Any other value. */
        OTHER,
    }

    /** The data of a declaration which the library understands. */
    sealed interface Decl {
        /** {@code color} */
        record Color(Colour value) implements Decl {
        }

        /** {@code background-color} */
        record BackgroundColor(Colour value) implements Decl {
        }

        /** {@code height} */
        record HeightDecl(Height value) implements Decl {
        }

        /** {@code max-height} */
        record MaxHeight(Height value) implements Decl {
        }

        /** {@code overflow} */
        record OverflowDecl(Overflow value) implements Decl {
        }

        /** {@code overflow-y} */
        record OverflowY(Overflow value) implements Decl {
        }

        /** {@code display} */
        record DisplayDecl(DisplayValue value) implements Decl {
        }

        /** {@code white-space} */
        record WhiteSpaceDecl(WhiteSpace value) implements Decl {
        }

        /** {@code content} */
        record Content(String text) implements Decl {
        }

        /** Any other property. */
        record Unknown(String name) implements Decl {
        }
    }

    /** A declaration with its importance. */
    public record Declaration(Decl data, Importance important) {
    }

    /** A parsed ruleset: the selectors and the declarations of one block. */
    public record RuleSet(List<Selector> selectors, List<Declaration> declarations) {
    }

    // ------------------------------------------------------------ the cursor

    /** Signals that a parser did not match; the caller restores the position. */
    private static final class NoMatch extends RuntimeException {
        private static final long serialVersionUID = 1L;
        private static final NoMatch INSTANCE = new NoMatch();

        private NoMatch() {
            super(null, null, false, false);
        }
    }

    private static NoMatch noMatch() {
        return NoMatch.INSTANCE;
    }

    /** The input and the position reached in it. */
    private static final class Cursor {
        private final String input;
        private int pos;

        Cursor(String input) {
            this.input = input;
            this.pos = 0;
        }

        boolean atEnd() {
            return pos >= input.length();
        }

        int remaining() {
            return input.length() - pos;
        }

        char peek() {
            return input.charAt(pos);
        }

        int peekCodePoint() {
            return input.codePointAt(pos);
        }

        boolean startsWith(String text) {
            return input.startsWith(text, pos);
        }

        void expect(String text) {
            if (!startsWith(text)) {
                throw noMatch();
            }
            pos += text.length();
        }

        String substring(int from, int to) {
            return input.substring(from, to);
        }
    }

    // ------------------------------------------------------- basic utilities

    private static boolean isHexDigit(char c) {
        return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F');
    }

    private static boolean isDigit(char c) {
        return c >= '0' && c <= '9';
    }

    private static boolean isIdentStart(int codePoint) {
        return (codePoint >= 'a' && codePoint <= 'z')
                || (codePoint >= 'A' && codePoint <= 'Z')
                || codePoint == '_'
                || codePoint >= 0x81;
    }

    private static boolean matchComment(Cursor cursor) {
        int start = cursor.pos;
        if (!cursor.startsWith("/*")) {
            return false;
        }
        int end = cursor.input.indexOf("*/", cursor.pos + 2);
        if (end < 0) {
            cursor.pos = start;
            return false;
        }
        cursor.pos = end + 2;
        return true;
    }

    private static boolean matchWhitespaceItem(Cursor cursor) {
        if (!cursor.atEnd()) {
            char c = cursor.peek();
            if (c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f') {
                cursor.pos++;
                return true;
            }
        }
        return matchComment(cursor);
    }

    private static void skipOptionalWhitespace(Cursor cursor) {
        while (matchWhitespaceItem(cursor)) {
            // Keep skipping whitespace and comments.
        }
    }

    private static void parseWhitespace(Cursor cursor) {
        if (!matchWhitespaceItem(cursor)) {
            throw noMatch();
        }
        skipOptionalWhitespace(cursor);
    }

    /** A character of an identifier start, lowercased, or an escape. */
    private static int nmstart(Cursor cursor) {
        if (cursor.atEnd()) {
            throw noMatch();
        }
        char c = cursor.peek();
        if (c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
            cursor.pos++;
            return Character.toLowerCase(c);
        }
        if (c == '\\') {
            return identEscape(cursor);
        }
        throw noMatch();
    }

    /** A character of an identifier, lowercased, or an escape. */
    private static int nmchar(Cursor cursor) {
        if (cursor.atEnd()) {
            throw noMatch();
        }
        char c = cursor.peek();
        if (c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || isDigit(c) || c == '-') {
            cursor.pos++;
            return Character.toLowerCase(c);
        }
        if (c == '\\') {
            return identEscape(cursor);
        }
        throw noMatch();
    }

    private static int identEscape(Cursor cursor) {
        int start = cursor.pos;
        cursor.expect("\\");
        if (cursor.atEnd()) {
            // A backslash at the end of the input gives the replacement character.
            return 0xFFFD;
        }
        char c = cursor.peek();
        if (isHexDigit(c)) {
            int digitsStart = cursor.pos;
            int end = digitsStart + 1;
            int index = digitsStart + 1;
            while (index < cursor.input.length()) {
                char next = cursor.input.charAt(index);
                if (isHexDigit(next) && index - digitsStart < 6) {
                    index++;
                    continue;
                }
                end = index;
                break;
            }
            long value = Long.parseLong(cursor.substring(digitsStart, end), 16);
            cursor.pos = end;
            if (value > Character.MAX_CODE_POINT || Character.isSurrogate((char) value)) {
                return 0xFFFD;
            }
            return (int) value;
        }
        if (cursor.pos != start + 1) {
            throw noMatch();
        }
        int codePoint = cursor.peekCodePoint();
        cursor.pos += Character.charCount(codePoint);
        return codePoint;
    }

    private static String parseIdent(Cursor cursor) {
        int start = cursor.pos;
        try {
            skipOptionalWhitespace(cursor);
            StringBuilder name = new StringBuilder();
            if (!cursor.atEnd() && cursor.peek() == '-') {
                cursor.pos++;
                name.append('-');
            }
            name.appendCodePoint(nmstart(cursor));
            while (true) {
                int mark = cursor.pos;
                try {
                    name.appendCodePoint(nmchar(cursor));
                } catch (NoMatch e) {
                    cursor.pos = mark;
                    break;
                }
            }
            return name.toString();
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    private static String parseIdentString(Cursor cursor) {
        int start = cursor.pos;
        try {
            skipOptionalWhitespace(cursor);
            StringBuilder name = new StringBuilder();
            name.appendCodePoint(nmchar(cursor));
            while (true) {
                int mark = cursor.pos;
                try {
                    name.appendCodePoint(nmchar(cursor));
                } catch (NoMatch e) {
                    cursor.pos = mark;
                    break;
                }
            }
            return name.toString();
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    // ---------------------------------------------------------- the tokenizer

    private static Token parseToken(Cursor cursor) {
        int start = cursor.pos;
        skipOptionalWhitespace(cursor);
        if (cursor.atEnd()) {
            cursor.pos = start;
            throw noMatch();
        }
        char c = cursor.peek();
        switch (c) {
            case '"':
            case '\'':
                return parseStringToken(cursor);
            case '#': {
                cursor.pos++;
                int mark = cursor.pos;
                try {
                    return new Token.Hash(parseIdentString(cursor));
                } catch (NoMatch e) {
                    cursor.pos = mark;
                    return new Token.Delim('#');
                }
            }
            case ';':
                cursor.pos++;
                return Token.Punct.SEMICOLON;
            case '(':
                cursor.pos++;
                return Token.Punct.OPEN_ROUND;
            case ')':
                cursor.pos++;
                return Token.Punct.CLOSE_ROUND;
            case '+': {
                // The numeric token is parsed from after the '+', as the original does.
                cursor.pos++;
                int afterPlus = cursor.pos;
                try {
                    return parseNumericToken(cursor);
                } catch (NoMatch e) {
                    cursor.pos = afterPlus;
                    return new Token.Delim('+');
                }
            }
            case ',':
                cursor.pos++;
                return Token.Punct.COMMA;
            case '-': {
                int mark = cursor.pos;
                try {
                    return parseNumericToken(cursor);
                } catch (NoMatch e) {
                    cursor.pos = mark;
                }
                if (cursor.startsWith("-->")) {
                    cursor.pos += 3;
                    return Token.Punct.CDC;
                }
                try {
                    return parseIdentLike(cursor);
                } catch (NoMatch e) {
                    cursor.pos = mark;
                }
                cursor.pos = mark + 1;
                return new Token.Delim('-');
            }
            case '.': {
                int mark = cursor.pos;
                try {
                    return parseNumericToken(cursor);
                } catch (NoMatch e) {
                    cursor.pos = mark + 1;
                    return new Token.Delim('.');
                }
            }
            case ':':
                cursor.pos++;
                return Token.Punct.COLON;
            case '<': {
                if (cursor.startsWith("<!--")) {
                    cursor.pos += 4;
                    return Token.Punct.CDO;
                }
                cursor.pos++;
                return new Token.Delim('<');
            }
            case '@': {
                int mark = cursor.pos;
                try {
                    return new Token.AtKeyword(parseIdent(cursor));
                } catch (NoMatch e) {
                    cursor.pos = mark + 1;
                    return new Token.Delim('@');
                }
            }
            case '[':
                cursor.pos++;
                return Token.Punct.OPEN_SQUARE;
            case '\\': {
                int mark = cursor.pos;
                try {
                    return parseIdentLike(cursor);
                } catch (NoMatch e) {
                    cursor.pos = mark + 1;
                    return new Token.Delim('\\');
                }
            }
            case ']':
                cursor.pos++;
                return Token.Punct.CLOSE_SQUARE;
            case '{':
                cursor.pos++;
                return Token.Punct.OPEN_BRACE;
            case '}':
                cursor.pos++;
                return Token.Punct.CLOSE_BRACE;
            case '!':
                cursor.pos++;
                return new Token.Delim('!');
            default:
                break;
        }
        int codePoint = cursor.peekCodePoint();
        if (isIdentStart(codePoint)) {
            return parseIdentLike(cursor);
        }
        if (isDigit(c)) {
            return parseNumericToken(cursor);
        }
        cursor.pos += Character.charCount(codePoint);
        return new Token.Delim((char) codePoint);
    }

    private static Token parseIdentLike(Cursor cursor) {
        String ident = parseIdent(cursor);
        if (!cursor.atEnd() && cursor.peek() == '(') {
            cursor.pos++;
            return new Token.Function(ident);
        }
        return new Token.Ident(ident);
    }

    private static Token parseStringToken(Cursor cursor) {
        int start = cursor.pos;
        char endChar = cursor.peek();
        if (endChar != '"' && endChar != '\'') {
            cursor.pos = start;
            throw noMatch();
        }
        cursor.pos++;
        StringBuilder text = new StringBuilder();
        while (true) {
            if (cursor.atEnd()) {
                return new Token.Str(text.toString());
            }
            char c = cursor.peek();
            if (c == endChar) {
                cursor.pos++;
                return new Token.Str(text.toString());
            }
            if (c == '\n') {
                // The string is not terminated on the same line.
                return new Token.BadString(text.toString());
            }
            if (c == '\\') {
                cursor.pos++;
                if (cursor.atEnd()) {
                    return new Token.Str(text.toString());
                }
                char escaped = cursor.peek();
                if (escaped == '\n') {
                    cursor.pos++;
                    continue;
                }
                int codePoint = cursor.peekCodePoint();
                cursor.pos += Character.charCount(codePoint);
                text.appendCodePoint(codePoint);
                continue;
            }
            int codePoint = cursor.peekCodePoint();
            cursor.pos += Character.charCount(codePoint);
            text.appendCodePoint(codePoint);
        }
    }

    private static String parseQuotedString(Cursor cursor) {
        int start = cursor.pos;
        Token token = parseStringToken(cursor);
        if (token instanceof Token.Str str) {
            return str.value();
        }
        cursor.pos = start;
        throw noMatch();
    }

    private static float parseNumber(Cursor cursor) {
        int start = cursor.pos;
        try {
            skipOptionalWhitespace(cursor);
            boolean negative = false;
            if (!cursor.atEnd() && (cursor.peek() == '-' || cursor.peek() == '+')) {
                negative = cursor.peek() == '-';
                cursor.pos++;
            }
            float value;
            int digitsStart = cursor.pos;
            if (!cursor.atEnd() && isDigit(cursor.peek())) {
                // An integer; a fraction after it is left for the next token, as in the original
                // where the integer form of a number is tried first.
                while (!cursor.atEnd() && isDigit(cursor.peek())) {
                    cursor.pos++;
                }
                value = Float.parseFloat(cursor.substring(digitsStart, cursor.pos));
            } else {
                // A decimal without an integer part: ".5"
                if (cursor.atEnd() || cursor.peek() != '.') {
                    throw noMatch();
                }
                cursor.pos++;
                if (cursor.atEnd() || !isDigit(cursor.peek())) {
                    throw noMatch();
                }
                while (!cursor.atEnd() && isDigit(cursor.peek())) {
                    cursor.pos++;
                }
                value = Float.parseFloat(cursor.substring(digitsStart, cursor.pos));
            }
            return negative ? -value : value;
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    private static Token parseNumericToken(Cursor cursor) {
        int start = cursor.pos;
        parseNumber(cursor);
        String number = cursor.substring(start, cursor.pos);
        if (!cursor.atEnd() && cursor.peek() == '%') {
            cursor.pos++;
            return new Token.Percentage(number);
        }
        int mark = cursor.pos;
        try {
            String unit = parseIdent(cursor);
            return new Token.Dimension(number, unit);
        } catch (NoMatch e) {
            cursor.pos = mark;
            return new Token.Number(number);
        }
    }

    // ----------------------------------------------------------- declarations

    private static RawValue parseValue(Cursor cursor) {
        List<Token> tokens = new ArrayList<>();
        parseToEndOfStatement(cursor, tokens, false);
        boolean important = false;
        int size = tokens.size();
        if (size >= 2
                && tokens.get(size - 2) instanceof Token.Delim delim && delim.value() == '!'
                && tokens.get(size - 1) instanceof Token.Ident ident
                && ident.value().equals("important")) {
            tokens.remove(size - 1);
            tokens.remove(size - 2);
            important = true;
        }
        return new RawValue(tokens, important);
    }

    private static void parseToEndOfStatement(Cursor cursor, List<Token> outTokens,
            boolean includeSemicolon) {
        List<Token> braStack = new ArrayList<>();
        while (true) {
            int mark = cursor.pos;
            Token token;
            try {
                token = parseToken(cursor);
            } catch (NoMatch e) {
                cursor.pos = mark;
                return;
            }
            if (token instanceof Token.Function || token == Token.Punct.OPEN_ROUND) {
                braStack.add(Token.Punct.CLOSE_ROUND);
            } else if (token == Token.Punct.CDO) {
                braStack.add(Token.Punct.CDC);
            } else if (token == Token.Punct.OPEN_SQUARE) {
                braStack.add(Token.Punct.CLOSE_SQUARE);
            } else if (token == Token.Punct.OPEN_BRACE) {
                braStack.add(Token.Punct.CLOSE_BRACE);
            } else if (token == Token.Punct.SEMICOLON) {
                if (braStack.isEmpty()) {
                    if (includeSemicolon) {
                        if (outTokens != null) {
                            outTokens.add(token);
                        }
                        return;
                    }
                    cursor.pos = mark;
                    return;
                }
            } else if (token == Token.Punct.CLOSE_BRACE && braStack.isEmpty()) {
                // The stack is empty, so don't include the closing brace.
                cursor.pos = mark;
                return;
            } else if (token == Token.Punct.CDC || token == Token.Punct.CLOSE_SQUARE
                    || token == Token.Punct.CLOSE_ROUND || token == Token.Punct.CLOSE_BRACE) {
                if (!braStack.isEmpty() && braStack.get(braStack.size() - 1) == token) {
                    braStack.remove(braStack.size() - 1);
                    if (token == Token.Punct.CLOSE_BRACE && braStack.isEmpty()) {
                        // The rule lasted until the end of the next block; eat this brace.
                        if (outTokens != null) {
                            outTokens.add(token);
                        }
                        return;
                    }
                } else {
                    // Unbalanced brackets.
                    cursor.pos = mark;
                    throw noMatch();
                }
            }
            if (outTokens != null) {
                outTokens.add(token);
            }
        }
    }

    private static Declaration parseDeclaration(Cursor cursor) {
        int start = cursor.pos;
        try {
            String property = parseIdent(cursor);
            skipOptionalWhitespace(cursor);
            cursor.expect(":");
            skipOptionalWhitespace(cursor);
            RawValue value = parseValue(cursor);
            Decl decl = declarationData(property, value);
            return new Declaration(decl,
                    value.important() ? Importance.IMPORTANT : Importance.DEFAULT);
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    private static Decl declarationData(String property, RawValue value) {
        switch (property) {
            case "background-color": {
                Optional<Colour> colour = parseColour(value.tokens());
                return colour.<Decl>map(Decl.BackgroundColor::new)
                        .orElseGet(() -> new Decl.Unknown(property));
            }
            case "background": {
                Optional<Colour> colour = parseBackgroundColour(value);
                return colour.<Decl>map(Decl.BackgroundColor::new)
                        .orElseGet(() -> new Decl.Unknown(property));
            }
            case "color": {
                Optional<Colour> colour = parseColour(value.tokens());
                return colour.<Decl>map(Decl.Color::new)
                        .orElseGet(() -> new Decl.Unknown(property));
            }
            case "height": {
                Height height = parseHeight(value);
                return height == null ? new Decl.Unknown(property) : new Decl.HeightDecl(height);
            }
            case "max-height": {
                Height height = parseHeight(value);
                return height == null ? new Decl.Unknown(property) : new Decl.MaxHeight(height);
            }
            case "overflow": {
                Overflow overflow = parseOverflow(value);
                return overflow == null ? new Decl.Unknown(property)
                        : new Decl.OverflowDecl(overflow);
            }
            case "overflow-y": {
                Overflow overflow = parseOverflow(value);
                return overflow == null ? new Decl.Unknown(property) : new Decl.OverflowY(overflow);
            }
            case "display":
                return new Decl.DisplayDecl(parseDisplay(value));
            case "white-space":
                return new Decl.WhiteSpaceDecl(parseWhiteSpaceValue(value));
            case "content": {
                String content = parseContent(value);
                return content == null ? new Decl.Unknown(property) : new Decl.Content(content);
            }
            default:
                return new Decl.Unknown(property);
        }
    }

    private static Optional<Colour> parseColour(List<Token> tokens) {
        if (tokens.isEmpty()) {
            return Optional.empty();
        }
        if (tokens.size() == 1 && tokens.get(0) instanceof Token.Ident ident) {
            return Optional.ofNullable(namedColour(ident.value()));
        }
        if (tokens.size() == 1 && tokens.get(0) instanceof Token.Hash hash) {
            String digits = hash.value();
            try {
                if (digits.length() == 3) {
                    int v = Integer.parseInt(digits, 16);
                    return Optional.of(new Colour(((v >> 8) & 0xF) * 0x11,
                            ((v >> 4) & 0xF) * 0x11, (v & 0xF) * 0x11));
                }
                if (digits.length() == 6) {
                    long v = Long.parseLong(digits, 16);
                    return Optional.of(new Colour((int) ((v >> 16) & 0xFF),
                            (int) ((v >> 8) & 0xFF), (int) (v & 0xFF)));
                }
            } catch (NumberFormatException e) {
                return Optional.empty();
            }
            return Optional.empty();
        }
        if (tokens.size() >= 2 && tokens.get(0) instanceof Token.Function function
                && tokens.get(tokens.size() - 1) == Token.Punct.CLOSE_ROUND) {
            if (!function.value().equals("rgb")) {
                return Optional.empty();
            }
            List<Token> args = tokens.subList(1, tokens.size() - 1);
            if (args.size() == 5
                    && args.get(0) instanceof Token.Number r
                    && args.get(1) == Token.Punct.COMMA
                    && args.get(2) instanceof Token.Number g
                    && args.get(3) == Token.Punct.COMMA
                    && args.get(4) instanceof Token.Number b) {
                Integer red = parseByte(r.value());
                Integer green = parseByte(g.value());
                Integer blue = parseByte(b.value());
                if (red == null || green == null || blue == null) {
                    return Optional.empty();
                }
                return Optional.of(new Colour(red, green, blue));
            }
            return Optional.empty();
        }
        return Optional.empty();
    }

    /** Parses a number as the original parses a {@code u8}: decimal digits only, 0 to 255. */
    private static Integer parseByte(String text) {
        if (text.isEmpty()) {
            return null;
        }
        int index = 0;
        if (text.charAt(0) == '+') {
            index = 1;
        }
        if (index >= text.length()) {
            return null;
        }
        int value = 0;
        for (int i = index; i < text.length(); i++) {
            char c = text.charAt(i);
            if (!isDigit(c)) {
                return null;
            }
            value = value * 10 + (c - '0');
            if (value > 255) {
                return null;
            }
        }
        return value;
    }

    private static Colour namedColour(String name) {
        return switch (name) {
            case "aqua" -> new Colour(0, 0xFF, 0xFF);
            case "black" -> new Colour(0, 0, 0);
            case "blue" -> new Colour(0, 0, 0xFF);
            case "fuchsia" -> new Colour(0xFF, 0, 0xFF);
            case "gray" -> new Colour(0x80, 0x80, 0x80);
            case "green" -> new Colour(0, 0x80, 0);
            case "lime" -> new Colour(0, 0xFF, 0);
            case "maroon" -> new Colour(0x80, 0, 0);
            case "navy" -> new Colour(0, 0, 0x80);
            case "olive" -> new Colour(0x80, 0x80, 0);
            case "orange" -> new Colour(0xFF, 0xA5, 0);
            case "purple" -> new Colour(0x80, 0, 0x80);
            case "red" -> new Colour(0xFF, 0, 0);
            case "silver" -> new Colour(0xC0, 0xC0, 0xC0);
            case "teal" -> new Colour(0, 0x80, 0x80);
            case "white" -> new Colour(0xFF, 0xFF, 0xFF);
            case "yellow" -> new Colour(0xFF, 0xFF, 0);
            default -> null;
        };
    }

    /** Parses a {@code background} value, extracting only the colour after the last comma. */
    private static Optional<Colour> parseBackgroundColour(RawValue value) {
        List<Token> tokens = value.tokens();
        int from = 0;
        for (int i = tokens.size() - 1; i >= 0; i--) {
            if (tokens.get(i) == Token.Punct.COMMA) {
                from = i + 1;
                break;
            }
        }
        return parseColour(tokens.subList(from, tokens.size()));
    }

    private static Height parseHeight(RawValue value) {
        List<Token> tokens = value.tokens();
        if (tokens.size() == 1 && tokens.get(0) instanceof Token.Dimension dimension) {
            Float number = numberOf(dimension.value());
            if (number == null) {
                return null;
            }
            LengthUnit unit = switch (dimension.unit()) {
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
            return new Height.Length(number, unit);
        }
        if (tokens.size() == 1 && tokens.get(0) instanceof Token.Number number) {
            Float parsed = numberOf(number.value());
            if (parsed == null) {
                return null;
            }
            if (parsed == 0.0f) {
                return new Height.Length(0.0f, LengthUnit.PX);
            }
            return null;
        }
        return null;
    }

    private static Float numberOf(String text) {
        Cursor cursor = new Cursor(text);
        try {
            return parseNumber(cursor);
        } catch (NoMatch e) {
            return null;
        }
    }

    private static Overflow parseOverflow(RawValue value) {
        for (Token token : value.tokens()) {
            if (token instanceof Token.Ident ident) {
                switch (ident.value()) {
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
        return null;
    }

    private static DisplayValue parseDisplay(RawValue value) {
        for (Token token : value.tokens()) {
            if (token instanceof Token.Ident ident && ident.value().equals("none")) {
                return DisplayValue.NONE;
            }
        }
        return DisplayValue.OTHER;
    }

    private static WhiteSpace parseWhiteSpaceValue(RawValue value) {
        for (Token token : value.tokens()) {
            if (token instanceof Token.Ident ident) {
                switch (ident.value()) {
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

    private static String parseContent(RawValue value) {
        StringBuilder result = new StringBuilder();
        for (Token token : value.tokens()) {
            if (token instanceof Token.Str str) {
                result.append(str.value());
            } else {
                return null;
            }
        }
        return result.toString();
    }

    /**
     * Parses a list of declarations separated by semicolons.
     *
     * @param text the declarations
     * @return the declarations which could be parsed
     */
    public static List<Declaration> parseRules(String text) {
        Cursor cursor = new Cursor(text);
        return parseRules(cursor);
    }

    private static List<Declaration> parseRules(Cursor cursor) {
        List<Declaration> result = new ArrayList<>();
        int mark = cursor.pos;
        try {
            result.add(parseDeclaration(cursor));
        } catch (NoMatch e) {
            cursor.pos = mark;
            return result;
        }
        while (true) {
            mark = cursor.pos;
            try {
                cursor.expect(";");
                skipOptionalWhitespace(cursor);
                result.add(parseDeclaration(cursor));
            } catch (NoMatch e) {
                cursor.pos = mark;
                return result;
            }
        }
    }

    // -------------------------------------------------------------- selectors

    private static SelectorComponent parseClass(Cursor cursor) {
        int start = cursor.pos;
        try {
            cursor.expect(".");
            return new SelectorComponent.ClassName(parseIdent(cursor));
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    private static SelectorComponent parseAttr(Cursor cursor) {
        int start = cursor.pos;
        try {
            cursor.expect("[");
            String name = parseIdent(cursor);
            cursor.expect("]");
            return new SelectorComponent.Attr(name, null, AttrOperator.PRESENT);
        } catch (NoMatch e) {
            cursor.pos = start;
        }
        try {
            cursor.expect("[");
            String name = parseIdent(cursor);
            cursor.expect("=");
            String value = parseQuotedString(cursor);
            cursor.expect("]");
            return new SelectorComponent.Attr(name, value, AttrOperator.EQUAL);
        } catch (NoMatch e) {
            cursor.pos = start;
        }
        try {
            cursor.expect("[");
            String name = parseIdent(cursor);
            cursor.expect("=");
            String value = parseIdent(cursor);
            cursor.expect("]");
            return new SelectorComponent.Attr(name, value, AttrOperator.EQUAL);
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    private static int optionalSign(Cursor cursor) {
        if (!cursor.atEnd()) {
            char c = cursor.peek();
            if (c == '-') {
                cursor.pos++;
                return -1;
            }
            if (c == '+') {
                cursor.pos++;
                return 1;
            }
        }
        return 1;
    }

    private static int requiredSign(Cursor cursor) {
        if (!cursor.atEnd()) {
            char c = cursor.peek();
            if (c == '-') {
                cursor.pos++;
                return -1;
            }
            if (c == '+') {
                cursor.pos++;
                return 1;
            }
        }
        throw noMatch();
    }

    private static String digits1(Cursor cursor) {
        int start = cursor.pos;
        while (!cursor.atEnd() && isDigit(cursor.peek())) {
            cursor.pos++;
        }
        if (cursor.pos == start) {
            throw noMatch();
        }
        return cursor.substring(start, cursor.pos);
    }

    /** Parses decimal digits as an {@code i32}, as the original does, failing on overflow. */
    private static int parseI32(String digits) {
        try {
            return Integer.parseInt(digits);
        } catch (NumberFormatException e) {
            throw new html2text.Panic(
                    "called `Result::unwrap()` on an `Err` value: ParseIntError { kind: PosOverflow }");
        }
    }

    private static String digits0(Cursor cursor) {
        int start = cursor.pos;
        while (!cursor.atEnd() && isDigit(cursor.peek())) {
            cursor.pos++;
        }
        return cursor.substring(start, cursor.pos);
    }

    private static SelectorComponent parseNthChildArgs(Cursor cursor) {
        int start = cursor.pos;
        try {
            cursor.expect("(");
            skipOptionalWhitespace(cursor);
            int a;
            int b;
            int mark = cursor.pos;
            if (cursor.startsWith("even")) {
                cursor.pos += 4;
                a = 2;
                b = 0;
            } else if (cursor.startsWith("odd")) {
                cursor.pos += 3;
                a = 2;
                b = 1;
            } else {
                int[] parsed = null;
                try {
                    int aSign = optionalSign(cursor);
                    String aDigits = digits0(cursor);
                    cursor.expect("n");
                    skipOptionalWhitespace(cursor);
                    int bSign = requiredSign(cursor);
                    String bDigits = digits1(cursor);
                    parsed = new int[] {
                        parseI32(aDigits.isEmpty() ? "1" : aDigits) * aSign,
                        parseI32(bDigits) * bSign,
                    };
                } catch (NoMatch e) {
                    cursor.pos = mark;
                }
                if (parsed == null) {
                    try {
                        int aSign = optionalSign(cursor);
                        String aDigits = digits0(cursor);
                        cursor.expect("n");
                        parsed = new int[] {
                            parseI32(aDigits.isEmpty() ? "1" : aDigits) * aSign, 0,
                        };
                    } catch (NoMatch e) {
                        cursor.pos = mark;
                    }
                }
                if (parsed == null) {
                    int bSign = optionalSign(cursor);
                    String bDigits = digits1(cursor);
                    parsed = new int[] { 0, parseI32(bDigits) * bSign };
                }
                a = parsed[0];
                b = parsed[1];
            }
            skipOptionalWhitespace(cursor);
            cursor.expect(")");
            Selector all = new Selector(List.of(SelectorComponent.Star.INSTANCE), null);
            return new SelectorComponent.NthChild(a, b, all);
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    private static SelectorComponent parsePseudoClass(Cursor cursor) {
        int start = cursor.pos;
        try {
            cursor.expect(":");
            String name = parseIdent(cursor);
            if (!name.equals("nth-child")) {
                throw noMatch();
            }
            return parseNthChildArgs(cursor);
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    private static SelectorComponent parseHash(Cursor cursor) {
        int start = cursor.pos;
        try {
            cursor.expect("#");
            return new SelectorComponent.Hash(parseIdentString(cursor));
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    private static SelectorComponent parseSimpleSelectorComponent(Cursor cursor) {
        int start = cursor.pos;
        try {
            skipOptionalWhitespace(cursor);
            cursor.expect(">");
            skipOptionalWhitespace(cursor);
            return SelectorComponent.CombChild.INSTANCE;
        } catch (NoMatch e) {
            cursor.pos = start;
        }
        try {
            skipOptionalWhitespace(cursor);
            cursor.expect("*");
            skipOptionalWhitespace(cursor);
            return SelectorComponent.Star.INSTANCE;
        } catch (NoMatch e) {
            cursor.pos = start;
        }
        try {
            parseWhitespace(cursor);
            return SelectorComponent.CombDescendant.INSTANCE;
        } catch (NoMatch e) {
            cursor.pos = start;
        }
        try {
            return parseClass(cursor);
        } catch (NoMatch e) {
            cursor.pos = start;
        }
        try {
            return parseAttr(cursor);
        } catch (NoMatch e) {
            cursor.pos = start;
        }
        try {
            return parseHash(cursor);
        } catch (NoMatch e) {
            cursor.pos = start;
        }
        try {
            return new SelectorComponent.ElementName(parseIdent(cursor));
        } catch (NoMatch e) {
            cursor.pos = start;
        }
        try {
            return parsePseudoClass(cursor);
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    private static List<SelectorComponent> parseSelectorComponents(Cursor cursor) {
        int start = cursor.pos;
        List<SelectorComponent> result = new ArrayList<>();
        try {
            // A selector which starts with an element name.
            result.add(new SelectorComponent.ElementName(parseIdent(cursor)));
            while (true) {
                int mark = cursor.pos;
                try {
                    result.add(parseSimpleSelectorComponent(cursor));
                } catch (NoMatch e) {
                    cursor.pos = mark;
                    break;
                }
            }
            return result;
        } catch (NoMatch e) {
            cursor.pos = start;
        }
        // A selector without an element name.
        result = new ArrayList<>();
        result.add(parseSimpleSelectorComponent(cursor));
        while (true) {
            int mark = cursor.pos;
            try {
                result.add(parseSimpleSelectorComponent(cursor));
            } catch (NoMatch e) {
                cursor.pos = mark;
                break;
            }
        }
        return result;
    }

    private static PseudoElement parsePseudoElement(Cursor cursor) {
        if (cursor.startsWith("::before")) {
            cursor.pos += 8;
            return PseudoElement.BEFORE;
        }
        if (cursor.startsWith("::after")) {
            cursor.pos += 7;
            return PseudoElement.AFTER;
        }
        return null;
    }

    /**
     * Parses a single selector.
     *
     * @param text the selector source
     * @return the parsed selector
     * @throws IllegalArgumentException if the text is not a selector
     */
    public static Selector parseSelector(String text) {
        Cursor cursor = new Cursor(text);
        try {
            return parseSelector(cursor);
        } catch (NoMatch e) {
            throw new IllegalArgumentException("not a selector: " + text);
        }
    }

    private static Selector parseSelector(Cursor cursor) {
        List<SelectorComponent> components = parseSelectorComponents(cursor);
        // Remove any leading or trailing descendant combinator, as leading and trailing
        // whitespace is not a combinator, then reverse so that matching starts at the leaf.
        if (!components.isEmpty()
                && components.get(components.size() - 1) == SelectorComponent.CombDescendant.INSTANCE) {
            components.remove(components.size() - 1);
        }
        List<SelectorComponent> reversed = new ArrayList<>(components);
        java.util.Collections.reverse(reversed);
        if (!reversed.isEmpty()
                && reversed.get(reversed.size() - 1) == SelectorComponent.CombDescendant.INSTANCE) {
            reversed.remove(reversed.size() - 1);
        }
        PseudoElement pseudoElement = parsePseudoElement(cursor);
        return new Selector(reversed, pseudoElement);
    }

    private static RuleSet parseRuleset(Cursor cursor) {
        int start = cursor.pos;
        try {
            skipOptionalWhitespace(cursor);
            List<Selector> selectors = new ArrayList<>();
            int mark = cursor.pos;
            try {
                selectors.add(parseSelector(cursor));
                while (true) {
                    mark = cursor.pos;
                    try {
                        cursor.expect(",");
                        skipOptionalWhitespace(cursor);
                        selectors.add(parseSelector(cursor));
                    } catch (NoMatch e) {
                        cursor.pos = mark;
                        break;
                    }
                }
            } catch (NoMatch e) {
                cursor.pos = mark;
            }
            skipOptionalWhitespace(cursor);
            cursor.expect("{");
            skipOptionalWhitespace(cursor);
            List<Declaration> declarations = parseRules(cursor);
            skipOptionalWhitespace(cursor);
            if (!cursor.atEnd() && cursor.peek() == ';') {
                cursor.pos++;
            }
            skipOptionalWhitespace(cursor);
            cursor.expect("}");
            skipOptionalWhitespace(cursor);
            return new RuleSet(selectors, declarations);
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    private static void parseAtRule(Cursor cursor) {
        int start = cursor.pos;
        try {
            skipOptionalWhitespace(cursor);
            cursor.expect("@");
            skipOptionalWhitespace(cursor);
            parseIdent(cursor);
            parseToEndOfStatement(cursor, null, true);
        } catch (NoMatch e) {
            cursor.pos = start;
            throw e;
        }
    }

    /**
     * Parses a stylesheet, returning the rulesets it contains.
     *
     * <p>As in the original, anything which cannot be parsed ends the stylesheet without an
     * error; the rulesets up to that point are returned.
     *
     * @param text the stylesheet source
     * @return the rulesets
     */
    public static List<RuleSet> parseStylesheet(String text) {
        Cursor cursor = new Cursor(text);
        List<RuleSet> result = new ArrayList<>();
        while (true) {
            int mark = cursor.pos;
            try {
                result.add(parseRuleset(cursor));
                continue;
            } catch (NoMatch e) {
                cursor.pos = mark;
            }
            try {
                parseAtRule(cursor);
                if (cursor.pos == mark) {
                    // A statement which consumes nothing would loop for ever.
                    return result;
                }
            } catch (NoMatch e) {
                cursor.pos = mark;
                return result;
            }
        }
    }

    /**
     * Parses the declarations of a {@code style} attribute.
     *
     * @param text the attribute value
     * @return the styles it sets
     */
    public static List<StyleDecl> parseStyleAttribute(String text) {
        List<Declaration> declarations = parseRules(text);
        return StyleData.stylesFromProperties(declarations);
    }

    /**
     * Parses the value of a {@code color} or {@code bgcolor} attribute.
     *
     * @param text the attribute value
     * @return the colour, or null if it is not a colour
     */
    public static Colour parseColourAttribute(String text) {
        Cursor cursor = new Cursor(text);
        RawValue value;
        try {
            value = parseValue(cursor);
        } catch (NoMatch e) {
            return null;
        }
        Optional<Colour> colour = parseColour(value.tokens());
        return colour.orElseGet(() -> parseFaultyColour(text));
    }

    /**
     * Parses a colour given without a leading {@code #}.
     *
     * <p>Both Firefox and Chromium accept "00aabb" as a bgcolor, so the original does too.
     *
     * @param text the attribute value
     * @return the colour, or null if it is not a colour
     */
    private static Colour parseFaultyColour(String text) {
        String trimmed = text.strip();
        Integer r = hexPart(trimmed, 0);
        Integer g = hexPart(trimmed, 2);
        Integer b = hexPart(trimmed, 4);
        if (r != null && g != null && b != null) {
            return new Colour(r, g, b);
        }
        return null;
    }

    private static Integer hexPart(String text, int from) {
        if (from + 2 > text.length()) {
            return null;
        }
        String part = text.substring(from, from + 2);
        if (!isHexDigit(part.charAt(0)) || !isHexDigit(part.charAt(1))) {
            return null;
        }
        return Integer.parseInt(part, 16);
    }
}
