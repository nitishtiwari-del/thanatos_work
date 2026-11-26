package org.html2text.render;

import java.util.ArrayList;
import java.util.List;

import org.html2text.Colour;
import org.html2text.HtmlError;
import org.html2text.WhiteSpace;

/**
 * A stack of sub renderers, with the links collected along the way.  The
 * renderer at the top of the stack is the one text is currently added to.
 *
 * @param <A> the annotation type of the decorator
 */
public final class TextRenderer<A> {
    private final List<SubRenderer<A>> subrender = new ArrayList<>();
    private final List<String> links = new ArrayList<>();
    /** The current nesting depth of tables. */
    public int tableDepth;

    /** A new renderer stack with the given renderer at the bottom. */
    public TextRenderer(SubRenderer<A> subrenderer) {
        subrender.add(subrenderer);
    }

    /** The renderer text is currently added to. */
    public SubRenderer<A> current() {
        if (subrender.isEmpty()) {
            throw new org.html2text.RustPanic("Underflow in renderer stack");
        }
        return subrender.get(subrender.size() - 1);
    }

    /** Add a link to the global link collection, and start it. */
    public void startLink(String target) throws HtmlError {
        links.add(target);
        current().startLink(target);
    }

    /** End a link started earlier, adding its footnote number if enabled. */
    public void endLink() throws HtmlError {
        current().endLink();
        if (current().options.includeLinkFootnotes) {
            int footnoteNum = links.size();
            current().addInlineText("[" + footnoteNum + "]");
        }
    }

    /** Push a new builder onto the stack. */
    public void push(SubRenderer<A> builder) {
        subrender.add(builder);
    }

    /** Pop off the top builder and return it. */
    public SubRenderer<A> pop() {
        if (subrender.isEmpty()) {
            throw new org.html2text.RustPanic("Attempt to pop a subrender from empty stack");
        }
        return subrender.remove(subrender.size() - 1);
    }

    /** The links collected so far. */
    public List<String> links() {
        return links;
    }

    /** Lay out the links as footnote lines, and flush them to the output. */
    public void finaliseLinks() throws HtmlError {
        List<TaggedLine<A>> lines = current().finalise(links);
        if (!lines.isEmpty()) {
            current().startBlock();
            current().fmtLinks(lines);
        }
    }

    /** The current renderer, popped off the stack. */
    public SubRenderer<A> intoInner() {
        if (subrender.size() != 1) {
            throw new org.html2text.RustPanic("assertion failed: self.subrender.len() == 1");
        }
        return subrender.remove(subrender.size() - 1);
    }

    // The following methods operate on the current sub renderer.

    /** Add some inline text to the current renderer. */
    public void addInlineText(String text) throws HtmlError {
        current().addInlineText(text);
    }

    /** Start a block in the current renderer. */
    public void startBlock() throws HtmlError {
        current().startBlock();
    }

    /** Mark the end of a block in the current renderer. */
    public void endBlock() {
        current().endBlock();
    }

    /** Start a table in the current renderer. */
    public void startTable() throws HtmlError {
        current().startTable();
    }

    /** Start a new line in the current renderer, if necessary. */
    public void newLine() throws HtmlError {
        current().newLine();
    }

    /** Start a new line in the current renderer. */
    public void newLineHard() throws HtmlError {
        current().newLineHard();
    }

    /** Add a horizontal border of the current renderer's width. */
    public void addHorizontalBorder() throws HtmlError {
        current().addHorizontalBorder();
    }

    /** Add a horizontal border of the given width. */
    public void addHorizontalBorderWidth(int width) throws HtmlError {
        current().addHorizontalBorderWidth(width);
    }

    /** The width left in the current renderer after the given prefix. */
    public int widthMinus(int prefixLen, int minWidth) throws HtmlError {
        return current().widthMinus(prefixLen, minWidth);
    }

    /** The current renderer's width. */
    public int width() {
        return current().width();
    }

    /** The current renderer's options. */
    public RenderOptions options() {
        return current().options;
    }

    /** Create a sub renderer for a nested block in the current renderer. */
    public SubRenderer<A> newSubRenderer(int width) {
        return current().newSubRenderer(width);
    }

    /** Push a white-space mode in the current renderer. */
    public void pushWs(WhiteSpace ws) {
        current().pushWs(ws);
    }

    /** Pop the current white-space mode. */
    public void popWs() {
        current().popWs();
    }

    /** Begin a preformatted block in the current renderer. */
    public void pushPreformat() {
        current().pushPreformat();
    }

    /** End a preformatted block in the current renderer. */
    public void popPreformat() {
        current().popPreformat();
    }

    /** Start an emphasised region in the current renderer. */
    public void startEmphasis() throws HtmlError {
        current().startEmphasis();
    }

    /** Finish emphasised text in the current renderer. */
    public void endEmphasis() throws HtmlError {
        current().endEmphasis();
    }

    /** Start a strong region in the current renderer. */
    public void startStrong() throws HtmlError {
        current().startStrong();
    }

    /** Finish strong text in the current renderer. */
    public void endStrong() throws HtmlError {
        current().endStrong();
    }

    /** Start a strikeout region in the current renderer. */
    public void startStrikeout() throws HtmlError {
        current().startStrikeout();
    }

    /** Finish strikeout text in the current renderer. */
    public void endStrikeout() throws HtmlError {
        current().endStrikeout();
    }

    /** Start a code region in the current renderer. */
    public void startCode() throws HtmlError {
        current().startCode();
    }

    /** End a code region in the current renderer. */
    public void endCode() throws HtmlError {
        current().endCode();
    }

    /** Add an image to the current renderer. */
    public void addImage(String src, String title) throws HtmlError {
        current().addImage(src, title);
    }

    /** The header prefix of the given level. */
    public String headerPrefix(int level) {
        return current().headerPrefix(level);
    }

    /** The quote prefix of the current renderer's decorator. */
    public String quotePrefix() {
        return current().quotePrefix();
    }

    /** The unordered list item prefix. */
    public String unorderedItemPrefix() {
        return current().unorderedItemPrefix();
    }

    /** The ordered list item prefix for the given number. */
    public String orderedItemPrefix(long i) {
        return current().orderedItemPrefix(i);
    }

    /** Record the start of a named HTML fragment. */
    public void recordFragStart(String fragname) {
        current().recordFragStart(fragname);
    }

    /** Push a foreground colour. */
    public void pushColour(Colour colour) {
        current().pushColour(colour);
    }

    /** Pop the last foreground colour. */
    public void popColour() {
        current().popColour();
    }

    /** Push a background colour. */
    public void pushBgcolour(Colour colour) {
        current().pushBgcolour(colour);
    }

    /** Pop the last background colour. */
    public void popBgcolour() {
        current().popBgcolour();
    }

    /** Start a section of superscript text. */
    public void startSuperscript() throws HtmlError {
        current().startSuperscript();
    }

    /** End a section of superscript text. */
    public void endSuperscript() throws HtmlError {
        current().endSuperscript();
    }

    /** Append a sub renderer with the given prefixes for each line. */
    public void appendSubrender(SubRenderer<A> other, java.util.Iterator<String> prefixes)
            throws HtmlError {
        current().appendSubrender(other, prefixes);
    }

    /** Append a row of table cells side by side, with borders. */
    public void appendColumnsWithBorders(List<SubRenderer.Column<A>> cols, boolean collapse)
            throws HtmlError {
        current().appendColumnsWithBorders(cols, collapse);
    }

    /** Append a set of sub renderers joined vertically. */
    public void appendVertRow(List<SubRenderer<A>> cols) throws HtmlError {
        current().appendVertRow(cols);
    }
}
