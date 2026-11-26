package sanitize

import (
	"testing"
	"time"
)

func TestNothingToOutput(t *testing.T) {
	assertSanitizedCss(t, "", "")
	assertSanitizedCss(t, "", "/** no CSS here */")
	assertSanitizedCss(t, "", "/* props: disabled; font-weight: bold */")
	assertSanitizedCss(t, "", "position: fixed")
	assertSanitizedCss(t, "", "background: url('javascript:alert%281337%29')")
}

func TestColors(t *testing.T) {
	assertSanitizedCss(t, "color:red", "color: red")
	assertSanitizedCss(t, "background-color:#f00", "background-color: #f00")
	assertSanitizedCss(t, "background:#f00", "background: #f00")
	assertSanitizedCss(t, "color:#f00", "color: #F00")
	assertSanitizedCss(t, "", "color: #F000")
	assertSanitizedCss(t, "color:#ff0000", "color: #ff0000")
	assertSanitizedCss(t, "color:rgb( 255 , 0 , 0 )", "color: rgb(255, 0, 0)")
	assertSanitizedCss(t, "background:rgb( 100% , 0 , 0 )", "background: rgb(100%, 0, 0)")
	assertSanitizedCss(t, "color:rgba( 100% , 0 , 0 , 100% )", "color: RGBA(100%, 0, 0, 100%)")
	assertSanitizedCss(t, "", "color: transparent")
	assertSanitizedCss(t, "", "color: bogus")
	assertSanitizedCss(t, "", "color: expression(alert(1337))")
	assertSanitizedCss(t, "", "color: 000")
	assertSanitizedCss(t, "", "background-color: 000")
	assertSanitizedCss(t, "background:url('pic.jpg#sanitized')", "background: \"pic.jpg\"")
	assertSanitizedCss(t, "background:url('pic.jpg#sanitized')", "background: url(pic.jpg)")
	assertSanitizedCss(t, "", "color:#urlabc")
	assertSanitizedCss(t, "", "color:#urlabcd")
}

func TestFontWeight(t *testing.T) {
	assertSanitizedCss(t, "font-weight:bold", "font-weight: bold")
	assertSanitizedCss(t, "font:bold", "font: bold")
	assertSanitizedCss(t, "font:bolder", "font: Bolder")
	assertSanitizedCss(t, "font-weight:800", "font-weight: 800")
	assertSanitizedCss(t, "", "font-weight: expression(alert(1337))")
	assertSanitizedCss(t, "font:'evil'", "font: 3execute evil")
}

func TestFontStyle(t *testing.T) {
	assertSanitizedCss(t, "font-style:italic", "font-style: Italic")
	assertSanitizedCss(t, "font:italic", "font: italic")
	assertSanitizedCss(t, "font:oblique", "font: Oblique")
	assertSanitizedCss(t, "", "font-style: expression(alert(1337))")
}

func TestFontFace(t *testing.T) {
	assertSanitizedCss(t, "font:'Arial' , 'Helvetica'", "font: Arial, Helvetica")
	assertSanitizedCss(t, "font-family:'Arial' , 'Helvetica' , sans-serif", "Font-family: Arial, Helvetica, sans-serif")
	assertSanitizedCss(t, "font-family:'Monospace' , sans-serif", "Font-family: \"Monospace\", Sans-serif")
	assertSanitizedCss(t, "font:'Arial Bold' , 'Helvetica' , monospace", "FONT: \"Arial Bold\", Helvetica, monospace")
	assertSanitizedCss(t, "font-family:'Arial Bold' , 'Helvetica'", "font-family: \"Arial Bold\", Helvetica")
	assertSanitizedCss(t, "font-family:'Arial Bold' , 'Helvetica'", "font-family: 'Arial Bold', Helvetica")
	assertSanitizedCss(t, "font-family:'evil'", "font-family: 3execute evil")
	assertSanitizedCss(t, "font-family:'Arial Bold' , , , 'Helvetica' , sans-serif", "font-family: 'Arial Bold',,\"\",Helvetica,sans-serif")
	assertSanitizedCss(t, "font:'ChalkboardSE-Light' , 'Helvetica' , monospace", "FONT: \"ChalkboardSE-Light\", Helvetica, monospace")
}

func TestFontFamilyIsIdempotent(t *testing.T) {
	var once string = ("font-family:'WordVisi_MSFontService' , 'Algerian' ," + " 'Algerian_EmbeddedFont' , sans-serif")
	assertSanitizedCss(t, once, ("font-family: WordVisi_MSFontService, Algerian," + " Algerian_EmbeddedFont, sans-serif"))
	assertSanitizedCss(t, once, once)
	assertSanitizedCss(t, "font-family:'Foo.Bar_1'", "font-family: 'Foo.Bar_1'")
	assertSanitizedCss(t, "font-family:'中文字体'", "font-family: '中文字体'")
}

func TestGenericFontFamiliesAreNotQuoted(t *testing.T) {
	assertSanitizedCss(t, "font-family:sans-serif , system-ui , -apple-system", "font-family: sans-serif, system-ui, -apple-system")
	assertSanitizedCss(t, "font-family:ui-serif , ui-sans-serif , ui-monospace , ui-rounded", "font-family: ui-serif, ui-sans-serif, ui-monospace, ui-rounded")
	assertSanitizedCss(t, "font-family:math , emoji , fangsong , cursive , fantasy", "font-family: math, emoji, fangsong, cursive, fantasy")
	assertSanitizedCss(t, "font-family:'BlinkMacSystemFont' , sans-serif", "font-family: BlinkMacSystemFont, sans-serif")
}

func TestFontNamePathsAgree(t *testing.T) {
	assertSanitizedCss(t, "", "font-family: a‮b")
	assertSanitizedCss(t, "", "font-family: 'a‮b'")
	assertSanitizedCss(t, "font-family:'a b'", "font-family: a\ufeffb")
	assertSanitizedCss(t, "", "font-family: 'a\ufeffb'")
	assertSanitizedCss(t, "font-family:'Foo_Bar'", "font-family: Foo_Bar")
	assertSanitizedCss(t, "font-family:'Foo_Bar'", "font-family: 'Foo_Bar'")
}

func TestNonAsciiFontNames(t *testing.T) {
	for _, name := range []string{"Таймс", "Ελληνικά", "中文字体", "맑은고딕", "ヒラギノ", "نسخ", "אלף"} {
		assertSanitizedCss(t, (("font-family:'" + name) + "'"), ("font-family: " + name))
		assertSanitizedCss(t, (("font-family:'" + name) + "'"), (("font-family: '" + name) + "'"))
	}
	for _, name := range []string{"نَس", "देव", "אָל", "บัญ"} {
		assertSanitizedCss(t, "", ("font-family: " + name))
		assertSanitizedCss(t, "", (("font-family: '" + name) + "'"))
	}
	assertSanitizedCss(t, "", "font-family: 𠀀")
	assertSanitizedCss(t, "", "font-family: '𠀀'")
}

func TestQuotedFontNamesCannotBreakOut(t *testing.T) {
	assertSanitizedCss(t, "", "font-family: 'it\\27s'")
	assertSanitizedCss(t, "", "font-family: 'a\\5c b'")
	assertSanitizedCss(t, "", "font-family: 'a\\22 b'")
	assertSanitizedCss(t, "", "font-family: '</style>'")
	assertSanitizedCss(t, "", "font-family: 'a\\a b'")
}

func TestFont(t *testing.T) {
	assertSanitizedCss(t, "font:'Arial' 12pt bold oblique", "font: Arial 12pt bold oblique")
	assertSanitizedCss(t, "font:'Times New Roman' 24px bolder", "font: \"Times New Roman\" 24px bolder")
	assertSanitizedCss(t, "font:24px", "font: 24px")
	assertSanitizedCss(t, "", "font: 24ex\\pression")
	assertSanitizedCss(t, "font:24ex 'pression'", "font: 24ex\x00pression")
	assertSanitizedCss(t, "", "font: expression(arial)")
	assertSanitizedCss(t, "", "font: rgb(\"expression(alert(1337))//\")")
	assertSanitizedCss(t, "font-size:smaller", "font-size: smaller")
	assertSanitizedCss(t, "font:smaller", "font: smaller")
	assertSanitizedCss(t, "font:'ChalkboardSE-Light'", "font: 'ChalkboardSE-Light'")
	assertSanitizedCss(t, "", "font: '---")
}

func TestBidiAndAlignmentAttributes(t *testing.T) {
	assertSanitizedCss(t, "text-align:left;unicode-bidi:embed;direction:ltr", "Text-align: left; Unicode-bidi: Embed; Direction: LTR;")
	assertSanitizedCss(t, "", "text-align:expression(left())")
	assertSanitizedCss(t, "", "text-align: bogus")
	assertSanitizedCss(t, "unicode-bidi:embed", "unicode-bidi:embed")
	assertSanitizedCss(t, "", "unicode-bidi:expression(embed)")
	assertSanitizedCss(t, "", "unicode-bidi:bogus")
	assertSanitizedCss(t, "", "direction:expression(ltr())")
}

func TestTextDecoration(t *testing.T) {
	assertSanitizedCss(t, "text-decoration:underline", "Text-Decoration: Underline")
	assertSanitizedCss(t, "text-decoration:overline", "text-decoration: overline")
	assertSanitizedCss(t, "text-decoration:line-through", "text-decoration: line-through")
	assertSanitizedCss(t, "", "text-decoration: expression(document.location=42)")
}

func TestBoxProperties(t *testing.T) {
	assertSanitizedCss(t, "height:0", "height:0")
	assertSanitizedCss(t, "width:0", "width:0")
	assertSanitizedCss(t, "width:20px", "width:20px")
	assertSanitizedCss(t, "width:20", "width:20")
	assertSanitizedCss(t, "width:100%", "width:100%")
	assertSanitizedCss(t, "height:6in", "height:6in")
	assertSanitizedCss(t, "", "width:-20")
	assertSanitizedCss(t, "", "width:url('foo')")
	assertSanitizedCss(t, "", "height:6fixed")
	assertSanitizedCss(t, "margin:2 2 2 2", "margin:2 2 2 2")
	assertSanitizedCss(t, "margin:2 2 2", "margin:2 2 2")
	assertSanitizedCss(t, "padding:2 2", "padding:2 2")
	assertSanitizedCss(t, "margin:2", "margin:2")
	assertSanitizedCss(t, "margin:2px 4px 6px 8px", "margin:2px 4px 6px 8px")
	assertSanitizedCss(t, "padding:0 4px 6px", "padding:0 4px 6px")
	assertSanitizedCss(t, "margin:2px 4px 6px 4px", "margin:2px 4px 6px 4px")
	assertSanitizedCss(t, "margin:0 4px", "margin:0 4px")
	assertSanitizedCss(t, "margin:0 4px", "margin:0 4 px")
	assertSanitizedCss(t, "padding-left:4px", "padding-left:4px")
	assertSanitizedCss(t, "padding-left:0.4em;padding-top:2px;margin-bottom:3px", "padding-left:0.4em;padding-top:2px;margin-bottom:3px")
	assertSanitizedCss(t, "padding:0 1em 0.5in 1.5cm", "padding:00. 1EM +00.5 In 1.50cm")
	assertSanitizedCss(t, "margin:1em;margin-top:0.25em", "margin:1em; margin-top:.25em")
}

func TestCalc(t *testing.T) {
	assertSanitizedCss(t, "width:calc( 100% - 20px )", "width: calc(100% - 20px)")
	assertSanitizedCss(t, "min-width:calc( 100% - 20px )", "min-width: calc(100% - 20px)")
	assertSanitizedCss(t, "max-width:calc( 100% - 20px )", "max-width: calc(100% - 20px)")
	assertSanitizedCss(t, "height:calc( 100% - 20px )", "height: calc(100% - 20px)")
	assertSanitizedCss(t, "min-height:calc( 100% - 20px )", "min-height: calc(100% - 20px)")
	assertSanitizedCss(t, "max-height:calc( 100% - 20px )", "max-height: calc(100% - 20px)")
	assertSanitizedCss(t, "width:calc( 2 * 1em + 10px )", "width: calc(2 * 1em + 10px)")
	assertSanitizedCss(t, "width:calc( ( 100% - 20px ) / 2 )", "width: calc((100% - 20px) / 2)")
	assertSanitizedCss(t, "width:calc( -1 * 20px + 100% )", "width: CALC(-1 * 20px + 100%)")
	assertSanitizedCss(t, "width:calc( 100% - 20px ) !important", "width: calc(100% - 20px) !important")
	assertSanitizedCss(t, "width:calc( 100% - 20px );color:red", "width: calc(100% - 20px); color: red")
	assertSanitizedCss(t, "width:calc( 100% - 20px )", "width: calc(100%/*a*/-/*b*/20px")
	assertSanitizedCss(t, "width:calc( 100% - 20px )", "width: calc(100% - 20px))")
	assertSanitizedCss(t, "width:calc( )", "width: calc(expression(alert(1337)))")
	assertSanitizedCss(t, "width:calc( )", "width: calc(url('//evil.org/x'))")
	assertSanitizedCss(t, "width:calc( )", "width: calc(\"//evil.org/x\")")
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - var(--x))")
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - attr(data-x px))")
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - env(safe-area-inset-left))")
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - rgb(0, 0, 0))")
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - #fff)")
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - auto)")
	assertSanitizedCss(t, "", "margin: calc(100% - 20px)")
	assertSanitizedCss(t, "", "padding-left: calc(100% - 20px)")
	assertSanitizedCss(t, "", "font-size: calc(1em + 2px)")
	assertSanitizedCss(t, "", "border-width: calc(1px + 1px)")
	assertSanitizedCss(t, "margin:20px", "margin: calc(100% - 20px) 20px")
	assertSanitizedCss(t, "width:100% 20px", "width: 100% - 20px")
	assertSanitizedCss(t, "width:20px", "width: (20px)")
}

func TestCalcRequiresOptIn(t *testing.T) {
	var widthOnly CssSchema = jCssSchemaOf([]string{"width"}...)
	assertSanitizedCssWithSchema(t, widthOnly, "width:20px", "width: 20px")
	assertSanitizedCssWithSchema(t, widthOnly, "", "width: calc(100% - 20px)")
	var widthAndCalc CssSchema = jCssSchemaOf([]string{"width", "calc()"}...)
	assertSanitizedCssWithSchema(t, widthAndCalc, "width:calc( 100% - 20px )", "width: calc(100% - 20px)")
}

func TestLongUrls(t *testing.T) {
	var longUrl string = (((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((("" + "background-image:url(data:image/gif;base64,") + "R0lGODlhMgCaAPf/AO5ZOuRpTfXSyvro5Pz08uCEb+ShkeummPOMdPOqmdZdQvbEud1") + "UNuqmlvqbhchNMfnTyvXPxu6pmtFkTeJ6Y9JxXPR8YNRSNvyunP3Mwd1zW+iCau9dPt") + "BOMe69sutwVPGGbuFcPvmRefqAZuhiQ/rJv9pFJf3h2up0WttCItmBbv3r5/26q/bc1") + "v3XzvHOx8tML/nf2cpAI+hfQf3GufVbOvyrmvCkk/7r5vnm4t+BbPism/apmN9DI+hN") + "LrkrD/x4V98+HeFBIPt0U/x2VflaOfdwT/lzUvhYN/p2VfhWNd47Gvx5WPtyUflcO+J") + "EI/VsS/FjQvRpSPtwT/tuTebm5vpmRfppSPlePeRIJ8XFxdRQNPpsS8I9IYyMjOhQL+") + "xYN+ZMK/liQflgP+1dO+pUM//188RBJZGRkff39/718vFZOcA/JtVXO8VEKPvVzeuhk") + "Pynk/ermsdHK/7Yz/ehjvi2p9Z4ZPre2NRDJPVkRPzz8d9NLdR1YNM2F/SkksBBKOdX") + "OfaHbdhsVPFbO81cQs1UOO2HcPNTM/708dd7Zt1GJuFRMd1JKfBiQvyNcuF1XfqOd+6") + "gj+SDbPuJb/re1/TUzeReP+mHce1zWeOdjthYPOaSgO2LdOyllPFzWPezpPe7rfVzVO") + "6Hb/vz8f7f2eGJdOKMee54XeBiR/Z5XeNlSfyVfPJtT++ikf7i3POrnPGun9+VhOVSM") + "vzo499/as1EJup5YPvUy+abi+tjRPNrS91aPfCCafyxn/SCaNVZPeu7r+B+ad1WOOuy") + "pOm3rPt6W/OikPvq5vCmlt6Qf/ygivp2V/OTfPrb1eKfkP7Z0OyBaeibiuieju+ciu2") + "ejeKCbOatn+2YhOFVN+eRfedWNvWplvLRyuF4Xs5kTdlOL+3Eu+1mR/zp5fzq5dVMLt") + "JTOPvDtvKgjvy1pe9yVchFKeafj+WYh/nBs/HIvv3Ctd9YONdVOM5BI8pXP/jUzOqKd") + "OiMd9toUN1iSONuU8HBwYmJifX19f///////yH/C1hNUCBEYXRhWE1QPD94cGFja2V0") + "IGJlZ2luPSLvu78iIGlkPSJXNU0wTXBDZWhpSHpyZVN6TlRjemtjOWQiPz4gPHg6eG1") + "wbWV0YSB4bWxuczp4PSJhZG9iZTpuczptZXRhLyIgeDp4bXB0az0iQWRvYmUgWE1QIE") + "NvcmUgNS4wLWMwNjEgNjQuMTQwOTQ5LCAyMDEwLzEyLzA3LTEwOjU3OjAxICAgICAgI") + "CAiPiA8cmRmOlJERiB4bWxuczpyZGY9Imh0dHA6Ly93d3cudzMub3JnLzE5OTkvMDIv") + "MjItcmRmLXN5bnRheC1ucyMiPiA8cmRmOkRlc2NyaXB0aW9uIHJkZjphYm91dD0iIiB") + "4bWxuczp4bXBNTT0iaHR0cDovL25zLmFkb2JlLmNvbS94YXAvMS4wL21tLyIgeG1sbn") + "M6c3RSZWY9Imh0dHA6Ly9ucy5hZG9iZS5jb20veGFwLzEuMC9zVHlwZS9SZXNvdXJjZ") + "VJlZiMiIHhtbG5zOnhtcD0iaHR0cDovL25zLmFkb2JlLmNvbS94YXAvMS4wLyIgeG1w") + "TU06T3JpZ2luYWxEb2N1bWVudElEPSJ4bXAuZGlkOkEyRDgxODE2MkMyMDY4MTE4NzF") + "GRDNDMzU5QkE3OTE3IiB4bXBNTTpEb2N1bWVudElEPSJ4bXAuZGlkOkMzMjA1M0I4Qk") + "M4RjExRTBCRDBEQkE0MTlGMTc4MDZGIiB4bXBNTTpJbnN0YW5jZUlEPSJ4bXAuaWlkO") + "jlFQzFFMTZFQkM4RDExRTBCRDBEQkE0MTlGMTc4MDZGIiB4bXA6Q3JlYXRvclRvb2w9") + "IkFkb2JlIFBob3Rvc2hvcCBDUzUuMSBNYWNpbnRvc2giPiA8eG1wTU06RGVyaXZlZEZ") + "yb20gc3RSZWY6aW5zdGFuY2VJRD0ieG1wLmlpZDpDMjFGMUIwQjMyMjA2ODExODcxRk") + "QzQzM1OUJBNzkxNyIgc3RSZWY6ZG9jdW1lbnRJRD0ieG1wLmRpZDpBMkQ4MTgxNjJDM") + "jA2ODExODcxRkQzQzM1OUJBNzkxNyIvPiA8L3JkZjpEZXNjcmlwdGlvbj4gPC9yZGY6") + "UkRGPiA8L3g6eG1wbWV0YT4gPD94cGFja2V0IGVuZD0iciI/PgH//v38+/r5+Pf29fT") + "z8vHw7+7t7Ovq6ejn5uXk4+Lh4N/e3dzb2tnY19bV1NPS0dDPzs3My8rJyMfGxcTDws") + "HAv769vLu6ubi3trW0s7KxsK+urayrqqmop6alpKOioaCfnp2cm5qZmJeWlZSTkpGQj") + "46NjIuKiYiHhoWEg4KBgH9+fXx7enl4d3Z1dHNycXBvbm1sa2ppaGdmZWRjYmFgX15d") + "XFtaWVhXVlVUU1JRUE9OTUxLSklIR0ZFRENCQUA/Pj08Ozo5ODc2NTQzMjEwLy4tLCs") + "qKSgnJiUkIyIhIB8eHRwbGhkYFxYVFBMSERAPDg0MCwoJCAcGBQQDAgEAACH5BAEAAP") + "8ALAAAAAAyAJoAAAj/AP+h8EGwoMGDCBMqXOgDxb8ZUphInEixosWLGDMykTLDB5CPI") + "EOKHEmypEmQBImoXMmypcuXMGOuJDikps2bOHPq3MnTJsEmQJv4G0rUX9CjSJMqXXqU") + "4JSnRaM+nWKMxtBXy6Y8gvZoqtevYL8SpEK2KJWiCsjSMIPNlCUC6lj5u7eLrN27ePO") + "SJcilb1EuaPvSQaZBnAUJGkT487DCTBwulOj4M8OCSxw6vvwxYzH5cV8uBK+IHiq69F") + "Bgoh0MPcHCAgnF7+zFIKArw4kAufxFw+AvBixiODo18IeqNEEryItaKdoGuRUEHgj4I") + "6Aqkr8CIeT422QF0wEX13f4/xvEi1y9A9ob6EF+PDnR5USbW8EQydElaf4aWC/giHcb") + "eGbYkcB12rWhhxkCSJBAAgXMwJ4PYkQYVVEXRIgDHp+IMYI/7Rzijw4c2ODPBf4kIw8") + "1H/IwohgZCJDKBxAcwkGEBI1h4xgTjniBjSMMQBQuF4DwYYgjpuMPBKX4c4qKO44wzl") + "AlDMOBjQRhYaWVW2Sp5RZXYkEIJLUosAUDWACwBQBYBMLlLfgwwMCZalr5pQZbZHMlQ") + "U7kqeeefOq5BgA19LnnGoEK6sQaa+xJUBGMNuroo5BGKumkjRKExKWYZqrpppx26imm") + "PsyAiBKklmrqqaimquqqSiAyw0MMxf8q66yv/lPID7jmquuuvPbq668/FPIPGyGcZOy") + "xyIbAxg9JNOvss9BGK+201DqL6xHYZqvtttx26+232eJqxLjklmvuueimqy65uELhLh") + "Q5vivvvPTWa6+8uEqhb45D6SuFKOes5oAUgrggiL8IJ6xwwrhG4bBZRRnisDtqaKNCN") + "wQEgMB1Mzjs8ccgh+xwww8TBRhREkfxxgCDXIJCA4NsHAw5atQRxS9v+KOGHVHU8YZ4") + "rdihs80e40rG0aSVdsVQDxzdzFB4gPLBMKP4E441LewRTwmVKCCLP95w408LnlwzziQ") + "G+KPP0WTgCsbbyhUFw9tgbFAMKf7s8YGQimz/cYM/cwtjAAT+KPL3BB0MIIABfz+zzd") + "u4liF53ETNIfkfvTBSjjL+aBKNP3cw8oc/c4SSSCxwgO4K6bMk8gI7cMBxBziS4/rF7") + "fz648bttLSwyheZ+KMMBf70wccxuvszzTqcFC+J7l8s8II5+URAAR+34xrG9mHkeMYZ") + "23+QA1ERnEF8H42g488ZsPgTgTP+qFDN+mGIP9QCtjSyPa5Z9N9/FwAMYBf8l4VFTKA") + "CD+iCDLJggi6YIAt5GCA+6CEDGTgwgv0z4De6MA//4eoJIAyhCEcYwhSkoAckFOEJUw") + "hCE4oQV0KIoQxnSMMa2vCGOJQhroLAwx768IdADKIQ/4fYwx8Awg9LSKISl8jEJjrxi") + "VBcgh8AMSxgWfGKWGTDP/6hhX148YtgDKMYx0jGMu5DC1zsR+7WyMY2FqUfXXSjHOc4") + "IS/S8Y5ztCMe97hGPfLxj1HxIyAHKchB/rGQhtwjIhN5x0UyMo/7eOQhIylJRVKyko2") + "8JCYhuclMdpKOjvxkjkIpykBqspS5IyUqh6LKVbYSla8sZSxFOctP1rKTt9xkLjG5y0") + "r2UpJnTMMqc5cGNHbRjGVU4xuRSUY0bvGZ0IymNLe4D2X6ox/7mKY2t8lNblbzmtnsp") + "jjHuc1IhpOc6EznP86pzmiigR/wjKc850nPetrznvxAwz+8UP+FfvjznwANqEAHStCC") + "9qMKXuCHQRfK0Ib6E54OjahE/wnRiVqUoRW9qEYHmtGNevShCv2oSDsqUo2StKQWPSl") + "KJarSlTq0pS7FaEhjOlGY0rSgNr0pR2eq04bmtKcA/SlQQTpUn/K0qAQV6lCVClSm9t") + "SpOoXqTaVKU6rG1KouxepKtYpSfvATqQVF6D7xic9+ArQKZLWnF9oZTX6Y9aD8YKtc2") + "9pPtM71rs90a1zxyte98vWZx2SmYL/oTHRqwZqPhGM6T/lIdoqTsYx0bDchm0jJehOX") + "i8UsOb+py80i1pfj5KxmvflZXoa2tMD0rC3RKVrQsna0oYXtY2U7WdplclMLwqxkMdU") + "Z2MEKtrDofGdahytPfabzqzEVKzqPutV0Mrerzo1qdKc63aou961XJadbnzrO7XK3m9") + "79Lnixa93ukjer15XuctWrXfZ2173ifG5J/TpO5LpUuehMKHH3u1ZxBgQAOw==);")
	assertSanitizedCss(t, "", longUrl)
}

func TestStylingUrls(t *testing.T) {
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", "background-image: \"foo.gif\"")
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", "background-image: 'foo.gif'")
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", "background-image:url(foo.gif)")
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", "background-image : url( foo.gif )")
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", "background-image: url('foo.gif')")
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", "background-image: URL( \"foo.gif\" )")
}

func TestImportant(t *testing.T) {
	assertSanitizedCss(t, "color:blue !important", "color:blue !important")
	assertSanitizedCss(t, "color:red !important", "color:red ! IMPORTANT")
	assertSanitizedCss(t, "color:purple", "color:purple !foo(bar) important")
}

func TestStylingCdoCdc(t *testing.T) {
	assertSanitizedCss(t, "font-family:'a--' 'b'", "font-family: a--\\>b")
	assertSanitizedCss(t, "font-family:'a' '--b'", "font-family: a<\\!--b")
	assertSanitizedCss(t, "font-family:'a--' 'b'", "font-family: a-->b")
	assertSanitizedCss(t, "font-family:'a b'", "font-family: a<!--b")
}

var LAYOUT CssSchema = jCssSchemaUnion(CssDefaultSchema, jCssSchemaOf([]string{"display", "grid-template-columns", "grid-template-rows", "grid-auto-flow", "grid-column", "grid-row", "gap", "row-gap", "column-gap", "flex", "flex-direction", "flex-wrap", "flex-grow", "flex-basis", "order", "justify-content", "align-items", "align-self", "transform", "transform-origin", "repeat()", "minmax()", "fit-content()", "transform-function()", "calc()"}...))

func TestTextDecorationLonghands(t *testing.T) {
	assertSanitizedCss(t, "text-decoration-line:line-through", "text-decoration-line: line-through")
	assertSanitizedCss(t, "text-decoration-style:wavy", "text-decoration-style: wavy")
	assertSanitizedCss(t, "text-decoration-color:red", "text-decoration-color: red")
	assertSanitizedCss(t, "text-decoration-thickness:2px", "text-decoration-thickness: 2px")
	assertSanitizedCss(t, "text-decoration:underline dotted red", "text-decoration: underline dotted red")
	assertSanitizedCss(t, "", "text-decoration-line: url(javascript:alert(1))")
}

func TestStroke(t *testing.T) {
	assertSanitizedCss(t, "stroke-width:4;stroke:rgb( 138 , 232 , 242 )", "stroke-width: 4; stroke: rgb(138,232,242)")
	assertSanitizedCss(t, "stroke:none", "stroke: none")
	assertSanitizedCss(t, "", "stroke: url(#paintserver)")
	assertSanitizedCss(t, "", "stroke: url('javascript:alert%281337%29')")
}

func TestConicGradient(t *testing.T) {
	assertSanitizedCss(t, "background:conic-gradient( red , blue )", "background: conic-gradient(red, blue)")
	assertSanitizedCss(t, "background-image:repeating-conic-gradient( red , blue )", "background-image: repeating-conic-gradient(red, blue)")
}

func TestLayoutRequiresOptIn(t *testing.T) {
	assertSanitizedCss(t, "", "display: block")
	assertSanitizedCss(t, "", "display: none")
	assertSanitizedCss(t, "", "display: flex")
	assertSanitizedCss(t, "", "display: grid")
	assertSanitizedCss(t, "", "grid-template-columns: 1fr 280px")
	assertSanitizedCss(t, "", "gap: 10px")
	assertSanitizedCss(t, "", "flex: 1 1 auto")
	assertSanitizedCss(t, "", "order: -5")
	assertSanitizedCss(t, "", "justify-content: center")
	assertSanitizedCss(t, "", "transform: translate(-9999px, 0)")
}

func TestFlexAndGridWhenOptedIn(t *testing.T) {
	assertSanitizedCssWithSchema(t, LAYOUT, "display:flex", "display: flex")
	assertSanitizedCssWithSchema(t, LAYOUT, "display:flex;flex-direction:column", "display: flex; flex-direction: column")
	assertSanitizedCssWithSchema(t, LAYOUT, "flex:1 1 auto", "flex: 1 1 auto")
	assertSanitizedCssWithSchema(t, LAYOUT, "order:-1", "order: -1")
	assertSanitizedCssWithSchema(t, LAYOUT, "justify-content:space-between", "justify-content: space-between")
	assertSanitizedCssWithSchema(t, LAYOUT, "display:grid", "display: grid")
	assertSanitizedCssWithSchema(t, LAYOUT, "display:grid;grid-template-columns:repeat( auto-fit , minmax( 160px , 1fr ) )", "display: grid; grid-template-columns: repeat( auto-fit, minmax(160px, 1fr) )")
	assertSanitizedCssWithSchema(t, LAYOUT, "grid-template-columns:1fr 280px", "grid-template-columns: 1fr 280px")
	assertSanitizedCssWithSchema(t, LAYOUT, "gap:10px 20px", "gap: 10px 20px")
	assertSanitizedCssWithSchema(t, LAYOUT, "grid-column:1 / 3", "grid-column: 1 / 3")
}

func TestTransformWhenOptedIn(t *testing.T) {
	assertSanitizedCssWithSchema(t, LAYOUT, "transform:rotate( 30deg ) translate( 10px , 20px )", "transform: rotate(30deg) translate(10px, 20px)")
	assertSanitizedCssWithSchema(t, LAYOUT, "transform:matrix( 1 , 0 , 0 , 1 , 10 , 20 )", "transform: matrix(1, 0, 0, 1, 10, 20)")
	assertSanitizedCssWithSchema(t, LAYOUT, "transform:none", "transform: none")
	assertSanitizedCssWithSchema(t, LAYOUT, "transform-origin:top left", "transform-origin: top left")
	assertSanitizedCssWithSchema(t, LAYOUT, "transform:translate( )", "transform: translate(url(javascript:alert(1)))")
	assertSanitizedCssWithSchema(t, LAYOUT, "", "transform: expression(alert(1))")
	assertSanitizedCssWithSchema(t, LAYOUT, "transform:translate( )", "transform: translate(expression(alert(1)))")
}

func TestFixedPositioningStaysBlockedWhenOptedIn(t *testing.T) {
	var withPosition CssSchema = jCssSchemaUnion(CssDefaultSchema, jCssSchemaOf([]string{"position"}...))
	assertSanitizedCssWithSchema(t, withPosition, "position:absolute", "position: absolute")
	assertSanitizedCssWithSchema(t, withPosition, "", "position: fixed")
	assertSanitizedCssWithSchema(t, withPosition, "", "position: sticky")
}

func TestLongCssUrlsAreKeptUpToTheLengthCap(t *testing.T) {
	var under string = ("http://example.com/" + jToString(repeat("a", 1500)))
	var over string = ("http://example.com/" + jToString(repeat("a", 2100)))
	assertSanitizedCss(t, (("background-image:url('" + under) + "#sanitized')"), (("background-image: url(" + under) + ")"))
	assertSanitizedCss(t, "", (("background-image: url(" + over) + ")"))
}

func TestNestingAtTheLimitIsKept(t *testing.T) {
	var depth int = CssGrammar.MAX_FUNCTION_DEPTH
	assertSanitizedCss(t, "color:rgb( )", ((("color: " + jToString(repeat("rgb(", depth))) + "1") + jToString(repeat(")", depth))))
	assertSanitizedCss(t, ((("width:calc(" + jToString(repeat(" (", (2*depth)))) + " 1px") + jToString(repeat(" )", ((2*depth)+1)))), ((("width: calc(" + jToString(repeat("(", (2*depth)))) + "1px") + jToString(repeat(")", ((2*depth)+1)))))
}

func TestNestingBeyondTheLimitDropsTheDeclaration(t *testing.T) {
	var depth int = (CssGrammar.MAX_FUNCTION_DEPTH + jToString(1))
	assertSanitizedCss(t, "", ((("color: " + jToString(repeat("rgb(", depth))) + "1") + jToString(repeat(")", depth))))
	assertSanitizedCss(t, "color:red;background:blue", (((("color: red; width: " + jToString(repeat("rgb(", depth))) + "1") + jToString(repeat(")", depth))) + "; background: blue"))
	assertSanitizedCss(t, "color:red;background:blue", (((("color: red; width: " + jToString(repeat("rgb(", depth))) + "; color: blue") + jToString(repeat(")", depth))) + "; background: blue"))
	assertSanitizedCss(t, "color:red;background:rgb( )", ((("width: (; color: red; background: " + jToString(repeat("rgb(", (depth-1)))) + "1") + jToString(repeat(")", (depth-1)))))
}

func TestUnboundedNestingDoesNotOverflowTheStack(t *testing.T) {
	depth := 200000
	opens := repeat("rgb(", depth)
	assertSanitizedCss(t, "", "color: "+opens+"1"+repeat(")", depth))
	assertSanitizedCss(t, "", "color: "+opens+"1")
	assertSanitizedCss(t,
		"color:red;background:blue",
		"color: red; width: "+opens+"1"+repeat(")", depth)+
			"; background: blue")
	// Bare brackets are punctuation, and the semicolon inside them ends the
	// declaration, as it always has.
	assertSanitizedCss(t,
		"color:red;background:blue",
		"color: red; width: "+repeat("(", depth)+"; background: blue")
}

// TestHostileBracketShapesAreLinear checks shapes that made the CSS path
// quadratic.  A semicolon inside a bare bracket ends a declaration, so a scan
// for the end of the declaration that ran on to the matching close read the rest
// of the input once per declaration.  And the lexer walked the whole stack of
// open brackets for every close bracket that had no partner.  Each takes seconds
// when quadratic and well under a second here.  The original ran each under a
// twenty second timeout; Go cannot stop the work, so the goroutine is left to
// finish on its own when the deadline passes.
func TestHostileBracketShapesAreLinear(t *testing.T) {
	rescan := repeat("a:(;a:)", 200000)
	assertEq(t, cssUnderDeadline(t, "color: red;"+rescan), "color:red")
	orphans := "color: " + repeat("(", 400000) + repeat("]", 400000)
	assertEq(t, cssUnderDeadline(t, "color: red;"+orphans), "color:red")
	// Opens deep, then sets and clears the depth scan's top mark over and
	// over.  This size catches bookkeeping whose work on each close grows
	// with the number of closes so far.
	churn := "color: red; width: " + repeat("(", 500000) + repeat("rgb()()", 500000)
	assertEq(t, cssUnderDeadline(t, churn), "color:red")
}

// cssUnderDeadline sanitizes css, failing the test when it takes longer than
// the original's twenty second timeout.
func cssUnderDeadline(t *testing.T, css string) string {
	t.Helper()
	result := make(chan string, 1)
	go func() { result <- sanitizeCss(t, css) }()
	select {
	case sanitized := <-result:
		return sanitized
	case <-time.After(20 * time.Second):
		t.Fatal("sanitizing did not finish in twenty seconds")
		return ""
	}
}

func repeat(s string, n int) string {
	var sb *jStringBuilder = jStringBuilderOf((len(s) * n))
	for i := 0; i < n; i++ {
		sb.Append(s)
	}
	return sb.String()
}

// assertSanitizedCss checks the CSS that sanitizing css leaves, where an empty
// expected is the original's null: the policy dropped the whole declaration.
func assertSanitizedCss(t *testing.T, expectedCss, css string) {
	t.Helper()
	assertSanitizedCssWithSchema(t, CssDefaultSchema, expectedCss, css)
}

// assertSanitizedCssWithSchema is assertSanitizedCss against cssSchema.
func assertSanitizedCssWithSchema(t *testing.T, cssSchema CssSchema, expectedCss, css string) {
	t.Helper()
	assertEq(t, sanitizeCssWithSchema(t, cssSchema, css), expectedCss)
}

// sanitizeCss sanitizes css with a policy on the default schema that rewrites
// each URL the way the original's tests did, marking the ones it keeps.
func sanitizeCss(t *testing.T, css string) string {
	t.Helper()
	return sanitizeCssWithSchema(t, CssDefaultSchema, css)
}

// sanitizeCssWithSchema is sanitizeCss against cssSchema.
func sanitizeCssWithSchema(t *testing.T, cssSchema CssSchema, css string) string {
	t.Helper()
	stylingPolicy := newStylingPolicy(cssSchema, cssURLRewriterFunc(
		func(url string) string {
			safeURL, ok := StandardURLAttributePolicy.Apply("img", "src", url)
			if !ok {
				return ""
			}
			return safeURL + "#sanitized"
		}))
	sanitized, ok := stylingPolicy.sanitizeCssProperties(css)
	if !ok {
		return ""
	}
	return sanitized
}
