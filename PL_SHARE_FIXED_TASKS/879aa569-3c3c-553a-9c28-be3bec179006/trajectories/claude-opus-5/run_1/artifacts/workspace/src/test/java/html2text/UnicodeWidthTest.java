// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

/** Tests of the display width of characters and strings. */
class UnicodeWidthTest {

    @Test
    void controlCharactersHaveNoWidth() {
        assertEquals(UnicodeWidth.NO_WIDTH, UnicodeWidth.charWidth(0));
        assertEquals(UnicodeWidth.NO_WIDTH, UnicodeWidth.charWidth(0x1F));
        assertEquals(UnicodeWidth.NO_WIDTH, UnicodeWidth.charWidth(0x7F));
        assertEquals(UnicodeWidth.NO_WIDTH, UnicodeWidth.charWidth(0x80));
        assertEquals(UnicodeWidth.NO_WIDTH, UnicodeWidth.charWidth(0x9F));
    }

    @Test
    void asciiAndLatinAreOneCell() {
        assertEquals(1, UnicodeWidth.charWidth(' '));
        assertEquals(1, UnicodeWidth.charWidth('a'));
        assertEquals(1, UnicodeWidth.charWidth('~'));
        assertEquals(1, UnicodeWidth.charWidth(0xA0));
        assertEquals(1, UnicodeWidth.charWidth(0xE9));
    }

    @Test
    void combiningCharactersHaveZeroWidth() {
        assertEquals(0, UnicodeWidth.charWidth(0x0301));
        assertEquals(0, UnicodeWidth.charWidth(0x0E31));
        assertEquals(0, UnicodeWidth.charWidth(0x200B));
        assertEquals(0, UnicodeWidth.charWidth(0xFE0F));
        assertEquals(0, UnicodeWidth.charWidth(0x1160));
        assertEquals(0, UnicodeWidth.charWidth(0x11A8));
        // Characters which are ignored by default, such as the soft hyphen.
        assertEquals(0, UnicodeWidth.charWidth(0xAD));
        assertEquals(0, UnicodeWidth.charWidth(0x2060));
    }

    @Test
    void eastAsianCharactersAreTwoCells() {
        assertEquals(2, UnicodeWidth.charWidth(0x4E00));
        assertEquals(2, UnicodeWidth.charWidth(0x3042));
        assertEquals(2, UnicodeWidth.charWidth(0xAC00));
        assertEquals(2, UnicodeWidth.charWidth(0xFF01));
        assertEquals(2, UnicodeWidth.charWidth(0x3000));
        assertEquals(2, UnicodeWidth.charWidth(0x1F600));
        assertEquals(2, UnicodeWidth.charWidth(0x20000));
        assertEquals(2, UnicodeWidth.charWidth(0x115F));
    }

    @Test
    void khmerSignBeyyalIsThreeCells() {
        assertEquals(3, UnicodeWidth.charWidth(0x17D8));
    }

    @Test
    void stringWidthAddsUpCharacters() {
        assertEquals(3, UnicodeWidth.strWidth("abc"));
        assertEquals(6, UnicodeWidth.strWidth("\u4e00\u4e01\u4e02"));
        assertEquals(1, UnicodeWidth.strWidth("a\u0301"));
        assertEquals(2, UnicodeWidth.strWidth("\u0915\u094d\u0937"));
        assertEquals(0, UnicodeWidth.strWidth(""));
    }

    @Test
    void emojiPresentationSequences() {
        // A text presentation character becomes two cells wide with U+FE0F.
        assertEquals(1, UnicodeWidth.strWidth("\u2744"));
        assertEquals(2, UnicodeWidth.strWidth("\u2744\ufe0f"));
        assertEquals(2, UnicodeWidth.strWidth("1\ufe0f"));
        assertEquals(1, UnicodeWidth.strWidth("A\ufe0f"));
        // An emoji presentation character becomes one cell wide with U+FE0E.
        assertEquals(2, UnicodeWidth.strWidth("\u2615"));
        assertEquals(1, UnicodeWidth.strWidth("\u2615\ufe0e"));
        assertEquals(2, UnicodeWidth.strWidth("\ud83d\ude00\ufe0e"));
        // A keycap sequence.
        assertEquals(2, UnicodeWidth.strWidth("1\ufe0f\u20e3"));
    }

    @Test
    void emojiSequences() {
        // A ZWJ sequence is one emoji.
        assertEquals(2, UnicodeWidth.strWidth("\ud83d\udc68\u200d\ud83d\udc69\u200d\ud83d\udc66"));
        assertEquals(2, UnicodeWidth.strWidth("\u2764\ufe0f\u200d\ud83d\udd25"));
        // A joiner between characters which are not emoji joins nothing.
        assertEquals(2, UnicodeWidth.strWidth("A\u200dB"));
        assertEquals(3, UnicodeWidth.strWidth("\ud83d\udc68\u200dA"));
        // A skin tone modifier is part of the emoji before it.
        assertEquals(2, UnicodeWidth.strWidth("\ud83d\udc4d\ud83c\udffd"));
        assertEquals(2, UnicodeWidth.strWidth(
                "\ud83e\udef1\ud83c\udffc\u200d\ud83e\udef2\ud83c\udffd"));
        // A modifier which does not follow a base is an emoji of its own.
        assertEquals(5, UnicodeWidth.strWidth(
                "\u0644\ud83c\udffe\ud83c\udf34\u200d\ud83d\ude06"));
        // Regional indicators are counted one by one.
        assertEquals(2, UnicodeWidth.strWidth("\ud83c\uddfa\ud83c\uddf8"));
        assertEquals(1, UnicodeWidth.strWidth("\ud83c\uddfa"));
        // A tag sequence is one emoji.
        assertEquals(2, UnicodeWidth.strWidth("\ud83c\udff4\udb40\udc67\udb40\udc62"
                + "\udb40\udc65\udb40\udc6e\udb40\udc67\udb40\udc7f"));
    }

    @Test
    void ligatures() {
        // Arabic lam with alef.
        assertEquals(1, UnicodeWidth.strWidth("\u0644\u0627"));
        assertEquals(2, UnicodeWidth.strWidth("\u0644\u0628"));
        // A Khmer coeng and the consonant after it.
        assertEquals(0, UnicodeWidth.strWidth("\u17d2\u1780"));
        assertEquals(1, UnicodeWidth.strWidth("\u1780"));
        // Lisu letters with a tone letter.
        assertEquals(1, UnicodeWidth.strWidth("\ua4f8\ua4fc"));
        assertEquals(2, UnicodeWidth.strWidth("\ua4f8\ua4f9"));
    }

    @Test
    void zeroWidthSpaceIsRecognised() {
        assertEquals(true, UnicodeWidth.isZeroWidthSpace(0x200B));
        assertEquals(false, UnicodeWidth.isZeroWidthSpace(0x200C));
    }
}
