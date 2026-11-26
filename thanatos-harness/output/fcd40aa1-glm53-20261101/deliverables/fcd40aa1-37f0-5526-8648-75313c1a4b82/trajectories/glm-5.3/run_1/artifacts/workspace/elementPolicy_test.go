package sanitize

import (
	"testing"
)
func assertPassed(p ElementPolicy, expected []string) {
	var attrs []string
	var actual []string
	for _, elName := range TEST_EL_NAMES {
		if p.Apply(elName, attrs) {
			jAdd(&actual, elName)
		}
	}
	assertEqMsg(t, p.String(), actual, [][]string{expected})
}

var TEST_EL_NAMES []string = []string{"abacus", "abracadabra", "bar", "foo", "far", "cadr", "cdr"}

func TestJoin(t *testing.T) {
	var a ElementPolicy = newHasCharElementPolicy('a')
	var b ElementPolicy = newHasCharElementPolicy('b')
	var c ElementPolicy = newHasCharElementPolicy('c')
	var d ElementPolicy = newHasCharElementPolicy('d')
	assertPassed(REJECT_ALL_ELEMENT_POLICY)
	// PORT-MANUAL(KeyError): '0'
}
