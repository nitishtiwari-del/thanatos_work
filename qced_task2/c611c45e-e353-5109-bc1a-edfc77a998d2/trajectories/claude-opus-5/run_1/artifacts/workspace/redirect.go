// ⚡️ Fiber is an Express inspired web framework written in Go with ☕️
// 🤖 Github Repository: https://github.com/gofiber/fiber
// 📌 API Documentation: https://docs.gofiber.io

package fiber

import (
	"net/url"
	"strings"
	"sync"

	"github.com/valyala/bytebufferpool"
)

// FlashCookieName is the name of the cookie the redirect flash messages and
// the old input data are stored in between two requests.
const FlashCookieName = "fiber_flash"

// OldInputDataPrefix prefixes the keys of the request input that WithInput
// stored, so that messages and old input can share one cookie.
const OldInputDataPrefix = "old_input_data_"

// redirectPool keeps the Redirect values of finished requests around for reuse.
var redirectPool = sync.Pool{
	New: func() any {
		return &Redirect{
			status: StatusFound,
		}
	},
}

// redirectionMsg is a single flash message or old input value.
type redirectionMsg struct {
	key        string
	value      string
	isOldInput bool
}

// redirectionMsgs is the list of flash messages of one request.
type redirectionMsgs []redirectionMsg

// Redirect is a struct that holds the redirect reference of a Ctx.
//
// It replaces the Ctx.Redirect, Ctx.RedirectToRoute and Ctx.RedirectBack
// methods of Fiber v2 with a small builder that can also carry flash messages
// over to the request the client is redirected to.
type Redirect struct {
	c        *DefaultCtx // Embed ctx
	messages redirectionMsgs
	status   int // Status code of redirection. Default: StatusFound
}

// RedirectConfig is a config to use with Redirect().Route()
// We should use map instead of structs.
type RedirectConfig struct {
	Params  Map               // Route parameters
	Queries map[string]string // Query map
}

// AcquireRedirect returns an empty Redirect object from the pool.
//
// The returned Redirect object may be returned to the pool with
// ReleaseRedirect when no longer needed. This allows reducing GC load.
func AcquireRedirect() *Redirect {
	redirect, ok := redirectPool.Get().(*Redirect)
	if !ok {
		panic(errRedirectTypeAssert)
	}

	return redirect
}

// ReleaseRedirect returns the Redirect object acquired with AcquireRedirect to
// the pool.
//
// Do not access the released Redirect object, otherwise data races may occur.
func ReleaseRedirect(r *Redirect) {
	r.release()
	redirectPool.Put(r)
}

func (r *Redirect) release() {
	r.status = StatusFound
	r.messages = r.messages[:0]
	r.c = nil
}

// Status sets the status code of the redirection.
// If the status is not specified, it defaults to StatusFound (302).
func (r *Redirect) Status(code int) *Redirect {
	r.status = code

	return r
}

// With adds a key/value pair that is available as a flash message to the
// request the client is redirected to.
func (r *Redirect) With(key, value string) *Redirect {
	r.messages = append(r.messages, redirectionMsg{
		key:   key,
		value: value,
	})

	return r
}

// WithInput carries the input of the current request over to the request the
// client is redirected to, where it can be read back with OldInput.
//
// Query strings, form bodies and multipart form bodies are supported; the
// source is picked from the Content-Type of the current request.
func (r *Redirect) WithInput() *Redirect {
	// Get content-type
	ctype := r.c.app.getString(r.c.fasthttp.Request.Header.ContentType())
	if end := strings.IndexByte(ctype, ';'); end != -1 {
		ctype = ctype[:end]
	}

	switch ctype {
	case MIMEApplicationForm:
		r.c.fasthttp.PostArgs().VisitAll(func(key, val []byte) {
			r.messages = append(r.messages, redirectionMsg{
				key:        r.c.app.getString(key),
				value:      r.c.app.getString(val),
				isOldInput: true,
			})
		})
	case MIMEMultipartForm:
		multipartForm, err := r.c.fasthttp.MultipartForm()
		if err != nil {
			return r
		}
		for key, values := range multipartForm.Value {
			if len(values) == 0 {
				continue
			}
			r.messages = append(r.messages, redirectionMsg{
				key:        key,
				value:      values[0],
				isOldInput: true,
			})
		}
	default:
		r.c.fasthttp.QueryArgs().VisitAll(func(key, val []byte) {
			r.messages = append(r.messages, redirectionMsg{
				key:        r.c.app.getString(key),
				value:      r.c.app.getString(val),
				isOldInput: true,
			})
		})
	}

	return r
}

// Messages returns the flash messages that the request which redirected here
// added with With.
func (r *Redirect) Messages() map[string]string {
	msgs := r.c.redirectionMessages()
	flashMessages := make(map[string]string, len(msgs))

	for _, msg := range msgs {
		if !msg.isOldInput {
			flashMessages[msg.key] = msg.value
		}
	}

	return flashMessages
}

// Message returns a single flash message by key, or the empty string when the
// key was not set.
func (r *Redirect) Message(key string) string {
	msgs := r.c.redirectionMessages()

	for _, msg := range msgs {
		if msg.key == key && !msg.isOldInput {
			return msg.value
		}
	}
	return ""
}

// OldInputs returns the input of the request which redirected here, provided
// it called WithInput.
func (r *Redirect) OldInputs() map[string]string {
	msgs := r.c.redirectionMessages()
	oldInputs := make(map[string]string, len(msgs))

	for _, msg := range msgs {
		if msg.isOldInput {
			oldInputs[msg.key] = msg.value
		}
	}

	return oldInputs
}

// OldInput returns a single old input value by key, or the empty string when
// the key was not part of the previous request.
func (r *Redirect) OldInput(key string) string {
	msgs := r.c.redirectionMessages()

	for _, msg := range msgs {
		if msg.key == key && msg.isOldInput {
			return msg.value
		}
	}
	return ""
}

// To redirects to the URL derived from the specified path, with the configured
// status. If the status was not set, it defaults to StatusFound (302).
func (r *Redirect) To(location string) error {
	r.c.setCanonical(HeaderLocation, location)
	r.c.Status(r.status)

	r.setFlash()

	return nil
}

// Route redirects to the route registered in the app with the given name.
//
// If the status is not specified, it defaults to StatusFound (302).
// If you want to send queries or params to the route, you must use the
// RedirectConfig struct.
//
// It replaces Ctx.RedirectToRoute from Fiber v2.
func (r *Redirect) Route(name string, config ...RedirectConfig) error {
	// Check config
	cfg := RedirectConfig{}
	if len(config) > 0 {
		cfg = config[0]
	}

	// Get location from route name
	location, err := r.c.getLocationFromRoute(r.c.App().GetRoute(name), cfg.Params)
	if err != nil {
		return err
	}

	// Flag doesn't have queries
	if len(cfg.Queries) == 0 {
		return r.To(location)
	}

	queryText := bytebufferpool.Get()
	defer bytebufferpool.Put(queryText)

	i := 1
	for k, v := range cfg.Queries {
		_, _ = queryText.WriteString(k + "=" + v)

		if i != len(cfg.Queries) {
			_, _ = queryText.WriteString("&")
		}
		i++
	}

	return r.To(location + "?" + queryText.String())
}

// Back redirects to the URL of the Referer header. When the request carries no
// referer the fallback is used; without a fallback
// ErrRedirectBackNoFallback is returned.
//
// If the status is not specified, it defaults to StatusFound (302).
//
// It replaces Ctx.RedirectBack from Fiber v2.
func (r *Redirect) Back(fallback ...string) error {
	location := r.c.Get(HeaderReferer)
	if location == "" {
		if len(fallback) == 0 {
			err := ErrRedirectBackNoFallback
			r.c.Status(err.Code)

			return err
		}
		location = fallback[0]
	}

	return r.To(location)
}

// setFlash writes the pending flash messages and old input into the flash
// cookie. Keys and values are URL encoded, so they may contain any character.
func (r *Redirect) setFlash() {
	if len(r.messages) == 0 {
		return
	}

	values := make(url.Values, len(r.messages))
	for _, msg := range r.messages {
		key := msg.key
		if msg.isOldInput {
			key = OldInputDataPrefix + key
		}
		values.Set(key, msg.value)
	}

	r.c.Cookie(&Cookie{
		Name:        FlashCookieName,
		Value:       values.Encode(),
		Path:        "/",
		SessionOnly: true,
		HTTPOnly:    true,
		SameSite:    CookieSameSiteLaxMode,
	})

	r.messages = r.messages[:0]
}

// redirectionMessages parses the flash cookie of the incoming request once and
// expires it, so that the messages are only readable by the request they were
// redirected to.
func (c *DefaultCtx) redirectionMessages() redirectionMsgs {
	if c.flashMessages != nil {
		return c.flashMessages
	}

	// Mark the messages as parsed even when the cookie is missing or broken,
	// so that the work is not repeated for every lookup.
	c.flashMessages = redirectionMsgs{}

	cookieValue := c.Cookies(FlashCookieName)
	if cookieValue == "" {
		return c.flashMessages
	}

	// Expire the cookie, the messages are for this request only.
	c.ClearCookie(FlashCookieName)

	values, err := url.ParseQuery(cookieValue)
	if err != nil {
		return c.flashMessages
	}

	for key, vals := range values {
		if len(vals) == 0 {
			continue
		}

		msg := redirectionMsg{key: key, value: vals[0]}
		if after, ok := strings.CutPrefix(key, OldInputDataPrefix); ok {
			msg.key = after
			msg.isOldInput = true
		}

		c.flashMessages = append(c.flashMessages, msg)
	}

	return c.flashMessages
}
