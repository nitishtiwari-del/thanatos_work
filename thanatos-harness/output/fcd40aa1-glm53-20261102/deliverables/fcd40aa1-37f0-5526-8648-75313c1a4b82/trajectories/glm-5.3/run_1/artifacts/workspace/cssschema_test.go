package htmlsanitizer

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

// testCssSchemaKeys returns the schema keys of the built-in definitions whose
// definition allows the given function, sorted.
func testCssSchemaKeys(definition func(k string, p *cssProperty) bool) []string {
	var keys []string
	for key, property := range cssDefinitions {
		if definition(key, property) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

func TestCssSchemaDangerousProperties(t *testing.T) {
	for _, key := range []string{
		// May allow escaping informal visual containment when embedders are
		// not particular about establishing a clipping region.
		"display",
		"float",
		"clear",
		"left",
		"right",
		// May ease trusted path violations by allowing links to impersonate
		// controls in the embedding page.
		"cursor",
		// Allows code execution.
		"-moz-binding",
		// Prefix corner cases.
		"-",
		"-moz-",
		"-ms-",
		"-o-",
		"-webkit-",
	} {
		if got := cssDefaultSchema.forKey(key); got != cssDisallowed {
			t.Errorf("%s.forKey(%q) is not DISALLOWED", key, key)
		}
	}
}

func TestCssSchemaDangerousTokens(t *testing.T) {
	for propName := range cssDefaultWhitelist {
		property := cssDefaultSchema.forKey(propName)
		if property.literals["expression"] {
			t.Errorf("%s allows the literal expression", propName)
		}
		if _, ok := property.fnKeys["expression("]; ok {
			t.Errorf("%s allows the function expression(", propName)
		}
		if property.literals["url"] {
			t.Errorf("%s allows the literal url", propName)
		}
		if _, ok := property.fnKeys["url("]; ok {
			t.Errorf("%s allows the function url(", propName)
		}
	}
}

func TestCssSchemaCalcIsScopedToSizingProperties(t *testing.T) {
	withCalc := testCssSchemaKeys(func(k string, p *cssProperty) bool {
		_, ok := p.fnKeys["calc("]
		return ok
	})
	// The original compares sets, so the order of the literal does not matter.
	want := map[string]bool{
		// Sizing properties, which are in DEFAULT.
		"height": true, "max-height": true, "max-width": true,
		"min-height": true, "min-width": true, "width": true,
		// Grid track sizing, where calc() is equally valid CSS.  These
		// are definitions only -- none of them is in DEFAULT_WHITELIST --
		// so this does not widen what a bare allowStyling() accepts.
		"grid": true, "grid-auto-columns": true, "grid-auto-rows": true,
		"grid-template": true, "grid-template-columns": true,
		"grid-template-rows": true, "repeat()": true,
	}
	if len(withCalc) != len(want) {
		t.Errorf("properties allowing calc() = %v, want %v", withCalc, want)
	} else {
		for _, k := range withCalc {
			if !want[k] {
				t.Errorf("properties allowing calc() = %v, want %v", withCalc, want)
				break
			}
		}
	}
	if !cssDefaultWhitelist["calc()"] {
		t.Error("calc() is not in DEFAULT_WHITELIST")
	}
	calc := cssDefaultSchema.forKey("calc()")
	if calc == cssDisallowed {
		t.Fatal("calc() is DISALLOWED")
	}
	// Operands are quantities only: no strings, URLs, colors, words or
	// nested functions.
	if calc.bits != cssBitQuantity|cssBitNegative {
		t.Errorf("calc() bits = %#x, want quantity|negative", calc.bits)
	}
	if len(calc.fnKeys) != 0 {
		t.Errorf("calc() allows functions %v, want none", calc.fnKeys)
	}
}

func TestCssSchemaCssWideKeywordsAllowedOnEveryProperty(t *testing.T) {
	for key, property := range cssDefinitions {
		// Keys ending in "()" describe a function's arguments rather than a
		// property, and must not pick the keywords up: "initial" is a value
		// for "color", not for a channel of "rgb(...)".
		isFunction := strings.HasSuffix(key, "()")
		for keyword := range cssWideKeywords {
			if got, want := property.literals[keyword], !isFunction; got != want {
				if want {
					t.Errorf("%s should allow %s", key, keyword)
				} else {
					t.Errorf("%s should not allow %s", key, keyword)
				}
			}
		}
	}
}

// TestCssSchemaDefaultGrantsNoLayoutControl checks that DEFAULT withholds
// every property that changes how an element takes part in page layout, so
// that a style attribute can restyle content but cannot reposition it, overlay
// something else, or hide it.  Adding the modern layout families to the
// definitions must not erode that.
func TestCssSchemaDefaultGrantsNoLayoutControl(t *testing.T) {
	layoutProperties := []string{
		"display", "position", "float", "clear", "overflow", "overflow-x",
		"overflow-y", "z-index", "opacity", "visibility", "top", "left",
		"right", "bottom", "transform", "transform-origin",
		"grid", "grid-area", "grid-auto-flow", "grid-column", "grid-row",
		"grid-template", "grid-template-areas", "grid-template-columns",
		"grid-template-rows", "grid-auto-columns", "grid-auto-rows",
		"grid-column-start", "grid-column-end", "grid-row-start",
		"grid-row-end", "gap", "row-gap", "column-gap",
		"grid-gap", "grid-row-gap", "grid-column-gap",
		"flex", "flex-basis", "flex-direction", "flex-flow", "flex-grow",
		"flex-shrink", "flex-wrap", "order",
		"align-content", "align-items", "align-self", "justify-content",
		"justify-items", "justify-self", "place-content", "place-items",
		"place-self",
	}
	for _, propName := range layoutProperties {
		if cssDefaultWhitelist[propName] {
			t.Errorf("%s must not be in DEFAULT", propName)
		}
		if got := cssDefaultSchema.forKey(propName); got != cssDisallowed {
			t.Errorf("%s must be disallowed by DEFAULT", propName)
		}
	}
}

// TestCssSchemaFixedPositioningIsWithheldEvenWhenOptingIn checks that
// position:fixed and position:sticky escape a scrolling container, so they
// are withheld even from a policy that opts into layout.  That floor lives in
// the literal set rather than the whitelist, so opting in must not reach it.
func TestCssSchemaFixedPositioningIsWithheldEvenWhenOptingIn(t *testing.T) {
	position := cssDefinitions["position"]
	if !position.literals["absolute"] || !position.literals["relative"] || !position.literals["static"] {
		t.Errorf("position must allow absolute, relative and static, has %v", position.literals)
	}
	if position.literals["fixed"] {
		t.Error("position must not allow fixed")
	}
	if position.literals["sticky"] {
		t.Error("position must not allow sticky")
	}
}

// TestCssSchemaLayoutFamiliesAreDefinedForOptIn checks that the layout
// families are defined, so a caller can union them into DEFAULT.
func TestCssSchemaLayoutFamiliesAreDefinedForOptIn(t *testing.T) {
	for _, propName := range []string{
		"grid-template-columns", "grid-column", "gap", "flex",
		"flex-direction", "order", "justify-content", "align-items",
		"transform", "repeat()", "minmax()", "fit-content()",
	} {
		if cssDefinitions[propName] == nil {
			t.Errorf("%s is not defined", propName)
		}
	}
	display := cssDefinitions["display"]
	if !display.literals["flex"] {
		t.Error("display:flex is not allowed")
	}
	if !display.literals["grid"] {
		t.Error("display:grid is not allowed")
	}
}

// TestCssSchemaDecorativeAdditionsAreInDefaultAndTakeNoUrl checks that the
// decorative additions do go into DEFAULT, but stroke must not become a URL
// vector: "stroke: url(#paintserver)" is valid CSS we deliberately decline to
// support.
func TestCssSchemaDecorativeAdditionsAreInDefaultAndTakeNoUrl(t *testing.T) {
	for _, propName := range []string{
		"text-decoration-line", "text-decoration-style", "text-decoration-color",
		"text-decoration-thickness", "stroke", "stroke-width",
		"conic-gradient()", "repeating-conic-gradient()",
	} {
		if !cssDefaultWhitelist[propName] {
			t.Errorf("%s is not in DEFAULT_WHITELIST", propName)
		}
		if got := cssDefaultSchema.forKey(propName); got == cssDisallowed {
			t.Errorf("%s is DISALLOWED", propName)
		}
	}
	stroke := cssDefaultSchema.forKey("stroke")
	if stroke.bits&cssBitURL != 0 {
		t.Error("stroke must not allow a URL")
	}
	if _, ok := stroke.fnKeys["url("]; ok {
		t.Error("stroke must not allow the url() function")
	}
}

// TestCssSchemaWithOverridesCanWidenADefaultProperty checks #380 item 4: a
// DEFAULT property can be widened without rebuilding.
func TestCssSchemaWithOverridesCanWidenADefaultProperty(t *testing.T) {
	style := cssDefaultSchema.property("text-decoration-style")
	if style.literals["zigzag"] {
		t.Fatal("zigzag is already allowed")
	}
	widened, err := cssDefaultSchema.withOverrides(map[string]*cssProperty{
		"text-decoration-style": style.withLiterals("zigzag"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !widened.property("text-decoration-style").literals["zigzag"] {
		t.Error("the override did not add zigzag")
	}
	// The schema it was derived from is untouched.
	if cssDefaultSchema.property("text-decoration-style").literals["zigzag"] {
		t.Error("DEFAULT was modified")
	}
	// Everything else came along.
	if !stringSet(widened.allowedProperties()...)["color"] {
		t.Error("color did not come along")
	}
}

// TestCssSchemaWithOverridesCanNarrowADefaultProperty checks #380 item 4: and
// narrowed, which is the safe direction.
func TestCssSchemaWithOverridesCanNarrowADefaultProperty(t *testing.T) {
	narrowed, err := cssDefaultSchema.withOverrides(map[string]*cssProperty{
		"color": cssDefaultSchema.property("color").withoutLiterals("red"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if narrowed.property("color").literals["red"] {
		t.Error("the override did not remove red")
	}
	if !narrowed.property("color").literals["blue"] {
		t.Error("the override removed blue")
	}
	if !cssDefaultSchema.property("color").literals["red"] {
		t.Error("DEFAULT was modified")
	}
}

// TestCssSchemaWithOverridesResolvesFunctionKeysAgainstTheBase checks #380
// item 5: an override may name a function the base schema already defines,
// without the caller supplying that definition again.
func TestCssSchemaWithOverridesResolvesFunctionKeysAgainstTheBase(t *testing.T) {
	borderColor := cssDefaultSchema.property("border-top-color")
	extended, err := cssDefaultSchema.withOverrides(map[string]*cssProperty{
		"border-top-color": borderColor.withFunctions([][2]string{
			{"linear-gradient(", "linear-gradient()"},
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := extended.property("border-top-color").fnKeys["linear-gradient("]; !ok {
		t.Error("the override did not add linear-gradient(")
	}
	// Building the same property standalone still fails, because there the
	// function really would be unreachable.
	standalone := map[string]*cssProperty{
		"border-top-color": borderColor.withFunctions([][2]string{
			{"linear-gradient(", "linear-gradient()"},
		}),
	}
	_, err = cssSchemaWithPropertiesMap(standalone)
	if err == nil {
		t.Fatal("expected a self-containment failure")
	}
	// It names the property and the way out.
	if !strings.Contains(err.Error(), "border-top-color") {
		t.Errorf("error %q does not name border-top-color", err)
	}
	if !strings.Contains(err.Error(), "withOverrides") {
		t.Errorf("error %q does not mention withOverrides", err)
	}
}

// TestCssSchemaWithOverridesRejectsADanglingFunctionKey checks that a
// dangling function key in an override is still an error.
func TestCssSchemaWithOverridesRejectsADanglingFunctionKey(t *testing.T) {
	_, err := cssDefaultSchema.withOverrides(map[string]*cssProperty{
		"color": newCssProperty(0, nil, [][2]string{{"nope(", "nope()"}}),
	})
	if err == nil {
		t.Fatal("expected a dangling function key to be rejected")
	}
	if !strings.Contains(err.Error(), "nope()") {
		t.Errorf("error %q does not name nope()", err)
	}
}

// TestCssSchemaUnionStillRefusesToReconcile checks that union still refuses to
// pick a winner; that is what withOverrides is for.
func TestCssSchemaUnionStillRefusesToReconcile(t *testing.T) {
	narrowed, err := cssDefaultSchema.withOverrides(map[string]*cssProperty{
		"color": cssDefaultSchema.property("color").withoutLiterals("red"),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = cssSchemaUnion(cssDefaultSchema, narrowed)
	if err == nil {
		t.Fatal("expected union to refuse")
	}
	if !strings.Contains(err.Error(), "color") {
		t.Errorf("error %q does not name color", err)
	}
}

// TestCssSchemaPropertyAccessor checks that a property this schema does not
// allow reads as nil, not DISALLOWED.
func TestCssSchemaPropertyAccessor(t *testing.T) {
	if cssDefaultSchema.property("color") == nil {
		t.Error("color is nil")
	}
	if cssDefaultSchema.property("position") != nil {
		t.Error("position is not nil")
	}
	if cssDefaultSchema.property("no-such-property") != nil {
		t.Error("no-such-property is not nil")
	}
	// Case-insensitive, like forKey.
	if cssDefaultSchema.property("color") != cssDefaultSchema.property("COLOR") {
		t.Error("property() is not case-insensitive")
	}
}

// TestCssSchemaPropertyLiteralsAreCanonicalized checks that literals are
// matched against a lower-cased token, so a literal that is not lower case
// could never match.  Canonicalizing in the constructor keeps a hand-built
// property from silently allowing nothing -- and, more to the point, keeps
// withoutLiterals("RED") from silently removing nothing and leaving a caller
// believing they narrowed the schema.
func TestCssSchemaPropertyLiteralsAreCanonicalized(t *testing.T) {
	p := newCssProperty(0, []string{"ZigZag"}, [][2]string{{"RGB(", "rgb()"}})
	if !p.literals["zigzag"] {
		t.Error("zigzag was not canonicalized")
	}
	if p.literals["ZigZag"] {
		t.Error("ZigZag was kept")
	}
	if _, ok := p.fnKeys["rgb("]; !ok {
		t.Error("RGB( was not canonicalized to rgb(")
	}

	widened := cssDefaultSchema.property("text-decoration-style").withLiterals("ZigZag")
	if !widened.literals["zigzag"] {
		t.Error("withLiterals did not canonicalize")
	}

	narrowed := cssDefaultSchema.property("color").withoutLiterals("RED")
	if narrowed.literals["red"] {
		t.Error("RED should remove red")
	}
	if !narrowed.literals["blue"] {
		t.Error("blue was removed")
	}
}

// TestCssSchemaIntersection checks #423: combining policies must narrow, never
// widen.
func TestCssSchemaIntersection(t *testing.T) {
	color, err := cssSchemaWithProperties([]string{"color"})
	if err != nil {
		t.Fatal(err)
	}
	width, err := cssSchemaWithProperties([]string{"width"})
	if err != nil {
		t.Fatal(err)
	}
	both, err := cssSchemaWithProperties([]string{"color", "width"})
	if err != nil {
		t.Fatal(err)
	}

	empty, err := cssSchemaIntersection(color, width)
	if err != nil {
		t.Fatal(err)
	}
	if got := empty.allowedProperties(); len(got) != 0 {
		t.Errorf("intersection = %v, want empty", got)
	}
	justColor, err := cssSchemaIntersection(both, color)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(justColor.allowedProperties(), []string{"color"}) {
		t.Errorf("intersection = %v, want [color]", justColor.allowedProperties())
	}
	justColor2, err := cssSchemaIntersection(color, both)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(justColor2.allowedProperties(), []string{"color"}) {
		t.Errorf("intersection = %v, want [color]", justColor2.allowedProperties())
	}
	// A single schema intersects to itself; none of them is an error rather
	// than the universal schema.
	if same, err := cssSchemaIntersection(color); err != nil || same != color {
		t.Errorf("intersection(color) = %v, %v, want itself", same, err)
	}
	if _, err := cssSchemaIntersection(); err == nil {
		t.Error("expected intersecting nothing to be rejected")
	}
}

// TestCssSchemaIntersectionNarrowsAConflictingProperty checks that where two
// schemas define the same property differently, the definitions intersect
// too, so the result is never wider than either input.
func TestCssSchemaIntersectionNarrowsAConflictingProperty(t *testing.T) {
	colorProp := cssDefaultSchema.property("color")
	noRed, err := cssDefaultSchema.withOverrides(map[string]*cssProperty{
		"color": colorProp.withoutLiterals("red"),
	})
	if err != nil {
		t.Fatal(err)
	}
	noBlue, err := cssDefaultSchema.withOverrides(map[string]*cssProperty{
		"color": colorProp.withoutLiterals("blue"),
	})
	if err != nil {
		t.Fatal(err)
	}

	merged, err := cssSchemaIntersection(noRed, noBlue)
	if err != nil {
		t.Fatal(err)
	}
	mergedColor := merged.property("color")
	if mergedColor.literals["red"] {
		t.Error("the merge allows red")
	}
	if mergedColor.literals["blue"] {
		t.Error("the merge allows blue")
	}
	if !mergedColor.literals["green"] {
		t.Error("the merge lost green")
	}

	// A function survives only where both sides agree on its argument schema.
	noRgb, err := cssDefaultSchema.withOverrides(map[string]*cssProperty{
		"color": &cssProperty{
			bits:     colorProp.bits,
			literals: colorProp.literals,
			fnKeys:   map[string]string{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cssDefaultSchema.property("color").fnKeys["rgb("]; !ok {
		t.Fatal("color does not allow rgb(")
	}
	intersected, err := cssSchemaIntersection(cssDefaultSchema, noRgb)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := intersected.property("color").fnKeys["rgb("]; ok {
		t.Error("the merge kept rgb(")
	}
}

func TestCssSchemaCustom(t *testing.T) {
	floatSchema, err := cssSchemaWithProperties([]string{"float"})
	if err != nil {
		t.Fatal(err)
	}
	custom, err := cssSchemaUnion(cssDefaultSchema, floatSchema)
	if err != nil {
		t.Fatal(err)
	}
	for key := range cssDefinitions {
		if key == "float" {
			continue
		}
		if custom.forKey(key) != cssDefaultSchema.forKey(key) {
			t.Errorf("%s differs from DEFAULT", key)
		}
	}
	cssFloat := custom.forKey("float")
	if !cssFloat.literals["left"] {
		t.Error("left in float")
	}
}
