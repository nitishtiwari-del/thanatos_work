package sanitize

import (
	"testing"
)
func TestValidFloatingPointNumber(t *testing.T) {
	assertEq(t, skipValidFloatingPointNumber("", 0), (-1))
	assertEq(t, skipValidFloatingPointNumber("123", 0), 3)
	assertEq(t, skipValidFloatingPointNumber("123.456", 0), 7)
	assertEq(t, skipValidFloatingPointNumber("123.456f", 0), 7)
	assertEq(t, skipValidFloatingPointNumber(" 123.456 ", 1), 8)
	assertEq(t, skipValidFloatingPointNumber("1e", 0), (-1))
	assertEq(t, skipValidFloatingPointNumber("1.", 0), (-1))
	assertEq(t, skipValidFloatingPointNumber("1e+", 0), (-1))
	assertEq(t, skipValidFloatingPointNumber("1e+e", 0), (-1))
	assertEq(t, skipValidFloatingPointNumber(" 1E-1", 1), 5)
	assertEq(t, skipValidFloatingPointNumber(" 1E+2 ", 1), 5)
	assertEq(t, skipValidFloatingPointNumber(" 1E+2,", 1), 5)
}
