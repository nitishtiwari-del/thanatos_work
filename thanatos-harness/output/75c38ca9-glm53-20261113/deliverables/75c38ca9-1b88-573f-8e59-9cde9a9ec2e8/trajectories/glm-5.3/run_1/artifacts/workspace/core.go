package markdown2

import (
	"github.com/trentm/python-markdown2/pyre"
)

const (
	htmlRemovedText       = "{(#HTML#)}"
	htmlRemovedTextCompat = "[HTML_REMOVED]"
)

// aNofollowOrBlankLinksRe mirrors the original's class attribute
// _a_nofollow_or_blank_links.
var aNofollowOrBlankLinksRe = pyre.MustCompile(`
        <(a)
        (
            [^>]*
            href=   # href is required
            ['"]?   # HTML5 attribute values do not have to be quoted
            [^#'"]  # We don't want to match href values that start with # (like footnotes)
        )
        `, pyre.IgnoreCase|pyre.Verbose)

const (
	voidTags  = `area|base|br|col|embed|hr|img|input|link|meta|param|source|track|wbr`
	html5Tags = `|address|article|aside|canvas|figcaption|figure|footer|header|main|nav|section|video`

	blockTagsA = `blockquote|body|dd|del|div|dl|dt|fieldset|form|h[1-6]|head|hr|html|iframe|ins|li|math|noscript|ol|p|pre|script|style|table|tfoot|ul` + html5Tags
	blockTagsB = `blockquote|div|dl|fieldset|form|h[1-6]|head|iframe|math|noscript|ol|p|pre|script|style|table|ul` + html5Tags
	spanTags   = `a|abbr|acronym|b|bdo|big|br|button|cite|code|dfn|em|i|img|input|kbd|label|map|object|output|q|samp|script|select|small|span|strong|sub|sup|textarea|time|tt|var`
)

var (
	ampersandRe        = pyre.MustCompile(`&(?!#?[xX]?(?:[0-9a-fA-F]+|\w+);)`, 0)
	escapedAmpersandRe = pyre.MustCompile(`(?:\\\\)*\\&(#?[xX]?(?:[0-9a-fA-F]+|\w+);)`, 0)

	strictTagBlockReA = pyre.MustCompile(`(
            ^
            <(`+blockTagsA+`)
            \b
            (.*\n)*?
            </\2>
            [ \t]*
            (?=\n+|\Z)
        )`, pyre.MultiLine|pyre.Verbose)
	liberalTagBlockRe = pyre.MustCompile(`(
            ^
            <(`+blockTagsB+`)
            \b
            (.*\n)*?
            .*</\2>
            [ \t]*
            (?=\n+|\Z)
        )`, pyre.MultiLine|pyre.Verbose)
	htmlMarkdownAttrRe = pyre.MustCompile(`\s+markdown(?:="1"|='1'|=1)?(?![^\s/>\b])`, 0)

	nakedLtRe     = pyre.MustCompile(`<(?![a-z/?\$!])`, pyre.IgnoreCase)
	nakedGtRe     = pyre.MustCompile(`(?<![a-z0-9?!/'"-])>`, pyre.IgnoreCase)
	isUnescapedRe = pyre.MustCompile(`^((?:\\\\)*(?!\\))`, 0)

	autoLinkRe      = pyre.MustCompile(`<((https?|ftp):[^'">\s]+)>`, pyre.IgnoreCase)
	autoEmailLinkRe = pyre.MustCompile(`<
          (?:mailto:)?
          (
              [-.\w]+
              \@
              [-\w]+(\.[-\w]+)*\.[a-z]+
          )
        >`, pyre.IgnoreCase|pyre.Verbose)

	dataURLRe = pyre.MustCompile(`data:
        (?P<mime>\w+/[\w+\.-]+(?:;\w+=[\w+\.-]+)?)?
        (?P<token>;base64)?
        ,(?P<data>.*)
    `, pyre.Verbose)

	inlineLinkTitle = pyre.MustCompile(`(
              [ \t]+
              (['"])
              (?P<title>.*?)
              \2
            )?\)$`, pyre.Verbose|pyre.DotAll)

	tailOfReferenceLinkRe = pyre.MustCompile(`
          [ ]?
          (?:\n[ ]*)?
          \[
            (?P<id>[^\[\]]*?)
          \]
        `, pyre.Verbose|pyre.DotAll)

	whitespaceMatchRe  = pyre.MustCompile(`\s*`, 0)
	stripAnglebrackets = pyre.MustCompile(`<(.*)>.*`, 0)

	sortaHTMLTokenizeRe = pyre.MustCompile(`(
            \\*
            (?:
                </?
                (?:\w+)
                (?:
                    \s+
                    [^\s<>"'=/][^<>"'=/]*=
                    (?:"[^"]*?"|'[^']*?'|[^<>"'=/\s]+)
                )*
                \s*/?>
                |
                <[\w~:/?#\[\]@!$&'\(\)*+,;%=\.\\-]+>
                |
                <!--.*?-->
                |
                <\?.*?\?>
            )
        )`, pyre.Verbose)
)

var codeSpanRe = pyre.MustCompile(`(?<!\\)(`+"`"+`+)(?!`+"`"+`)(.+?)(?<!`+"`"+`)\1(?!`+"`"+`)`, pyre.Verbose)

// md5HashPattern matches the placeholders in text.
var md5HashPattern = pyre.MustCompile(`md5-[0-9a-f]{32}`, 0)
