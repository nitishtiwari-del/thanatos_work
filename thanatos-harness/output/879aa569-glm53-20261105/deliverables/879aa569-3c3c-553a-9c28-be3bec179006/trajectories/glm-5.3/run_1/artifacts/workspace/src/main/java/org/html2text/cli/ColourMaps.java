package org.html2text.cli;

import java.util.List;

import org.html2text.render.RichAnnotation;

/** The colour maps used to turn annotated text into terminal escapes. */
public final class ColourMaps {
    private ColourMaps() {
    }

    /**
     * The colour map of the html2text command line program: terminal escape
     * sequences for each annotation.
     *
     * @param useCssColours whether CSS colour annotations are used
     * @param noDefaultColours whether the default colours are suppressed
     */
    public static String defaultColourMap(List<RichAnnotation> annotations, String s,
            boolean useCssColours, boolean noDefaultColours) {
        // Explicit CSS colours override any other colours
        boolean haveExplicitColour = noDefaultColours;
        List<String> start = new java.util.ArrayList<>();
        List<String> finish = new java.util.ArrayList<>();
        for (RichAnnotation annotation : annotations) {
            if (annotation instanceof RichAnnotation.Link) {
                start.add("\u001b[4m");
                finish.add("\u001b[m");
            } else if (annotation instanceof RichAnnotation.Image) {
                if (!haveExplicitColour) {
                    start.add(FG_BLUE);
                    finish.add(FG_RESET);
                }
            } else if (annotation instanceof RichAnnotation.Emphasis) {
                start.add("\u001b[1m");
                finish.add("\u001b[m");
            } else if (annotation instanceof RichAnnotation.Strong) {
                if (!haveExplicitColour) {
                    start.add("\u001b[38;5;11m");
                    finish.add(FG_RESET);
                }
            } else if (annotation instanceof RichAnnotation.Strikeout) {
                if (!haveExplicitColour) {
                    start.add("\u001b[38;5;8m");
                    finish.add(FG_RESET);
                }
            } else if (annotation instanceof RichAnnotation.Code) {
                if (!haveExplicitColour) {
                    start.add(FG_BLUE);
                    finish.add(FG_RESET);
                }
            } else if (annotation instanceof RichAnnotation.Preformat) {
                if (!haveExplicitColour) {
                    start.add(FG_BLUE);
                    finish.add(FG_RESET);
                }
            } else if (annotation instanceof RichAnnotation.Colour c) {
                if (useCssColours) {
                    org.html2text.Colour colour = c.colour();
                    start.add(String.format("\u001b[38;2;%d;%d;%dm", colour.r(), colour.g(),
                            colour.b()));
                    finish.add(FG_RESET);
                    haveExplicitColour = true;
                }
            } else if (annotation instanceof RichAnnotation.BgColour c) {
                if (useCssColours) {
                    org.html2text.Colour colour = c.colour();
                    start.add(String.format("\u001b[48;2;%d;%d;%dm", colour.r(), colour.g(),
                            colour.b()));
                    finish.add("\u001b[49m");
                }
            }
        }
        // Reverse the finish sequences
        java.util.Collections.reverse(finish);
        StringBuilder result = new StringBuilder();
        for (String seq : start) {
            result.append(seq);
        }
        result.append(s);
        for (String seq : finish) {
            result.append(seq);
        }
        return result.toString();
    }

    private static final String FG_BLUE = "\u001b[38;5;4m";
    private static final String FG_RESET = "\u001b[39m";

    /**
     * The colour map of the library's own tests: simple tags standing in for
     * the colours.  The tags of the last colour and last background colour
     * annotation win.
     */
    public static String testColourMap(List<RichAnnotation> annotations, String s) {
        String[] tags = { "", "" };
        String[] bgtags = { "", "" };
        for (RichAnnotation ann : annotations) {
            if (ann instanceof RichAnnotation.Colour c) {
                org.html2text.Colour colour = c.colour();
                if (colour.r() == 0xff && colour.g() == 0 && colour.b() == 0) {
                    tags[0] = "<R>";
                    tags[1] = "</R>";
                } else if (colour.r() == 0xff && colour.g() == 0xff && colour.b() == 0xff) {
                    tags[0] = "<W>";
                    tags[1] = "</W>";
                } else if (colour.r() == 0 && colour.g() == 0xff && colour.b() == 0) {
                    tags[0] = "<G>";
                    tags[1] = "</G>";
                } else if (colour.r() == 0 && colour.g() == 0 && colour.b() == 0xff) {
                    tags[0] = "<B>";
                    tags[1] = "</B>";
                } else {
                    tags[0] = "<?>";
                    tags[1] = "</?>";
                }
            } else if (ann instanceof RichAnnotation.BgColour c) {
                org.html2text.Colour colour = c.colour();
                if (colour.r() == 0xff && colour.g() == 0 && colour.b() == 0) {
                    bgtags[0] = "<r>";
                    bgtags[1] = "</r>";
                } else if (colour.r() == 0 && colour.g() == 0xff && colour.b() == 0) {
                    bgtags[0] = "<g>";
                    bgtags[1] = "</g>";
                } else {
                    bgtags[0] = "<.>";
                    bgtags[1] = "</.>";
                }
            }
        }
        return bgtags[0] + tags[0] + s + tags[1] + bgtags[1];
    }
}
