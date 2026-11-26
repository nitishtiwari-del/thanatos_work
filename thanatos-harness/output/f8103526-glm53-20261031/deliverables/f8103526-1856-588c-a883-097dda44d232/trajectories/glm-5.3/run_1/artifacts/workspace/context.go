package nunjucks

// Context holds the variables, blocks and exports of one render.
type Context struct {
	env      *Environment
	ctx      *Obj
	blocks   map[string][]*blockFunc
	exported []string
}

// NewContext builds a context from a variable object.
func NewContext(vars *Obj, blocks map[string][]*blockFunc, env *Environment) *Context {
	c := &Context{env: env, ctx: NewObj(), blocks: map[string][]*blockFunc{}}
	if vars != nil {
		for _, k := range vars.Keys() {
			if v, ok := vars.Get(k); ok {
				c.ctx.Set(k, v)
			}
		}
	}
	if blocks != nil {
		for name, fns := range blocks {
			for _, fn := range fns {
				c.AddBlock(name, fn)
			}
		}
	}
	return c
}

// lookup finds a variable, preferring the context and falling back to the
// environment globals, which is the order the original uses.
func (c *Context) lookup(name string) Value {
	if c.env.hasGlobal(name) && !c.ctx.Has(name) {
		return c.env.global(name)
	}
	if v, ok := c.ctx.Get(name); ok {
		return v
	}
	return objectPrototypeLookup(name)
}

// setVariable stores a variable.
func (c *Context) setVariable(name string, val Value) { c.ctx.Set(name, val) }

// getVariables returns the variables of the context.
func (c *Context) getVariables() *Obj { return c.ctx }

// addBlock registers a block, keeping the order of registration.
func (c *Context) AddBlock(name string, fn *blockFunc) {
	c.blocks[name] = append(c.blocks[name], fn)
}

// getBlock returns the first registered block with the given name.
func (c *Context) getBlock(name string) (*blockFunc, *jsError) {
	list := c.blocks[name]
	if len(list) == 0 {
		return nil, newJSError("Error", "unknown block \""+name+"\"")
	}
	return list[0], nil
}

// getSuper finds the block after the given one, for super calls.
func (c *Context) getSuper(name string, block *blockFunc) (*blockFunc, *jsError) {
	list := c.blocks[name]
	idx := -1
	for i, b := range list {
		if b == block {
			idx = i
			break
		}
	}
	if idx == -1 || idx+1 >= len(list) {
		return nil, newJSError("Error", "no super block available for \""+name+"\"")
	}
	return list[idx+1], nil
}

// addExport records a name as exported.
func (c *Context) addExport(name string) { c.exported = append(c.exported, name) }

// getExported returns the exported variables.
func (c *Context) getExported() *Obj {
	out := NewObj()
	for _, name := range c.exported {
		v, _ := c.ctx.Get(name)
		out.Set(name, v)
	}
	return out
}

// objectPrototypeValue returns the values of Object.prototype members that
// templates can reach through a plain object, matching the original where
// lookups fall through to the prototype.
func objectPrototypeValue(name string) (Value, bool) {
	member, ok := objectMembers[name]
	if !ok {
		return nil, false
	}
	return newFunc(name, func(args []Value) (Value, *jsError) {
		receiver := NewObj()
		if len(args) > 0 {
			if o, ok := args[len(args)-1].(*Obj); ok {
				receiver = o
			}
		}
		return member(receiver, args)
	}), true
}

// objectPrototypeLookup returns an Object.prototype member, or undefined.
func objectPrototypeLookup(name string) Value {
	switch name {
	case "__proto__":
		return Null{}
	}
	if v, ok := objectPrototypeValue(name); ok {
		return v
	}
	if isObjectPrototypeName(name) {
		return newFunc(name, func(args []Value) (Value, *jsError) {
			return Undefined{}, nil
		})
	}
	return Undefined{}
}

// objectPrototypeNames are the own property names of Object.prototype, which
// are visible through the in operator and property access.
var objectPrototypeNames = map[string]bool{
	"constructor":          true,
	"__defineGetter__":     true,
	"__defineSetter__":     true,
	"hasOwnProperty":       true,
	"__lookupGetter__":     true,
	"__lookupSetter__":     true,
	"isPrototypeOf":        true,
	"propertyIsEnumerable": true,
	"toString":             true,
	"valueOf":              true,
	"__proto__":            true,
	"toLocaleString":       true,
}

func isObjectPrototypeName(name string) bool { return objectPrototypeNames[name] }
