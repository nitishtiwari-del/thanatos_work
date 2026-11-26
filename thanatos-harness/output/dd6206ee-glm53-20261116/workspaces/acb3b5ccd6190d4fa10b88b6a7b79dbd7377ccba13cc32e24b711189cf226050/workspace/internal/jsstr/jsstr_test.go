package jsstr

import "testing"

func TestTrimAndSplit(t *testing.T) {
	if got := TrimEnd("a  "); got != "a" {
		t.Fatalf("TrimEnd(\"a  \") = %q, want \"a\"", got)
	}
	if got := Trim("  a\n"); got != "a" {
		t.Fatalf("Trim(\"  a\\n\") = %q, want \"a\"", got)
	}
	lines := SplitLines("a\r\nb\rc")
	if len(lines) != 2 || lines[0] != "a" || lines[1] != "b\rc" {
		t.Fatalf("SplitLines(\"a\\r\\nb\\rc\") = %q, want [\"a\" \"b\\rc\"]", lines)
	}
}

func TestUTF16Units(t *testing.T) {
	if got := Len("héllo"); got != 5 {
		t.Fatalf("Len(\"héllo\") = %d, want 5", got)
	}
	if got := Len("\U0001F600"); got != 2 {
		t.Fatalf("Len(emoji) = %d, want 2", got)
	}
	if got := Slice("héllo", 0, 197); got != "héllo" {
		t.Fatalf("Slice past the end = %q, want the whole string", got)
	}
	if got, want := Slice("a\U0001F600b", 1, 2), "\xed\xa0\xbd"; got != want {
		t.Fatalf("Slice splitting a surrogate pair = %q, want %q", got, want)
	}
}
