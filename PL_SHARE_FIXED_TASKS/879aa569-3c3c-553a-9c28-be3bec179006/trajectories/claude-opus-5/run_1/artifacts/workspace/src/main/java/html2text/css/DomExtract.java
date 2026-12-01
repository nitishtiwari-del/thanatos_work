// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Deque;
import java.util.List;

import html2text.Html2TextException;
import html2text.dom.DomNode;

/** Extraction of the stylesheets a document carries in its {@code <style>} elements. */
public final class DomExtract {

    private DomExtract() {
    }

    /**
     * Extracts the document's own stylesheet.
     *
     * <p>The text of every {@code <style>} element is collected in document order and parsed as
     * author CSS; CSS which cannot be parsed is ignored.
     *
     * @param document the document to extract from
     * @return the style data of the document
     * @throws Html2TextException if the style data cannot be built
     */
    public static StyleData domToStylesheet(DomNode document) throws Html2TextException {
        List<String> sources = new ArrayList<>();
        Deque<DomNode> stack = new ArrayDeque<>();
        stack.push(document);
        while (!stack.isEmpty()) {
            DomNode node = stack.pop();
            if (node.kind() == DomNode.Kind.COMMENT) {
                continue;
            }
            if (node.isHtmlElement("style")) {
                // Assume just a flat text node.
                StringBuilder text = new StringBuilder();
                for (DomNode child : node.children()) {
                    if (child.kind() == DomNode.Kind.TEXT) {
                        text.append(child.text());
                    }
                }
                sources.add(text.toString());
                continue;
            }
            if (node.kind() == DomNode.Kind.TEXT) {
                continue;
            }
            List<DomNode> children = node.children();
            for (int i = children.size() - 1; i >= 0; i--) {
                stack.push(children.get(i));
            }
        }

        StyleData result = new StyleData();
        for (String css : sources) {
            result.addAuthorCss(css);
        }
        return result;
    }
}
