// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

import html2text.tree.RenderNode;

/**
 * The structure of an HTML document which can be rendered using a
 * {@link html2text.render.TextDecorator}.
 */
public final class RenderTree {

    private final RenderNode root;

    /**
     * Creates a render tree with the given root node.
     *
     * @param root the root of the tree
     */
    public RenderTree(RenderNode root) {
        this.root = root;
    }

    /**
     * Returns the root of the tree.
     *
     * @return the root node
     */
    public RenderNode root() {
        return root;
    }
}
