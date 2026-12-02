package styles

// Style is one palette entry: its opening SGR parameter and the weight the
// rank command orders by.
type Style struct {
	Open   int
	Weight int
}

// PaletteSize is deliberately seven, not a power of two, so a 32-bit wrap is
// observable through the modulus.
const PaletteSize = 7

// Order is the first-seen order of the palette, which a bare map cannot carry.
var Order = []string{
	"reset", "bold", "dim", "italic", "underline", "inverse",
	"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white",
}

// Table maps each style name to its code and weight.
var Table = map[string]Style{
	"reset":     {Open: 0, Weight: 0},
	"bold":      {Open: 1, Weight: 3},
	"dim":       {Open: 2, Weight: 1},
	"italic":    {Open: 3, Weight: 1},
	"underline": {Open: 4, Weight: 2},
	"inverse":   {Open: 7, Weight: 2},
	"black":     {Open: 30, Weight: 5},
	"red":       {Open: 31, Weight: 5},
	"green":     {Open: 32, Weight: 5},
	"yellow":    {Open: 33, Weight: 5},
	"blue":      {Open: 34, Weight: 5},
	"magenta":   {Open: 35, Weight: 5},
	"cyan":      {Open: 36, Weight: 5},
	"white":     {Open: 37, Weight: 5},
}

// roundHalfUp reproduces JavaScript Math.round, which rounds a tie toward
// positive infinity. math.Round is half-away-from-zero and gives a different
// answer on a negative tie, so the port floors x+0.5 on the true value.
func roundHalfUp(x float64) float64 {
	return float64(int64FloorOf(x + 0.5))
}

// int64FloorOf floors without importing math, keeping this package dependency
// free and making the rounding rule explicit.
func int64FloorOf(x float64) int64 {
	i := int64(x)
	if float64(i) > x {
		i--
	}
	return i
}

// RgbToAnsi256 follows chalk's conversion. Its inputs are non-negative, so it is
// the plain happy-path converter rather than an asymmetry carrier.
func RgbToAnsi256(red, green, blue int) int {
	if red == green && green == blue {
		if red < 8 {
			return 16
		}
		if red > 248 {
			return 231
		}
		return int(roundHalfUp((float64(red)-8)/247*24)) + 232
	}
	return 16 +
		36*int(roundHalfUp(float64(red)/255*5)) +
		6*int(roundHalfUp(float64(green)/255*5)) +
		int(roundHalfUp(float64(blue)/255*5))
}

// Adjust scales a signed brightness delta and rounds half toward positive
// infinity, matching JavaScript Math.round rather than math.Round.
func Adjust(value int) int {
	return int(roundHalfUp((float64(value) - 128) / 50))
}

// PaletteSlot folds a code into the seven basic slots. JavaScript coerces the
// intermediate with | 0, a signed 32-bit wrap, so the port casts to int32
// before the modulus. Seven does not divide 2^32, so the wrap is observable.
func PaletteSlot(code int) int {
	scaled := int32(code * 3)
	slot := int(scaled) % PaletteSize
	if slot < 0 {
		slot += PaletteSize
	}
	return slot
}
