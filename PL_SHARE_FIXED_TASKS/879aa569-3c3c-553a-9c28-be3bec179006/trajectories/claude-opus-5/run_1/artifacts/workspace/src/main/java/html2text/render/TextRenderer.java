// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import java.util.ArrayList;
import java.util.List;

import html2text.Html2TextException;
import html2text.Panic;

/**
 * The stack of renderers used while walking the render tree.
 *
 * <p>Nested structures (list items, quotes, table cells) are rendered into a renderer of their
 * own, which is pushed onto the stack while its contents are rendered and popped off to be
 * appended to its parent.
 */
public final class TextRenderer {

    private final List<SubRenderer> stack = new ArrayList<>();
    private final List<String> links = new ArrayList<>();
    private long tableDepth;

    /**
     * Constructs a stack with one renderer on it.
     *
     * @param renderer the renderer to start with
     */
    public TextRenderer(SubRenderer renderer) {
        stack.add(renderer);
    }

    /**
     * Returns the renderer on the top of the stack.
     *
     * @return the current renderer
     */
    public SubRenderer current() {
        if (stack.isEmpty()) {
            throw new Panic("Underflow in renderer stack");
        }
        return stack.get(stack.size() - 1);
    }

    /**
     * Returns how deeply tables are nested at this point.
     *
     * @return the table depth
     */
    public long tableDepth() {
        return tableDepth;
    }

    /** Records the start of a table. */
    public void enterTable() {
        tableDepth++;
    }

    /** Records the end of a table. */
    public void leaveTable() {
        tableDepth--;
    }

    /**
     * Starts a link, adding it to the collection of links of the document.
     *
     * @param target the target of the link
     * @throws Html2TextException if the text does not fit
     */
    public void startLink(String target) throws Html2TextException {
        links.add(target);
        current().startLink(target);
    }

    /**
     * Finishes a link, adding a footnote reference if those are enabled.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void endLink() throws Html2TextException {
        current().endLink();
        if (current().options().includeLinkFootnotes) {
            current().addInlineText("[" + links.size() + "]");
        }
    }

    /**
     * Pushes a new renderer onto the stack.
     *
     * @param renderer the renderer to push
     */
    public void push(SubRenderer renderer) {
        stack.add(renderer);
    }

    /**
     * Pops the top renderer off the stack and returns it.
     *
     * @return the renderer which was on top
     */
    public SubRenderer pop() {
        if (stack.isEmpty()) {
            throw new Panic("Attempt to pop a subrender from empty stack");
        }
        return stack.remove(stack.size() - 1);
    }

    /**
     * Returns the only renderer on the stack, which must be the last one.
     *
     * @return the renderer
     */
    public SubRenderer intoInner() {
        if (stack.size() != 1) {
            throw new Panic("assertion `left == right` failed\n  left: " + stack.size()
                    + "\n right: 1");
        }
        return stack.remove(0);
    }

    /**
     * Returns the targets of the links of the document, in order.
     *
     * @return the link targets
     */
    public List<String> links() {
        return links;
    }
}
