package jsonata

import (
	"testing"
)

func TestDebugRecovery(t *testing.T) {
	expr, err := Compile("Account.Order[0]", &Options{Recover: true})
	if err != nil {
		t.Fatal(err)
	}
	got := expr.AST().nodeObject()
	want, err := ParseJSON([]byte(`{"type":"path","steps":[{"value":"Account","type":"name","position":7},{"value":"Order","type":"name","position":13,"stages":[{"expr":{"value":0,"type":"number","position":15},"position":14,"type":"filter"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if isDeepEqual(got, want) {
		t.Log("equal")
		return
	}
	compare(t, got, want, "")
}

// compare reports the first difference between two values.
func compare(t *testing.T, got, want Value, path string) {
	t.Helper()
	g, gok := got.(*Object)
	w, wok := want.(*Object)
	if gok && wok {
		gk, wk := g.Keys(), w.Keys()
		if len(gk) != len(wk) {
			t.Errorf("%s: key count got %v want %v", path, gk, wk)
		}
		for _, k := range wk {
			gv, _ := g.Get(k)
			wv, _ := w.Get(k)
			compare(t, gv, wv, path+"."+k)
		}
		return
	}
	ga, gaok := got.(*Array)
	wa, waok := want.(*Array)
	if gaok && waok {
		for i := range ga.Items {
			if i < len(wa.Items) {
				compare(t, ga.Items[i], wa.Items[i], path+"[]")
			}
		}
		return
	}
	t.Errorf("%s: got %T %v want %T %v", path, got, got, want, want)
}
