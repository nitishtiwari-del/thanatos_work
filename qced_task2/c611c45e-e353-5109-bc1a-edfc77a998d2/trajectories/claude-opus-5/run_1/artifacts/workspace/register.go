// ⚡️ Fiber is an Express inspired web framework written in Go with ☕️
// 🤖 Github Repository: https://github.com/gofiber/fiber
// 📌 API Documentation: https://docs.gofiber.io

package fiber

// Register defines the interface of a route builder in which the path takes
// priority over the HTTP method. It is returned by Router.Route:
//
//	app.Route("/api").Get(list).Post(create)
//
// In Fiber v2 Router.Route took a callback that received a Router; the builder
// makes it possible to declare the methods of one path without repeating the
// path or nesting a function.
type Register interface {
	All(handler Handler, middleware ...Handler) Register
	Get(handler Handler, middleware ...Handler) Register
	Head(handler Handler, middleware ...Handler) Register
	Post(handler Handler, middleware ...Handler) Register
	Put(handler Handler, middleware ...Handler) Register
	Delete(handler Handler, middleware ...Handler) Register
	Connect(handler Handler, middleware ...Handler) Register
	Options(handler Handler, middleware ...Handler) Register
	Trace(handler Handler, middleware ...Handler) Register
	Patch(handler Handler, middleware ...Handler) Register

	Add(methods []string, handler Handler, middleware ...Handler) Register

	Route(path string) Register
}

var _ Register = (*Registering)(nil)

// Registering is the Register implementation Fiber ships with.
type Registering struct {
	app *App

	path string
}

// All registers the handler on all HTTP methods of the route path.
func (r *Registering) All(handler Handler, middleware ...Handler) Register {
	r.app.register(r.app.config.RequestMethods, r.path, nil, append([]Handler{handler}, middleware...)...)
	return r
}

// Get registers a route for GET methods on the route path. Like App.Get it
// registers the route for HEAD as well.
func (r *Registering) Get(handler Handler, middleware ...Handler) Register {
	return r.Add([]string{MethodGet, MethodHead}, handler, middleware...)
}

// Head registers a route for HEAD methods on the route path.
func (r *Registering) Head(handler Handler, middleware ...Handler) Register {
	return r.Add([]string{MethodHead}, handler, middleware...)
}

// Post registers a route for POST methods on the route path.
func (r *Registering) Post(handler Handler, middleware ...Handler) Register {
	return r.Add([]string{MethodPost}, handler, middleware...)
}

// Put registers a route for PUT methods on the route path.
func (r *Registering) Put(handler Handler, middleware ...Handler) Register {
	return r.Add([]string{MethodPut}, handler, middleware...)
}

// Delete registers a route for DELETE methods on the route path.
func (r *Registering) Delete(handler Handler, middleware ...Handler) Register {
	return r.Add([]string{MethodDelete}, handler, middleware...)
}

// Connect registers a route for CONNECT methods on the route path.
func (r *Registering) Connect(handler Handler, middleware ...Handler) Register {
	return r.Add([]string{MethodConnect}, handler, middleware...)
}

// Options registers a route for OPTIONS methods on the route path.
func (r *Registering) Options(handler Handler, middleware ...Handler) Register {
	return r.Add([]string{MethodOptions}, handler, middleware...)
}

// Trace registers a route for TRACE methods on the route path.
func (r *Registering) Trace(handler Handler, middleware ...Handler) Register {
	return r.Add([]string{MethodTrace}, handler, middleware...)
}

// Patch registers a route for PATCH methods on the route path.
func (r *Registering) Patch(handler Handler, middleware ...Handler) Register {
	return r.Add([]string{MethodPatch}, handler, middleware...)
}

// Add allows you to specify multiple HTTP methods to register on the route path.
func (r *Registering) Add(methods []string, handler Handler, middleware ...Handler) Register {
	r.app.register(methods, r.path, nil, append([]Handler{handler}, middleware...)...)
	return r
}

// Route returns a new Register for a path nested under the current one.
func (r *Registering) Route(path string) Register {
	// Create new register
	return &Registering{
		app:  r.app,
		path: getGroupPath(r.path, path),
	}
}
