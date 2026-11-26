package mpmath

import "testing"

// TestHighPrecision exercises the kernel at precisions far beyond the
// default, to keep the asymptotically faster paths working and fast.
func TestHighPrecision(t *testing.T) {
	c := NewContext()
	c.SetDps(1000)
	calls := []struct {
		name string
		f    func() (Number, error)
	}{
		{"pi", func() (Number, error) { return c.Constant("pi", PrecOptions{}) }},
		{"e", func() (Number, error) { return c.Constant("e", PrecOptions{}) }},
		{"euler", func() (Number, error) { return c.Constant("euler", PrecOptions{}) }},
		{"catalan", func() (Number, error) { return c.Constant("catalan", PrecOptions{}) }},
		{"ln", func() (Number, error) { return c.Ln(3) }},
		{"exp", func() (Number, error) { return c.Exp(3) }},
		{"sin", func() (Number, error) { return c.Sin(3) }},
		{"atan", func() (Number, error) { return c.Atan(3) }},
		{"sqrt", func() (Number, error) { return c.Sqrt(3) }},
		{"gamma", func() (Number, error) { return c.Gamma("3.5") }},
		{"zeta", func() (Number, error) { return c.Zeta(3) }},
		{"erf", func() (Number, error) { return c.Erf("0.5") }},
		{"ellipk", func() (Number, error) { return c.Ellipk("0.5") }},
		{"besselj", func() (Number, error) { return c.Besselj(2, "2.5") }},
	}
	// The leading digits of each result at a thousand decimals, as the
	// original prints them.
	want := []string{
		"3.1415926535897932385", "2.7182818284590452354",
		"0.57721566490153286061", "0.91596559417721901505",
		"1.0986122886681096914", "20.085536923187667741",
		"0.1411200080598672221", "1.2490457723982544258",
		"1.7320508075688772935", "3.3233509704478425512",
		"1.2020569031595942854", "0.52049987781304653768",
		"1.8540746773013719184", "0.44605905843961722674",
	}
	for i, call := range calls {
		v, err := call.f()
		if err != nil {
			t.Fatalf("%s: %v", call.name, err)
		}
		s, err := c.Nstr(v, 20, NstrOptions{})
		if err != nil {
			t.Fatalf("%s: %v", call.name, err)
		}
		if s != want[i] {
			t.Errorf("%s: got %s, want %s", call.name, s, want[i])
		}
	}
}
