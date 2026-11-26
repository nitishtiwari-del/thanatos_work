package jinja

import (
	"strings"
	"testing"
	"time"
)

// TestRenderPerformance keeps rendering well inside the time a case is allowed.
func TestRenderPerformance(t *testing.T) {
	e := mustEnv(t, Options{Autoescape: true})
	source := `{% macro row(i) %}<td>{{ i }}</td>{% endmacro %}
{%- for i in range(5000) %}
<tr>{{ row(i) }}{{ i|string|upper }}{{ loop.index }}</tr>
{%- endfor %}`
	tmpl, err := e.FromString(source, nil)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	out, err := tmpl.Render(NewDict())
	if err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)
	if !strings.Contains(out, "<td>4999</td>") {
		t.Error("loop did not run to completion")
	}
	if elapsed > 5*time.Second {
		t.Errorf("rendering took %s", elapsed)
	}
	t.Logf("5000 rows in %s", elapsed)
}
