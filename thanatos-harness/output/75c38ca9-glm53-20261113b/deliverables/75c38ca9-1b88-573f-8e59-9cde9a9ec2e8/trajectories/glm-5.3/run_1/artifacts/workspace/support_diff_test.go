package markdown2

// TEMPORARY differential test (development only; deleted before delivery).
// Compares htmlUnescape/slugify/dedent behaviour with Python.

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func runPythonExpr(t *testing.T, expr string) string {
	cmd := exec.Command("python3", "-c", expr)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			t.Fatalf("python error: %v: %s", err, ee.Stderr)
		}
		t.Fatalf("python: %v", err)
	}
	return string(out)
}

func TestDiffSupport(t *testing.T) {
	inputs := []string{
		"", "&", "&amp", "&amp;", "&ampx", "&#65", "&#65;", "&#x41;", "&#x41",
		"&#128;", "&#131;", "&#0;", "&#xZZ;", "&notit;", "&notin;", "&foo",
		"&notin;&notitx", "a & b &#150; c", "&CounterClockwiseContourIntegral;",
		"&amplt;", "&AMP;", "&Amp;", "&#110000;", "&#55296;", "&#57344;",
		"&lt;escaped-lt", "R&amp;D Notes", "&Ccedil;", "&ccedil;", "ç",
		"&tab;", "&NewLine;", "&equiv;", "&NonBreakingSpace;", "&frac12;",
		"&sup2", "&#178&#179;", "&invis;", "&sep;", "&#x1F600;",
	}
	var cases []struct {
		In  string `json:"in"`
		Out string `json:"out"`
	}
	for _, in := range inputs {
		py := runPythonExpr(t, "import html,json,sys;sys.stdout.write(json.dumps(html.unescape("+quotePy(in)+")))")
		cases = append(cases, struct {
			In  string `json:"in"`
			Out string `json:"out"`
		}{in, py})
	}
	// slugify
	for _, in := range []string{"Hello World", "  Çedilla  ", "Fruit заголовок *really* likes", "Trent's **fav** Veggies & stuff", "蟒蛇", "R&D Notes", "", "-", "a-b  c"} {
		py := runPythonExpr(t, "import sys,json;sys.path.insert(0,'/opt/original/lib');import markdown2;sys.stdout.write(json.dumps(markdown2._slugify("+quotePy(in)+")))")
		cases = append(cases, struct {
			In  string `json:"in"`
			Out string `json:"out"`
		}{"slugify:" + in, py})
	}
	_ = json.Marshal
	_ = os.Getenv
	for _, c := range cases {
		var want string
		if err := json.Unmarshal([]byte(c.Out), &want); err != nil {
			t.Fatalf("unmarshal %q: %v", c.Out, err)
		}
		var got string
		if strings.HasPrefix(c.In, "slugify:") {
			got = slugify(c.In[len("slugify:"):])
		} else {
			got = htmlUnescape(c.In)
		}
		if got != want {
			t.Errorf("input %q:\n  got  %q\n  want %q", c.In, got, want)
		}
	}
}

func quotePy(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
