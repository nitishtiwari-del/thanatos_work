package nunjucks

import (
	"errors"
	"sort"

	"github.com/mozilla/nunjucks/internal/jsval"
)

// Context holds the values a template reads.
type Context struct {
	obj *jsval.Object
}

// NewContext returns an empty context.
func NewContext() *Context {
	return &Context{obj: jsval.NewObject()}
}

// ErrContextNotObject reports JSON that is not an object where a context was
// expected.
var ErrContextNotObject = errors.New("context must be a JSON object")

// ContextFromJSON reads a context from a JSON object, keeping the order in
// which its keys appear.
func ContextFromJSON(data []byte) (*Context, error) {
	val, err := jsval.ParseJSON(string(data))
	if err != nil {
		return nil, err
	}
	obj, ok := val.(*jsval.Object)
	if !ok {
		return nil, ErrContextNotObject
	}
	return &Context{obj: obj}, nil
}

// Set adds a value to the context. Go values are converted to their template
// equivalents: numbers become numbers, maps become objects, slices become
// arrays and nil becomes null.
func (c *Context) Set(name string, value any) {
	c.obj.Set(name, toValue(value))
}

// GetString returns the value of a name when the context holds a string
// under it.
func (c *Context) GetString(name string) (string, bool) {
	s, ok := c.obj.Get(name).(string)
	return s, ok
}

// object returns the values of the context.
func (c *Context) object() *jsval.Object {
	if c == nil {
		return jsval.NewObject()
	}
	return c.obj
}

// toValue converts a Go value to a template value. The keys of a map are
// sorted, because a Go map has no order of its own.
func toValue(value any) jsval.Value {
	switch v := value.(type) {
	case nil:
		return jsval.Null
	case bool, string, float64:
		return v
	case int:
		return float64(v)
	case int8:
		return float64(v)
	case int16:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case uint:
		return float64(v)
	case uint8:
		return float64(v)
	case uint16:
		return float64(v)
	case uint32:
		return float64(v)
	case uint64:
		return float64(v)
	case float32:
		return float64(v)
	case []any:
		items := jsval.NewArray()
		for _, item := range v {
			items.Push(toValue(item))
		}
		return items
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		obj := jsval.NewObject()
		for _, k := range keys {
			obj.Set(k, toValue(v[k]))
		}
		return obj
	case *jsval.Object, *jsval.Array, *jsval.Function, *jsval.SafeString, *jsval.RegExp:
		return v
	}
	return jsval.Undefined
}
