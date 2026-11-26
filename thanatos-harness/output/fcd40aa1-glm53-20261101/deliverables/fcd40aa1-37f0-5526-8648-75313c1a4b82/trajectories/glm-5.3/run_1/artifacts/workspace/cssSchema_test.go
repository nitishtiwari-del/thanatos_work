package sanitize

import (
	"strings"
	"testing"
)

func TestDangerousProperties(t *testing.T) {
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
		assertSameMsg(t, cssDisallowed, CssDefaultSchema.forKey(key), key)
	}
}

func TestDangerousTokens(t *testing.T) {
	for _, propName := range cssDefaultWhitelistSlice {
		property := CssDefaultSchema.forKey(propName)
		assertFalseMsg(t, propName, setContains(property.literals, "expression"))
		assertFalseMsg(t, propName, jHas(property.fnKeys, "expression("))
		assertFalseMsg(t, propName, setContains(property.literals, "url"))
		assertFalseMsg(t, propName, jHas(property.fnKeys, "url("))
	}
}

func TestCalcIsScopedToSizingProperties(t *testing.T) {
	var withCalc []string
	for _, name := range jCssDefinitionNames() {
		if jHas(cssDefinitions[name].fnKeys, "calc(") {
			withCalc = append(withCalc, name)
		}
	}
	jSort(withCalc)
	assertEqSliceMsg(t, withCalc, []string{
		// Sizing properties, which are in DEFAULT.
		"height", "max-height", "max-width",
		"min-height", "min-width", "width",
		// Grid track sizing, where calc() is equally valid CSS.  These
		// are definitions only -- none of them is in DEFAULT_WHITELIST --
		// so this does not widen what a bare allowStyling() accepts.
		"grid", "grid-auto-columns", "grid-auto-rows", "grid-template",
		"grid-template-columns", "grid-template-rows", "repeat()",
	}, "the properties that allow calc()")
	assertTrue(t, setContains(cssDefaultWhitelist, "calc()"))
	calc := CssDefaultSchema.forKey("calc()")
	assertNotSame(t, calc, cssDisallowed)
	// Operands are quantities only: no strings, URLs, colors, words or
	// nested functions.
	assertEq(t, calc.bits, CssBitQuantity|CssBitNegative)
	assertTrue(t, len(calc.fnKeys) == 0)
}

func TestCssWideKeywordsAllowedOnEveryProperty(t *testing.T) {
	for _, name := range jCssDefinitionNames() {
		property := cssDefinitions[name]
		// Keys ending in "()" describe a function's arguments rather than a
		// property, and must not pick the keywords up: "initial" is a value
		// for "color", not for a channel of "rgb(...)".
		isFunction := strings.HasSuffix(name, "()")
		for _, keyword := range cssWideKeywords {
			want := !isFunction
			assertEqMsg(t, want, setContains(property.literals, keyword),
				name+" should"+jIf(isFunction, func() string { return " not" },
					func() string { return "" })+" allow "+keyword)
		}
	}
}

// TestDefaultGrantsNoLayoutControl checks that DEFAULT withholds every property
// that changes how an element takes part in page layout, so that a style
// attribute can restyle content but cannot reposition it, overlay something
// else, or hide it.  Adding the modern layout families to the definitions must
// not erode that.
func TestDefaultGrantsNoLayoutControl(t *testing.T) {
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
		assertFalseMsg(t, propName+" must not be in DEFAULT",
			setContains(cssDefaultWhitelist, propName))
		assertSameMsg(t, cssDisallowed, CssDefaultSchema.forKey(propName),
			propName+" must be disallowed by DEFAULT")
	}
}

// TestFixedPositioningIsWithheldEvenWhenOptingIn checks that position:fixed and
// position:sticky, which escape a scrolling container, are withheld even from a
// policy that opts into layout.  That floor lives in the literal set rather than
// the whitelist, so opting in must not reach it.
func TestFixedPositioningIsWithheldEvenWhenOptingIn(t *testing.T) {
	position := cssDefinitions["position"]
	assertTrue(t, setContains(position.literals, "absolute"))
	assertTrue(t, setContains(position.literals, "relative"))
	assertTrue(t, setContains(position.literals, "static"))
	assertFalse(t, setContains(position.literals, "fixed"))
	assertFalse(t, setContains(position.literals, "sticky"))
}

// TestLayoutFamiliesAreDefinedForOptIn checks that the layout families are
// defined, so a caller can union them into DEFAULT.
func TestLayoutFamiliesAreDefinedForOptIn(t *testing.T) {
	for _, propName := range []string{
		"grid-template-columns", "grid-column", "gap", "flex",
		"flex-direction", "order", "justify-content", "align-items",
		"transform", "repeat()", "minmax()", "fit-content()",
	} {
		assertNotSameMsg(t, cssDefinitions[propName], cssDisallowed, propName)
	}
	display := cssDefinitions["display"]
	assertTrueMsg(t, "display:flex", setContains(display.literals, "flex"))
	assertTrueMsg(t, "display:grid", setContains(display.literals, "grid"))
}

// TestDecorativeAdditionsAreInDefaultAndTakeNoUrl checks that the decorative
// additions do go into DEFAULT, but that stroke does not become a URL vector:
// "stroke: url(#paintserver)" is valid CSS the library deliberately declines to
// support.
func TestDecorativeAdditionsAreInDefaultAndTakeNoUrl(t *testing.T) {
	for _, propName := range []string{
		"text-decoration-line", "text-decoration-style", "text-decoration-color",
		"text-decoration-thickness", "stroke", "stroke-width",
		"conic-gradient()", "repeating-conic-gradient()",
	} {
		assertTrueMsg(t, propName, setContains(cssDefaultWhitelist, propName))
		assertNotSameMsg(t, CssDefaultSchema.forKey(propName), cssDisallowed,
			propName)
	}
	stroke := CssDefaultSchema.forKey("stroke")
	assertEq(t, stroke.bits&CssBitURL, 0)
	assertFalse(t, jHas(stroke.fnKeys, "url("))
}

// TestWithOverridesCanWidenADefaultProperty checks #380 item 4: a DEFAULT
// property can be widened without rebuilding.
func TestWithOverridesCanWidenADefaultProperty(t *testing.T) {
	style := CssDefaultSchema.Property("text-decoration-style")
	assertFalse(t, setContains(style.Literals(), "zigzag"))
	widened := jCssSchemaWithOverrides(CssDefaultSchema, []CssPropertyEntry{
		{Name: "text-decoration-style", Property: style.WithLiterals("zigzag")},
	})
	assertTrue(t, setContains(widened.Property("text-decoration-style").Literals(), "zigzag"))
	// The schema it was derived from is untouched.
	assertFalse(t, setContains(CssDefaultSchema.Property("text-decoration-style").Literals(),
		"zigzag"))
	// Everything else came along.
	assertTrue(t, jContains(jSortedKeys(widened.AllowedProperties()), "color"))
}

// TestWithOverridesCanNarrowADefaultProperty checks #380 item 4: and narrowed,
// which is the safe direction.
func TestWithOverridesCanNarrowADefaultProperty(t *testing.T) {
	narrowed := jCssSchemaWithOverrides(CssDefaultSchema, []CssPropertyEntry{
		{Name: "color",
			Property: CssDefaultSchema.Property("color").WithoutLiterals("red")},
	})
	assertFalse(t, setContains(narrowed.Property("color").Literals(), "red"))
	assertTrue(t, setContains(narrowed.Property("color").Literals(), "blue"))
	assertTrue(t, setContains(CssDefaultSchema.Property("color").Literals(), "red"))
}

// TestWithOverridesResolvesFunctionKeysAgainstTheBase checks #380 item 5: an
// override may name a function the base schema already defines, without the
// caller supplying that definition again.
func TestWithOverridesResolvesFunctionKeysAgainstTheBase(t *testing.T) {
	borderColor := CssDefaultSchema.Property("border-top-color")
	fns := map[string]string{"linear-gradient(": "linear-gradient()"}
	extended := jCssSchemaWithOverrides(CssDefaultSchema, []CssPropertyEntry{
		{Name: "border-top-color", Property: borderColor.WithFunctions(fns)},
	})
	assertTrue(t, jHas(extended.Property("border-top-color").FnKeys(), "linear-gradient("))
	// Building the same property standalone still fails, because there the
	// function really would be unreachable.  It names the property and
	// whichever function key it reached first -- border-top-color already
	// refers to rgb(), hsl() and friends.
	standalone := []CssPropertyEntry{
		{Name: "border-top-color", Property: borderColor.WithFunctions(fns)},
	}
	_, err := CssSchemaWithPropertiesMap(standalone)
	if err == nil {
		t.Fatal("expected a self-containment failure")
	}
	assertTrue(t, strings.Contains(err.Error(), "border-top-color"), err.Error())
	assertTrue(t, strings.Contains(err.Error(), "withProperties"), err.Error())
}

// TestWithOverridesRejectsADanglingFunctionKey checks that a dangling function
// key in an override is still an error.
func TestWithOverridesRejectsADanglingFunctionKey(t *testing.T) {
	_, err := CssDefaultSchema.WithOverrides([]CssPropertyEntry{
		{Name: "color",
			Property: jCssProperty(0, jEmptySet(), map[string]string{"nope(": "nope()"})},
	})
	if err == nil {
		t.Fatal("expected a dangling function key to be rejected")
	}
	assertTrue(t, strings.Contains(err.Error(), "nope()"), err.Error())
}

// TestUnionStillRefusesToReconcile checks that union still refuses to pick a
// winner; that is what withOverrides is for.
func TestUnionStillRefusesToReconcile(t *testing.T) {
	narrowed := jCssSchemaWithOverrides(CssDefaultSchema, []CssPropertyEntry{
		{Name: "color",
			Property: CssDefaultSchema.Property("color").WithoutLiterals("red")},
	})
	_, err := CssSchemaUnion(CssDefaultSchema, narrowed)
	if err == nil {
		t.Fatal("expected union to refuse")
	}
	assertTrue(t, strings.Contains(err.Error(), "color"), err.Error())
}

// TestPropertyAccessor checks that a property this schema does not allow reads
// as null, not DISALLOWED.
func TestPropertyAccessor(t *testing.T) {
	assertNotSame(t, CssDefaultSchema.Property("color"), nil)
	assertEq(t, CssDefaultSchema.Property("position") == nil, true)
	assertEq(t, CssDefaultSchema.Property("no-such-property") == nil, true)
	// Case-insensitive, like forKey.
	assertEq(t, CssDefaultSchema.Property("color"), CssDefaultSchema.Property("COLOR"))
}

// TestPropertyLiteralsAreCanonicalized checks that literals are matched against
// a lower-cased token, so a literal that is not lower case could never match.
// Canonicalizing in the constructor keeps a hand-built property from silently
// allowing nothing -- and, more to the point, keeps withoutLiterals("RED") from
// silently removing nothing and leaving a caller believing they narrowed the
// schema.
func TestPropertyLiteralsAreCanonicalized(t *testing.T) {
	p := jCssProperty(0, jSetOf("ZigZag"), map[string]string{"RGB(": "rgb()"})
	assertTrue(t, setContains(p.Literals(), "zigzag"))
	assertFalse(t, setContains(p.Literals(), "ZigZag"))
	assertTrue(t, jHas(p.FnKeys(), "rgb("))

	widened := CssDefaultSchema.Property("text-decoration-style").WithLiterals("ZigZag")
	assertTrue(t, setContains(widened.Literals(), "zigzag"))

	narrowed := CssDefaultSchema.Property("color").WithoutLiterals("RED")
	assertFalseMsg(t, "RED should remove red", setContains(narrowed.Literals(), "red"))
	assertTrue(t, setContains(narrowed.Literals(), "blue"))
}

// TestIntersection checks #423: combining policies must narrow, never widen.
func TestIntersection(t *testing.T) {
	color := jCssSchemaOf("color")
	width := jCssSchemaOf("width")
	both := jCssSchemaOf("color", "width")

	assertEq(t, len(jCssSchemaIntersection(color, width).AllowedProperties()), 0)
	assertEqSlice(t, jSortedKeys(jCssSchemaIntersection(both, color).AllowedProperties()),
		[]string{"color"})
	assertEqSlice(t, jSortedKeys(jCssSchemaIntersection(color, both).AllowedProperties()),
		[]string{"color"})
	// A single schema intersects to itself; none of them is an error rather
	// than the universal schema.
	assertSame(t, jCssSchemaIntersection(color), color)
	if _, err := CssSchemaIntersection(); err == nil {
		t.Fatal("expected intersecting nothing to be rejected")
	}
}

// TestIntersectionNarrowsAConflictingProperty checks that where two schemas
// define the same property differently, the definitions intersect too, so the
// result is never wider than either input.
func TestIntersectionNarrowsAConflictingProperty(t *testing.T) {
	colorProp := CssDefaultSchema.Property("color")
	noRed := jCssSchemaWithOverrides(CssDefaultSchema, []CssPropertyEntry{
		{Name: "color", Property: colorProp.WithoutLiterals("red")},
	})
	noBlue := jCssSchemaWithOverrides(CssDefaultSchema, []CssPropertyEntry{
		{Name: "color", Property: colorProp.WithoutLiterals("blue")},
	})

	merged := jCssSchemaIntersection(noRed, noBlue).Property("color")
	assertFalse(t, setContains(merged.Literals(), "red"))
	assertFalse(t, setContains(merged.Literals(), "blue"))
	assertTrue(t, setContains(merged.Literals(), "green"))

	// A function survives only where both sides agree on its argument schema.
	noRgb := jCssSchemaWithOverrides(CssDefaultSchema, []CssPropertyEntry{
		{Name: "color", Property: jCssProperty(colorProp.Bits(), colorProp.Literals(),
			map[string]string{})},
	})
	assertTrue(t, jHas(CssDefaultSchema.Property("color").FnKeys(), "rgb("))
	assertFalse(t, jHas(jCssSchemaIntersection(CssDefaultSchema, noRgb).
		Property("color").FnKeys(), "rgb("))
}

func TestCustom(t *testing.T) {
	custom := jCssSchemaUnion(CssDefaultSchema, jCssSchemaOf("float"))
	for _, key := range jCssDefinitionNames() {
		if key != "float" {
			assertSameMsg(t, custom.forKey(key), CssDefaultSchema.forKey(key), key)
		}
	}
	cssFloat := custom.forKey("float")
	assertTrueMsg(t, "left in float", setContains(cssFloat.literals, "left"))
}
