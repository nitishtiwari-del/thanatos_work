package glom

import (
	"math/big"
	"strconv"
	"strings"
)

func bigFromInt(i int) *big.Int { return big.NewInt(int64(i)) }

// parseFloatStrict parses a Python float literal.
func parseFloatStrict(s string) (float64, error) {
	if s == "" {
		return 0, strconv.ErrSyntax
	}
	if strings.ContainsAny(s, "xX") {
		return 0, strconv.ErrSyntax
	}
	return strconv.ParseFloat(s, 64)
}

// specAttr reads the attributes glom's own spec types expose to T
// expressions and to its own code.
func specAttr(v Value, name string) (Value, bool) {
	switch t := v.(type) {
	case *Path:
		if name == "path_t" {
			return t.pathT, true
		}
	case *specSpec:
		switch name {
		case "spec":
			return t.spec, true
		case "scope":
			return t.scope, true
		}
	case *valSpec:
		if name == "value" {
			return t.value, true
		}
	}
	if p := propertyOf(v.typ(), name); p != nil {
		return p(v), true
	}
	return nil, false
}
