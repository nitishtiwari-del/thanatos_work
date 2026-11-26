// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.command;

import java.util.List;

import org.html2text.render.RichAnnotation;

/**
 * The colour maps the protocol can name: the library's own tests' tags and the
 * html2text-cli program's terminal escape sequences.
 */
enum ColourMap {
    /** The colour map of the library's tests (src/tests.rs). */
    TEST {
        @Override
        String apply(List<RichAnnotation> annotations, String s) {
            String open = "";
            String close = "";
            String bgOpen = "";
            String bgClose = "";
            for (RichAnnotation ann : annotations) {
                if (ann.colour() != null) {
                    String tag = tagFor(ann.colour());
                    open = "<" + tag + ">";
                    close = "</" + tag + ">";
                } else if (ann.bgColour() != null) {
                    String tag = bgTagFor(ann.bgColour());
                    bgOpen = "<" + tag + ">";
                    bgClose = "</" + tag + ">";
                }
            }
            return bgOpen + open + s + close + bgClose;
        }

        private String tagFor(org.html2text.Colour c) {
            if (c.r == 0xff && c.g == 0 && c.b == 0) {
                return "R";
            }
            if (c.r == 0xff && c.g == 0xff && c.b == 0xff) {
                return "W";
            }
            if (c.r == 0 && c.g == 0xff && c.b == 0) {
                return "G";
            }
            if (c.r == 0 && c.g == 0 && c.b == 0xff) {
                return "B";
            }
            return "?";
        }

        private String bgTagFor(org.html2text.Colour c) {
            if (c.r == 0xff && c.g == 0 && c.b == 0) {
                return "r";
            }
            if (c.r == 0 && c.g == 0xff && c.b == 0) {
                return "g";
            }
            return ".";
        }
    },
    /** The html2text-cli program's default colour map (termion sequences). */
    TERMINAL {
        @Override
        String apply(List<RichAnnotation> annotations, String s) {
            return CliProgram.defaultColourMap(annotations, s, true, false);
        }
    };

    /** Map a text span with its annotations to the output text. */
    abstract String apply(List<RichAnnotation> annotations, String s);
}
