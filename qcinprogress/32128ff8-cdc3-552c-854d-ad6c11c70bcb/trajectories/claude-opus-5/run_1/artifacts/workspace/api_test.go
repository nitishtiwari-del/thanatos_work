package jinja

import (
	"math/big"
	"testing"
)

// TestAPISignatures fails to compile if a declaration of the public API is
// missing or has a different signature.
func TestAPISignatures(t *testing.T) {
	var (
		_ func() Value                = None
		_ func(bool) Value            = Bool
		_ func(int64) Value           = Int
		_ func(*big.Int) Value        = BigInt
		_ func(float64) Value         = Float
		_ func(string) Value          = Str
		_ func(string) Value          = Markup
		_ func(...Value) Value        = List
		_ func(...Value) Value        = Tuple
		_ func(Value) string          = TypeName
		_ func(Value) string          = Repr
		_ func(Value) (string, error) = ToString
		_ func(Value) (bool, error)   = Truthy
		_ func() *Dict                = NewDict
		_ func(string, string) *Error = NewError

		_ func(Options) (*Environment, error) = NewEnvironment
		_ func(Options) (*Environment, error) = NewSandboxedEnvironment
		_ func(Options) (*Environment, error) = NewImmutableSandboxedEnvironment
		_ func(Options) (*Environment, error) = NewNativeEnvironment

		_ func(Value, []Value, *Dict) (Value, error) = Call
		_ func(string, Func) Value                   = NewFunc

		_ func(map[string]string) Loader           = DictLoader
		_ func(func(string) (string, bool)) Loader = FunctionLoader
		_ func(...Loader) Loader                   = ChoiceLoader
		_ func(map[string]Loader, string) Loader   = PrefixLoader
		_ UndefinedKind                            = DefaultUndefined
		_ []UndefinedKind                          = []UndefinedKind{StrictUndefined, ChainableUndefined, DebugUndefined}
		_                                          = SelectAutoescape{EnabledExtensions: nil, DisabledExtensions: nil,
			DefaultForString: true, Default: false}
	)
	var d *Dict = NewDict()
	var _ func(Value, Value) error = d.Set
	var _ func() int = d.Len
	var _ func() []Value = d.Keys
	var _ func(Value) (Value, bool) = d.Get
	var _ Value = d

	opts := Options{
		BlockStart: "{%", BlockEnd: "%}", VariableStart: "{{", VariableEnd: "}}",
		CommentStart: "{#", CommentEnd: "#}", LineStatementPrefix: "", LineCommentPrefix: "",
		TrimBlocks: false, LstripBlocks: false, NewlineSequence: "\n",
		KeepTrailingNewline: false, Autoescape: false, AutoescapeSelect: nil,
		Undefined: DefaultUndefined, Finalize: nil, Unoptimized: false,
		Extensions: nil, Loader: nil,
	}
	env, err := NewEnvironment(opts)
	if err != nil {
		t.Fatal(err)
	}
	var _ func(string, Func) = env.AddFilter
	var _ func(string, Func) = env.AddTest
	var _ func(string, Value) = env.AddGlobal
	var _ func(string) error = env.Parse
	var _ func(string, *Dict) (*Template, error) = env.FromString
	var _ func(string, *Dict) (*Template, error) = env.GetTemplate
	var _ func([]string, *Dict) (*Template, error) = env.SelectTemplate
	var _ func(Value, *Dict) (*Template, error) = env.GetOrSelectTemplate
	var _ func(bool) = env.InstallNullTranslations
	var _ func(Func, Func, bool) = env.InstallGettextCallables

	tmpl, err := env.FromString("{% macro m() %}x{% endmacro %}", nil)
	if err != nil {
		t.Fatal(err)
	}
	var _ func() string = tmpl.Name
	var _ func(*Dict) (string, error) = tmpl.Render
	var _ func(*Dict) (Value, error) = tmpl.RenderValue
	var _ func(*Dict) (*Module, error) = tmpl.MakeModule
	var _ func() (*Module, error) = tmpl.DefaultModule

	mod, err := tmpl.DefaultModule()
	if err != nil {
		t.Fatal(err)
	}
	var _ func() string = mod.String
	var _ func(string) (Value, bool) = mod.Get
	var _ func() Value = mod.Value

	e := &Error{Class: "TypeError", Message: "m", Lineno: 1, Name: "n"}
	if e.Error() != "TypeError: m" {
		t.Errorf("Error(): %s", e.Error())
	}
}
