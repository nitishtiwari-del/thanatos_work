package sanitize

import (
	"testing"
)
func TestOptgroupInsideSelectDoesNotAddExtraSelectTags(t *testing.T) {
	var factory *PolicyFactory = NewPolicyBuilder().AllowElements("select", "optgroup", "option").AllowAttributes("label").Globally().ToFactory()
	var input string = "<select><optgroup label=\"mygroup\"><option>My option</option></optgroup></select>"
	var result string = factory.Sanitize(input)
	assertEq(t, result, input)
}
