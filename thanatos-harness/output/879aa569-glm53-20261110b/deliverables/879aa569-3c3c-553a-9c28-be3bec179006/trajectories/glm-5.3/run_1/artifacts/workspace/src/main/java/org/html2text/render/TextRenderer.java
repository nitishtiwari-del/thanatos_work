// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.render;

import java.util.ArrayList;
import java.util.List;

import org.html2text.Html2TextError;
import org.html2text.RustPanic;

/**
 * Context to use during rendering: gives access to a renderer, and can push
 * new ones for nested structures.
 */
public final class TextRenderer<A> {
    private final List<SubRenderer<A>> subrender = new ArrayList<>();
    /** The collected link targets, in order. */
    public final List<String> links = new ArrayList<>();
    /** The current table nesting depth. */
    public int tableDepth;

    /** Construct a new stack of renderers with the given base. */
    public TextRenderer(SubRenderer<A> subrenderer) {
        subrender.add(subrenderer);
    }

    /** The current (top) renderer. */
    public SubRenderer<A> top() {
        if (subrender.isEmpty()) {
            throw RustPanic.of("Underflow in renderer stack");
        }
        return subrender.get(subrender.size() - 1);
    }

    /** Add a link to the global link collection, and start it in the renderer. */
    public void startLink(String target) throws Html2TextError {
        links.add(target);
        top().startLink(target);
    }

    /** Finish a hyperlink started earlier, adding a footnote if configured. */
    public void endLink() throws Html2TextError {
        top().endLink();
        if (top().options.includeLinkFootnotes) {
            long footnoteNum = links.size();
            top().addInlineText("[" + footnoteNum + "]");
        }
    }

    /** Push a new builder onto the stack. */
    public void push(SubRenderer<A> builder) {
        subrender.add(builder);
    }

    /** Pop off the top builder and return it. */
    public SubRenderer<A> pop() {
        if (subrender.isEmpty()) {
            throw RustPanic.of("Attempt to pop a subrender from empty stack");
        }
        return subrender.remove(subrender.size() - 1);
    }

    /** Pop off the only builder and return it. */
    public SubRenderer<A> intoInner() {
        if (subrender.size() != 1) {
            throw RustPanic.of("assertion `left == right` failed\n  left: "
                    + subrender.size() + "\n right: 1");
        }
        return subrender.remove(0);
    }
}
