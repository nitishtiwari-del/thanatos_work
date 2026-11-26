package libmp

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func pstr(x Mpf, dps int) string {
	return ToStr(x, dps, DefaultStrOptions())
}

func cstr(z Mpc, dps int) string {
	return McToStr(z, dps, DefaultStrOptions())
}

func fs(s string) Mpf { return FromStr(s, 53, RoundNearest, 0) }

// TestKernel checks the kernel against the results recorded from the Python
// original's libmp layer.
func TestKernel(t *testing.T) {
	z := Mpc{fs("1.5"), fs("2.5")}
	got := []string{
		pstr(fs("1.5"), 15),
		pstr(MpfPi(53, RoundNearest), 15),
		pstr(MpfPi(2000, RoundNearest), 600),
		pstr(MpfExp(FromStr("1000.5", 900, RoundNearest, 0), 800, RoundNearest), 100),
		pstr(MpfLn(FromStr("1000.5", 3000, RoundNearest, 0), 2800, RoundNearest), 100),
		pstr(MpfAtan(FromStr("0.75", 3200, RoundNearest, 0), 3100, RoundNearest), 100),
		pstr(MpfEuler(53, RoundNearest), 15),
		pstr(MpfCatalan(53, RoundNearest), 15),
		pstr(MpfKhinchin(53, RoundNearest), 15),
		pstr(MpfGlaisher(53, RoundNearest), 15),
		pstr(MpfApery(53, RoundNearest), 15),
		pstr(MpfMertens(53, RoundNearest), 15),
		pstr(MpfTwinprime(53, RoundNearest), 15),
		pstr(MpfEuler(300, RoundNearest), 80),
		pstr(MpfGlaisher(300, RoundNearest), 80),
		pstr(MpfKhinchin(300, RoundNearest), 80),
		pstr(MpfBernoulli(10, 53, RoundNearest, false), 15),
		pstr(MpfBernoulli(100, 53, RoundNearest, false), 15),
		pstr(MpfBernoulli(3002, 53, RoundNearest, false), 15),
		pstr(MpfGamma(fs("3.5"), 53, RoundNearest, 0), 15),
		pstr(MpfGamma(fs("-3.75"), 53, RoundNearest, 0), 15),
		pstr(MpfGamma(fs("200.5"), 53, RoundNearest, 0), 15),
		pstr(MpfGamma(fs("1000.5"), 300, RoundNearest, 0), 80),
		pstr(MpfGamma(fs("0.1"), 300, RoundNearest, 3), 80),
		pstr(MpfPsi0(fs("2.5"), 53, RoundNearest), 15),
		pstr(MpfPsi(2, fs("2.5"), 53, RoundNearest), 15),
		pstr(MpfZeta(fs("2.5"), 53, RoundNearest, 0), 15),
		pstr(MpfZeta(fs("-2.5"), 53, RoundNearest, 0), 15),
		pstr(MpfZetaInt(3, 53, RoundNearest), 15),
		pstr(MpfZetaInt(3, 300, RoundNearest), 80),
		pstr(MpfAltzeta(fs("2.5"), 53, RoundNearest), 15),
		pstr(MpfErf(fs("0.5"), 53, RoundNearest), 15),
		pstr(MpfErfc(fs("3.5"), 53, RoundNearest), 15),
		pstr(MpfEi(fs("2.5"), 53, RoundNearest, false), 15),
		pstr(MpfE1(fs("2.5"), 53, RoundNearest), 15),
		pstr(MpfCi(fs("2.5"), 53, RoundNearest), 15),
		pstr(MpfSi(fs("2.5"), 53, RoundNearest), 15),
		pstr(MpfBesseljn(2, fs("2.5"), 53, RoundNearest), 15),
		pstr(MpfAgm1(fs("2.5"), 53, RoundNearest), 15),
		pstr(MpfEllipk(fs("0.5"), 53, RoundNearest), 15),
		pstr(MpfEllipe(fs("0.5"), 53, RoundNearest), 15),
		pstr(MpfHarmonic(fs("2.5"), 53, RoundNearest), 15),
		pstr(MpfFibonacci(fs("10.5"), 53, RoundNearest), 15),
		cstr(McExp(z, 53, RoundNearest), 15),
		cstr(McLn(z, 53, RoundNearest), 15),
		cstr(McSqrt(Mpc{fs("-1.5"), fs("2.5")}, 53, RoundNearest), 15),
		cstr(McGamma(z, 53, RoundNearest, 0), 15),
		cstr(McGamma(Mpc{fs("-1.5"), fs("2.5")}, 53, RoundNearest, 3), 15),
		cstr(McZeta(z, 53, RoundNearest, 0, false), 15),
		cstr(McPsi0(z, 53, RoundNearest), 15),
		cstr(McPsi(2, z, 53, RoundNearest), 15),
		cstr(McEi(z, 53, RoundNearest, false), 15),
		cstr(McAsin(z, 53, RoundNearest), 15),
		cstr(McAcos(z, 53, RoundNearest), 15),
		cstr(McAtanh(z, 53, RoundNearest), 15),
		cstr(McNthroot(z, 5, 53, RoundNearest), 15),
		cstr(McPow(z, Mpc{fs("0.5"), fs("1.5")}, 53, RoundNearest), 15),
		cstr(McBesseljn(2, z, 53, RoundNearest), 15),
		cstr(McAgm1(z, 53, RoundNearest), 15),
		cstr(McEllipk(z, 53, RoundNearest), 15),
		cstr(McEllipe(z, 53, RoundNearest), 15),
		cstr(McCi(z, 53, RoundNearest), 15),
		cstr(McSi(z, 53, RoundNearest), 15),
		cstr(McFibonacci(z, 53, RoundNearest), 15),
		cstr(McExpjpi(z, 53, RoundNearest), 15),
	}
	data, err := os.ReadFile(filepath.Join("testdata", "kernel.txt"))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(want) != len(got) {
		t.Fatalf("%d recorded results for %d cases", len(want), len(got))
	}
	for i, g := range got {
		line := strconv.Itoa(i) + ": " + g
		if line != want[i] {
			t.Errorf("case %d:\n got %s\nwant %s", i, line, want[i])
		}
	}
}
