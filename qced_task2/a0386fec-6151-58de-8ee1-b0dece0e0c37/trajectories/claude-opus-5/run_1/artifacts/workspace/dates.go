package twig

import "math"

// filterDate implements the date filter.
func filterDate(st *parseState, value jsValue, params jsValue) jsValue {
	date := functionDate(value)

	var format jsValue = "F j, Y H:i"
	if pArr(params) != nil && pLen(params) > 0 {
		format = pAt(params, 0)
	}

	formatStr, ok := format.(string)
	if !ok {
		panic(typeError("format.replace is not a function"))
	}

	d, _ := date.(*jsDate)
	return phpDate(replaceAllLiteral(formatStr, "\\\\", "\\"), d)
}

// filterDateModify implements the date_modify filter.
func filterDateModify(st *parseState, value jsValue, params jsValue) jsValue {
	if isNullish(value) {
		return undefined
	}

	if pArr(params) == nil || pLen(params) != 1 {
		throwTwig("date_modify filter expects 1 argument")
	}

	modifyText := pAt(params, 0)
	var time jsValue = undefined

	if d, ok := value.(*jsDate); ok {
		t, _ := strtotimeValue(modifyText, d.getTime()/1000)
		time = t
	}

	if s, ok := stringValue(value); ok {
		base, baseOK := strtotimeValue(s, undefined)
		var baseValue jsValue = false
		if baseOK {
			baseValue = base
		}
		t, _ := strtotimeValue(modifyText, baseValue)
		time = t
	}

	if n, ok := value.(float64); ok {
		t, _ := strtotimeValue(modifyText, n)
		time = t
	}

	return newDateFromMS(toNumber(time) * 1000)
}

// strtotimeValue calls strtotime with values, mirroring how the original
// passes whatever it has at hand.
func strtotimeValue(str jsValue, now jsValue) (float64, bool) {
	s, isString := str.(string)
	if !isString {
		if n, hasLen := lengthOf(str); hasLen && n > 0 {
			panic(typeError("str.match is not a function"))
		}
		s = ""
	}

	nowSeconds := math.NaN()
	hasNow := false
	if !isNullish(now) {
		nowSeconds = toNumber(now)
		hasNow = true
	}

	return strtotime(s, nowSeconds, hasNow)
}
