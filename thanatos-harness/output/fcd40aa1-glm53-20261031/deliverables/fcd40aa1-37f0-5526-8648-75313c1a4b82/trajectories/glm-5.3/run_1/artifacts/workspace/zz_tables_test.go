package sanitizer

import "testing"

// TestImpliedElements dumps the implied-element tables for the pairs under
// investigation.
func TestImpliedElements(t *testing.T) {
	for _, pair := range [][2]string{
		{"ol", "ol"},
		{"ul", "ul"},
		{"ol", "li"},
	} {
		top := tbMeta.metadata.indexForName(pair[0])
		el := tbMeta.metadata.indexForName(pair[1])
		implied := tbMeta.metadata.impliedElementList(top, el)
		names := make([]string, len(implied))
		for i, index := range implied {
			names[i] = tbMeta.metadata.canonNameForIndex(index)
		}
		t.Logf("implied(%s, %s) = %v", pair[0], pair[1], names)
	}
	for _, name := range []string{"small", "s", "em", "b", "i", "a", "font", "u", "code", "td", "li", "p"} {
		t.Logf("resumable(%s) = %v", name,
			tbMeta.metadata.resumableElement(tbMeta.metadata.indexForName(name)))
	}
}
