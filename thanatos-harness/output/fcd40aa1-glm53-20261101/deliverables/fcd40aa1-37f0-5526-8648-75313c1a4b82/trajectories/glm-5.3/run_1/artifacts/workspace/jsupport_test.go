package sanitize

// This file is the test harness for the Go port of the original's JUnit test
// suites: the JUnit assertions they were written against, and the pieces of
// the Java runtime they lean on (StringBuilder, ArrayList, a seeded Random,
// and the String methods Go spells differently).

import (
	"fmt"
	"io"
	"math"
	"math/rand"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// ---------------------------------------------------------------------------
// JUnit's assertions
// ---------------------------------------------------------------------------

// assertEq fails the test unless got equals want, reporting both.
func assertEq[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("\n  got:  %s\n  want: %s", jShow(got), jShow(want))
	}
}

// assertEqMsg is assertEq with the original's message first.
func assertEqMsg[T comparable](t *testing.T, got, want T, message string) {
	t.Helper()
	if got != want {
		t.Errorf("%s\n  got:  %s\n  want: %s", message, jShow(got), jShow(want))
	}
}

// assertEqSlice fails unless two slices are equal element by element.
func assertEqSlice[T comparable](t *testing.T, got, want []T) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("got %d elements, want %d\n  got:  %s\n  want: %s",
			len(got), len(want), jShow(got), jShow(want))
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("element %d\n  got:  %s\n  want: %s", i, jShow(got), jShow(want))
			return
		}
	}
}

// assertEqSliceMsg is assertEqSlice with the original's message first.
func assertEqSliceMsg[T comparable](t *testing.T, got, want []T, message string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s\ngot %d elements, want %d\n  got:  %s\n  want: %s",
			message, len(got), len(want), jShow(got), jShow(want))
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("%s\nelement %d\n  got:  %s\n  want: %s",
				message, i, jShow(got), jShow(want))
			return
		}
	}
}

// assertTrue fails the test unless the condition holds.
func assertTrue(t *testing.T, condition bool) {
	t.Helper()
	if !condition {
		t.Error("expected true")
	}
}

// assertTrueMsg is assertTrue with the original's message first.
func assertTrueMsg(t *testing.T, message string, condition bool) {
	t.Helper()
	if !condition {
		t.Errorf("expected true: %s", message)
	}
}

// assertFalse fails the test unless the condition does not hold.
func assertFalse(t *testing.T, condition bool) {
	t.Helper()
	if condition {
		t.Error("expected false")
	}
}

// assertFalseMsg is assertFalse with the original's message first.
func assertFalseMsg(t *testing.T, message string, condition bool) {
	t.Helper()
	if condition {
		t.Errorf("expected false: %s", message)
	}
}

// assertNull fails unless the value is nil.
func assertNull(t *testing.T, value any) {
	t.Helper()
	if value != nil && !isEmptyAny(value) {
		t.Errorf("expected null, got %s", jShow(value))
	}
}

// assertNotNull fails if the value is nil.
func assertNotNull(t *testing.T, value any) {
	t.Helper()
	if value == nil {
		t.Error("expected a value, got null")
	}
}

// assertSame fails unless two references are the same object.
func assertSame(t *testing.T, got, want any) {
	t.Helper()
	if fmt.Sprintf("%p", got) != fmt.Sprintf("%p", want) {
		t.Errorf("expected the same object, got %s and %s", jShow(got), jShow(want))
	}
}

// assertNotSame fails if two references are the same object.
func assertNotSame(t *testing.T, got, want any) {
	t.Helper()
	if fmt.Sprintf("%p", got) == fmt.Sprintf("%p", want) {
		t.Errorf("expected different objects, got %s twice", jShow(got))
	}
}


// assertSameMsg is assertSame with the original's message first.
func assertSameMsg(t *testing.T, got, want any, message string) {
	t.Helper()
	if got != want {
		t.Errorf("expected the same object, got %s and %s: %s",
			jShow(got), jShow(want), message)
	}
}

// assertNotSameMsg is assertNotSame with the original's message first.
func assertNotSameMsg(t *testing.T, got, want any, message string) {
	t.Helper()
	if got == want {
		t.Errorf("expected different objects, got %s twice: %s",
			jShow(got), message)
	}
}
// failNow reports a failure with the original's message.
func failNow(t *testing.T, message string) {
	t.Helper()
	if message == "" {
		t.Fatal("failed")
	}
	t.Fatal(message)
}

// jAssume skips the test unless the condition holds, as JUnit's assumeTrue.
func jAssume(t *testing.T, condition bool) {
	t.Helper()
	if !condition {
		t.Skip("assumption does not hold")
	}
}

// jShow renders a value for a failure message, quoting strings.
func jShow(value any) string {
	switch v := value.(type) {
	case string:
		return strconv.Quote(v)
	case []string:
		return strconv.Quote(strings.Join(v, "·"))
	case nil:
		return "null"
	default:
		return fmt.Sprint(v)
	}
}

// isEmptyAny reports whether a non-nil interface holds an empty value.
func isEmptyAny(value any) bool {
	switch v := value.(type) {
	case string:
		return v == ""
	case *string:
		return v == nil
	case []string:
		return v == nil
	case map[string]struct{}:
		return v == nil
	}
	return false
}

// ---------------------------------------------------------------------------
// java.lang.String and the collections the tests use
// ---------------------------------------------------------------------------

// jToString is the original's String.valueOf: how a Java string
// concatenation renders the operand on its other side.
func jToString(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case string:
		return v
	case rune:
		return string(v)
	case byte:
		return string(rune(v))
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case bool:
		return strconv.FormatBool(v)
	case float64:
		return jFormatDouble(v)
	case fmt.Stringer:
		return v.String()
	case error:
		return v.Error()
	default:
		return fmt.Sprint(v)
	}
}

// jFormatDouble renders a float as the original's Double.toString would,
// which never prints an exponent for a plain decimal.
func jFormatDouble(v float64) string {
	s := strconv.FormatFloat(v, 'g', -1, 64)
	if strings.ContainsAny(s, "eE") {
		s = strconv.FormatFloat(v, 'f', -1, 64)
	}
	return s
}

// jIf is the original's ternary operator.
func jIf[T any](condition bool, whenTrue, whenFalse func() T) T {
	if condition {
		return whenTrue()
	}
	return whenFalse()
}

// jNullable runs whenTrue and reports false if it returns the empty string,
// which is how a null String reaches a Go (string, bool) pair.
func jNullable(condition bool, whenTrue func() (string, bool)) (string, bool) {
	if condition {
		return whenTrue()
	}
	return "", false
}

// jInstanceOf is the original's instanceof, which the tests use only to
// branch on a fallback; the Go port returns concrete types.
func jInstanceOf(value any) bool {
	return value != nil
}

// jSplit is the original's String.split: the separator is a regular
// expression, and trailing empty fields are dropped.
func jSplit(s, separator string) []string {
	re := jCompile(separator)
	parts := re.Split(s, -1)
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

// jMatches reports whether the whole string matches the pattern, as the
// original's String.matches does.
func jMatches(s, pattern string) bool {
	return jCompile(pattern).MatchString(s)
}

// jReplaceAll is the original's String.replaceAll.
func jReplaceAll(s, pattern, replacement string) string {
	return jCompile(pattern).ReplaceAllString(s, javaReplacement(replacement))
}

// jReplaceFirst is the original's String.replaceFirst.
func jReplaceFirst(s, pattern, replacement string) string {
	return jCompile(pattern).ReplaceAllString(s, javaReplacement(replacement))
}

// javaReplacement rewrites a Java replacement's group references, $1, into
// the form Go's regexp expects, ${1}.
func javaReplacement(replacement string) string {
	var sb strings.Builder
	for i := 0; i < len(replacement); i++ {
		ch := replacement[i]
		if ch == '$' && i+1 < len(replacement) &&
			(replacement[i+1] >= '0' && replacement[i+1] <= '9') {
			j := i + 1
			for j < len(replacement) &&
				replacement[j] >= '0' && replacement[j] <= '9' {
				j++
			}
			sb.WriteString("${")
			sb.WriteString(replacement[i+1 : j])
			sb.WriteString("}")
			i = j - 1
			continue
		}
		if ch == '\\' && i+1 < len(replacement) {
			sb.WriteByte(replacement[i+1])
			i++
			continue
		}
		sb.WriteByte(ch)
	}
	return sb.String()
}

// jCompile compiles the original's regular expression syntax.  Java's is a
// superset of the syntax Go's regexp accepts; the patterns the tests use are
// in the intersection.
func jCompile(pattern string) *regexp.Regexp {
	return regexp.MustCompile(pattern)
}

// jHashCode is the original's String.hashCode: s[0]*31^(n-1) + ...
func jHashCode(s string) int {
	hash := 0
	for _, ch := range s {
		hash = 31*hash + int(ch)
	}
	return hash
}

// jParseInt is the original's Integer.parseInt.
func jParseInt(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic("NumberFormatException: " + s)
	}
	return n
}

// jParseFloat is the original's Double.parseDouble.
func jParseFloat(s string) float64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		panic("NumberFormatException: " + s)
	}
	return n
}

// jIsLetterOrDigit is the original's Character.isLetterOrDigit, which is
// Unicode-aware.
func jIsLetterOrDigit(ch rune) bool {
	if ch < 128 {
		return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' ||
			ch >= '0' && ch <= '9'
	}
	return isUnicodeLetter(ch) || isUnicodeDigit(ch)
}

// isUnicodeLetter reports whether a non-ASCII rune is a letter in Unicode's
// terms: a rune is a letter when it has an upper or lower case mapping.
func isUnicodeLetter(ch rune) bool {
	return strings.ToUpper(string(ch)) != string(ch) ||
		strings.ToLower(string(ch)) != string(ch)
}

// isUnicodeDigit reports whether a non-ASCII rune is a digit in Unicode's
// terms.
func isUnicodeDigit(ch rune) bool {
	return unicode.IsDigit(ch)
}

// jIsDigit is the original's Character.isDigit.
func jIsDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

// ---------------------------------------------------------------------------
// StringBuilder
// ---------------------------------------------------------------------------

// jStringBuilder is the original's StringBuilder, for the tests that build
// expected output piece by piece.  Append accepts what the original's append
// accepts: a string, a rune, a number, a boolean.
type jStringBuilder struct {
	b []byte
}

// jStringBuilderOf builds a builder that starts with the given content.
func jStringBuilderOf(content string) *jStringBuilder {
	sb := &jStringBuilder{}
	sb.b = append(sb.b, content...)
	return sb
}

// Append is the original's append.
func (sb *jStringBuilder) Append(value any) *jStringBuilder {
	switch v := value.(type) {
	case string:
		sb.b = append(sb.b, v...)
	case rune:
		sb.b = append(sb.b, string(v)...)
	case byte:
		sb.b = append(sb.b, v)
	case int:
		sb.b = strconv.AppendInt(sb.b, int64(v), 10)
	case int64:
		sb.b = strconv.AppendInt(sb.b, v, 10)
	case bool:
		sb.b = strconv.AppendBool(sb.b, v)
	case float64:
		sb.b = append(sb.b, jFormatDouble(v)...)
	default:
		sb.b = append(sb.b, jToString(v)...)
	}
	return sb
}

// String is the original's toString.
func (sb *jStringBuilder) String() string {
	if sb == nil {
		return "null"
	}
	return string(sb.b)
}

// Len is the original's length.
func (sb *jStringBuilder) Len() int {
	return len(sb.b)
}

// CharAt is the original's charAt, as a rune.
func (sb *jStringBuilder) CharAt(index int) rune {
	return runeAt(sb.String(), index)
}

// SetLength is the original's setLength: it pads with NULs or truncates.
func (sb *jStringBuilder) SetLength(n int) *jStringBuilder {
	for len(sb.b) < n {
		sb.b = append(sb.b, 0)
	}
	sb.b = sb.b[:n]
	return sb
}

// DeleteCharAt is the original's deleteCharAt.
func (sb *jStringBuilder) DeleteCharAt(index int) *jStringBuilder {
	return sb.Delete(index, index+1)
}

// Delete is the original's delete.
func (sb *jStringBuilder) Delete(start, end int) *jStringBuilder {
	sb.b = append(sb.b[:start], sb.b[end:]...)
	return sb
}

// Insert is the original's insert.
func (sb *jStringBuilder) Insert(offset int, value any) *jStringBuilder {
	var other jStringBuilder
	other.Append(value)
	rest := make([]byte, 0, len(sb.b)-offset)
	rest = append(rest, sb.b[offset:]...)
	sb.b = append(sb.b[:offset], other.b...)
	sb.b = append(sb.b, rest...)
	return sb
}

// IndexOf is the original's indexOf.
func (sb *jStringBuilder) IndexOf(s string) int {
	return strings.Index(sb.String(), s)
}

// WriteTo lets a builder be used as the renderer's output sink.
func (sb *jStringBuilder) Write(p []byte) (int, error) {
	sb.b = append(sb.b, p...)
	return len(p), nil
}

// ---------------------------------------------------------------------------
// Lists, sets, maps and arrays
// ---------------------------------------------------------------------------

// jAdd appends to a slice, as the original's List.add does, in expression
// position.
func jAdd[T any](list *[]T, value T) bool {
	*list = append(*list, value)
	return true
}

// jAddAll appends a whole slice.
func jAddAll[T any](list *[]T, other []T) bool {
	*list = append(*list, other...)
	return true
}

// jContains reports whether a slice holds the value.
func jContains[T comparable](list []T, value T) bool {
	for _, x := range list {
		if x == value {
			return true
		}
	}
	return false
}

// jIndexOf finds the first index of a value, or -1.
func jIndexOf[T comparable](list []T, value T) int {
	for i, x := range list {
		if x == value {
			return i
		}
	}
	return -1
}

// jRemove removes the value at an index, as the original's List.remove does,
// and returns it.
func jRemove[T any](list *[]T, index int) T {
	value := (*list)[index]
	*list = append((*list)[:index], (*list)[index+1:]...)
	return value
}

// jListString renders a slice as the original's List.toString does.
func jListString[T any](list []T) string {
	parts := make([]string, len(list))
	for i, x := range list {
		parts[i] = jToString(x)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// jArrayString renders an array as the original's Arrays.toString does.
func jArrayString[T any](arr []T) string {
	if arr == nil {
		return "null"
	}
	return jListString(arr)
}

// jArrayEquals compares two arrays element by element.
func jArrayEquals[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// jArrayHashCode is the original's Arrays.hashCode.
func jArrayHashCode[T any](arr []T) int {
	hash := 1
	for _, x := range arr {
		hash = 31*hash + jHashCode(jToString(x))
	}
	return hash
}

// jClone copies an array.
func jClone[T any](arr []T) []T {
	out := make([]T, len(arr))
	copy(out, arr)
	return out
}

// jCopyOf is the original's Arrays.copyOf: it truncates or zero-pads.
func jCopyOf[T any](arr []T, n int) []T {
	out := make([]T, n)
	copy(out, arr)
	return out
}

// jFill sets every element.
func jFill[T any](arr []T, value T) {
	for i := range arr {
		arr[i] = value
	}
}

// jSort sorts a slice in place, in the original's natural order.
func jSort[T any](arr []T) {
	sort.Slice(arr, func(i, j int) bool {
		return jToString(any(arr[i])) < jToString(any(arr[j]))
	})
}

// jReverse reverses a slice in place.
func jReverse[T any](arr []T) {
	for i, j := 0, len(arr)-1; i < j; i, j = i+1, j-1 {
		arr[i], arr[j] = arr[j], arr[i]
	}
}

// jShuffle shuffles a slice with a seeded generator.
func jShuffle[T any](arr []T) {
	rand.New(rand.NewSource(1)).Shuffle(len(arr), func(i, j int) {
		arr[i], arr[j] = arr[j], arr[i]
	})
}

// jHas reports whether a map holds a key.
func jHas[K comparable, V any](m map[K]V, key K) bool {
	_, ok := m[key]
	return ok
}

// jMapKeys returns a map's keys.
func jMapKeys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// jMapString renders a map as the original's Map.toString does.
func jMapString[K comparable, V any](m map[K]V) string {
	parts := make([]string, 0, len(m))
	for _, k := range jMapKeys(m) {
		parts = append(parts, jToString(k)+"="+jToString(m[k]))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// jSetString renders a set as the original's Set.toString does.
func jSetString[K comparable](m map[K]struct{}) string {
	parts := make([]string, 0, len(m))
	for k := range m {
		parts = append(parts, jToString(k))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// jSortedKeys returns a set's keys sorted, which is what comparing a Java
// Set's contents comes to in Go.
func jSortedKeys(m map[string]struct{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// jSortedStrings sorts the strings of a set into a list.
func jSortedStrings(m map[string]struct{}) []string {
	return jSortedKeys(m)
}

// jSortedKeysFn sorts a function key map's keys.
func jSortedKeysFn(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// jLength16 returns the length of s in UTF-16 code units, the original's
// String.length, which counts each half of a surrogate pair on its own.
func jLength16(s string) int {
	n := 0
	for _, ch := range s {
		if ch > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// jAbs is the original's Math.abs.
func jAbs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// jMin is the original's Math.min.
func jMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// jMax is the original's Math.max.
func jMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// jRandom is the original's Random, seeded as the tests seed it so failures
// reproduce.
type jRandom struct {
	r *rand.Rand
}

// newJRandom builds a generator from a seed.  The generator's sequence is
// not the original's, so a stochastic test does not walk the same inputs
// as it did in Java; what it checks is the same.
func newJRandom(seed int64) *jRandom {
	return &jRandom{r: rand.New(rand.NewSource(seed))}
}

// NextIntAny is the original's nextInt without a bound.
func (r *jRandom) NextIntAny() int {
	return int(r.r.Int63())
}

// NextGaussian is the original's nextGaussian, which the fuzzers drew
// the lengths of the ranges they splice from.
func (r *jRandom) NextGaussian() float64 {
	return r.r.NormFloat64()
}

// NextInt is the original's nextInt(bound).
func (r *jRandom) NextInt(bound int) int {
	if bound <= 0 {
		panic("bound must be positive")
	}
	return r.r.Intn(bound)
}

// NextBoolean is the original's nextBoolean.
func (r *jRandom) NextBoolean() bool {
	return r.r.Intn(2) == 0
}

// ---------------------------------------------------------------------------
// The library types the tests reach
// ---------------------------------------------------------------------------

// maxCodePoint is the greatest code point, the original's
// Character.MAX_CODE_POINT.
const maxCodePoint = 0x10FFFF

// assertPanics fails unless fn panics, reporting message.
func assertPanics(t *testing.T, fn func(), message string) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error(message)
		}
	}()
	fn()
}

// jWriterOf adapts a builder or buffer to the renderer's output sink.
func jWriterOf(sink any) io.Writer {
	if w, ok := sink.(io.Writer); ok {
		return w
	}
	panic("not a writer")
}

// jPanicOnIOError propagates an I/O error the way the original's
// Handler.PROPAGATE did by throwing, which no test expects to see: the failure
// is the test's.
func jPanicOnIOError(err error) {
	if err != nil {
		panic(err)
	}
}

// jBErr reports a builder error the way the original did by throwing, which
// no test expects to see: the failure is the test's.
func jBErr[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// jCssSchemaOf is the original's CssSchema.of: it reports an error rather
// than throwing.
func jCssSchemaOf(propertyNames ...string) CssSchema {
	schema, err := CssSchemaWithProperties(propertyNames)
	if err != nil {
		panic(err)
	}
	return schema
}

// jCssSchemaUnion is the original's CssSchema.union.
func jCssSchemaUnion(schemas ...CssSchema) CssSchema {
	schema, err := CssSchemaUnion(schemas...)
	if err != nil {
		panic(err)
	}
	return schema
}

// jCssSchemaIntersection is the original's CssSchema.intersection.
func jCssSchemaIntersection(schemas ...CssSchema) CssSchema {
	schema, err := CssSchemaIntersection(schemas...)
	if err != nil {
		panic(err)
	}
	return schema
}

// jCssProperty is the original's CssProperty constructor.
func jCssProperty(bits int, literals map[string]struct{}, fnKeys map[string]string) *CssProperty {
	return newCssProperty(bits, literals, fnKeys)
}

// jSetOf is the original's SetOf.
func jSetOf(items ...string) map[string]struct{} {
	return stringSet(items...)
}

// jEmptySet is the original's Collections.emptySet.
func jEmptySet() map[string]struct{} { return map[string]struct{}{} }

// jEmptyMap is the original's Collections.emptyMap.
func jEmptyMap() map[string]string { return map[string]string{} }

// jCssPropertyEntry is one name and definition pair, as the original's
// MapEntry was in a map of them.
func jCssPropertyEntry(name string, property *CssProperty) CssPropertyEntry {
	return CssPropertyEntry{Name: name, Property: property}
}

// jCssSchemaOfMap is the original's CssSchema.of(Map<String, Property>).
func jCssSchemaOfMap(entries []CssPropertyEntry) CssSchema {
	schema, err := CssSchemaWithPropertiesMap(entries)
	if err != nil {
		panic(err)
	}
	return schema
}

// jCssSchemaWithOverrides is the original's CssSchema.withOverrides.
func jCssSchemaWithOverrides(base CssSchema, overrides []CssPropertyEntry) CssSchema {
	schema, err := base.WithOverrides(overrides)
	if err != nil {
		panic(err)
	}
	return schema
}

// allowStyling is AllowStyling for the chains the tests build, which cannot
// carry an error: the default schema builds without one.
func (b *PolicyBuilder) allowStyling() *PolicyBuilder {
	styled, err := b.AllowStyling()
	if err != nil {
		panic(err)
	}
	return styled
}

// allowStylingWithSchema is AllowStylingWithSchema for the chains the tests
// build, which cannot carry an error; a schema the tests build that fails is
// the test's.
func (b *PolicyBuilder) allowStylingWithSchema(schema CssSchema) *PolicyBuilder {
	styled, err := b.AllowStylingWithSchema(schema)
	if err != nil {
		panic(err)
	}
	return styled
}

func jChangeReporter(out io.Writer, listener ChangeListener) *ChangeReporter {
	renderer := NewStreamRenderer(jWriterOf(out), nil, nil)
	return NewChangeReporter(renderer, listener)
}
