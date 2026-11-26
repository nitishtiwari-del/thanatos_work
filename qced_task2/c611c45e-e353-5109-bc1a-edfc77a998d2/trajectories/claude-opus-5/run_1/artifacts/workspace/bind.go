// ⚡️ Fiber is an Express inspired web framework written in Go with ☕️
// 🤖 Github Repository: https://github.com/gofiber/fiber
// 📌 API Documentation: https://docs.gofiber.io

package fiber

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/gofiber/fiber/v3/binder"
	"github.com/gofiber/utils/v2"
)

// Bind is the request binder of a context. It replaces the BodyParser,
// CookieParser, ParamsParser, QueryParser and ReqHeaderParser methods of
// Fiber v2 with a single extensible entry point:
//
//	c.Bind().Body(&out)
//	c.Bind().Query(&out)
//	c.Bind().Must().JSON(&out)
type Bind struct {
	ctx Ctx
	// should reports whether binding errors are handed back to the caller
	// untouched. It is the default; Must() switches it off.
	should bool
}

// Should makes the binder return binding errors to the caller without
// touching the response. This is the default behaviour.
func (b *Bind) Should() *Bind {
	b.should = true

	return b
}

// Must makes the binder answer a failed binding with 400 Bad Request. The
// returned *Error is passed to the configured ErrorHandler like any other
// handler error.
func (b *Bind) Must() *Bind {
	b.should = false

	return b
}

// reset puts the binder back into its default state. It runs after every
// binding so that a Must() call only affects the binding it was chained to.
func (b *Bind) reset() {
	b.should = true
}

// returnErr applies the error handling strategy selected by Should/Must.
func (b *Bind) returnErr(err error) error {
	should := b.should
	b.reset()

	if err == nil {
		return nil
	}

	if should {
		return err
	}

	return NewError(StatusBadRequest, "Bad request: "+err.Error())
}

// validateStruct runs the configured StructValidator, if any, on out.
func (b *Bind) validateStruct(out any) error {
	validator := b.ctx.App().config.StructValidator
	if validator == nil {
		return nil
	}

	return validator.Validate(out)
}

// bind runs a binder and then the struct validator, applying the error
// handling strategy to both.
func (b *Bind) bind(out any, bindFn func() error) error {
	if err := bindFn(); err != nil {
		return b.returnErr(err)
	}

	return b.returnErr(b.validateStruct(out))
}

// splitting reports whether comma separated values should be expanded into
// slices, as configured by Config.EnableSplittingOnParsers.
func (b *Bind) splitting() bool {
	return b.ctx.App().config.EnableSplittingOnParsers
}

// Custom binds the request to out using the custom binder registered under
// name with App.RegisterCustomBinder.
func (b *Bind) Custom(name string, dest any) error {
	for _, customBinder := range b.ctx.App().customBinders {
		if customBinder.Name() != name {
			continue
		}

		return b.bind(dest, func() error { return customBinder.Parse(b.ctx, dest) })
	}

	return b.returnErr(fmt.Errorf("bind: custom binder %q is not registered", name))
}

// Header binds the request headers to out, using the "header" struct tag.
//
// It replaces Ctx.ReqHeaderParser from Fiber v2.
func (b *Bind) Header(out any) error {
	return b.bind(out, func() error {
		return (&binder.HeaderBinding{EnableSplitting: b.splitting()}).Bind(b.ctx.Request(), out)
	})
}

// RespHeader binds the response headers to out, using the "respHeader" struct
// tag.
func (b *Bind) RespHeader(out any) error {
	return b.bind(out, func() error {
		return (&binder.RespHeaderBinding{EnableSplitting: b.splitting()}).Bind(b.ctx.Response(), out)
	})
}

// Cookie binds the request cookies to out, using the "cookie" struct tag.
//
// It replaces Ctx.CookieParser from Fiber v2.
func (b *Bind) Cookie(out any) error {
	return b.bind(out, func() error {
		return (&binder.CookieBinding{EnableSplitting: b.splitting()}).Bind(b.ctx.Request(), out)
	})
}

// Query binds the query string to out, using the "query" struct tag.
//
// It replaces Ctx.QueryParser from Fiber v2.
func (b *Bind) Query(out any) error {
	return b.bind(out, func() error {
		return (&binder.QueryBinding{EnableSplitting: b.splitting()}).Bind(b.ctx.Request(), out)
	})
}

// JSON binds the request body to out, decoding it with Config.JSONDecoder.
func (b *Bind) JSON(out any) error {
	return b.bind(out, func() error {
		return (&binder.JSONBinding{}).Bind(b.ctx.Body(), b.ctx.App().config.JSONDecoder, out)
	})
}

// XML binds the request body to out, decoding it with Config.XMLDecoder.
func (b *Bind) XML(out any) error {
	return b.bind(out, func() error {
		return (&binder.XMLBinding{}).Bind(b.ctx.Body(), b.ctx.App().config.XMLDecoder, out)
	})
}

// CBOR binds the request body to out, decoding it with Config.CBORDecoder.
func (b *Bind) CBOR(out any) error {
	return b.bind(out, func() error {
		return (&binder.CBORBinding{}).Bind(b.ctx.Body(), b.ctx.App().config.CBORDecoder, out)
	})
}

// MsgPack binds the request body to out, decoding it with
// Config.MsgPackDecoder.
func (b *Bind) MsgPack(out any) error {
	return b.bind(out, func() error {
		return (&binder.MsgPackBinding{}).Bind(b.ctx.Body(), b.ctx.App().config.MsgPackDecoder, out)
	})
}

// Form binds the request body to out, using the "form" struct tag. Both
// application/x-www-form-urlencoded and multipart/form-data bodies are
// supported; file parts of a multipart body are bound to
// *multipart.FileHeader and []*multipart.FileHeader fields.
func (b *Bind) Form(out any) error {
	return b.bind(out, func() error {
		bind := &binder.FormBinding{EnableSplitting: b.splitting()}

		if strings.HasPrefix(b.contentType(), MIMEMultipartForm) {
			return bind.BindMultipart(b.ctx.Request(), out)
		}

		return bind.Bind(b.ctx.Request(), out)
	})
}

// URI binds the route parameters to out, using the "uri" struct tag.
//
// It replaces Ctx.ParamsParser from Fiber v2.
func (b *Bind) URI(out any) error {
	return b.bind(out, func() error {
		return (&binder.URIBinding{}).Bind(b.ctx.Route().Params, b.ctx.Params, out)
	})
}

// Body binds the request body to out, picking the binder that matches the
// Content-Type of the request. Custom binders registered with
// App.RegisterCustomBinder are consulted first.
//
// It replaces Ctx.BodyParser from Fiber v2. Unlike v2, a body with no
// Content-Type at all is rejected with ErrUnprocessableEntity as well.
func (b *Bind) Body(out any) error {
	ctype := b.contentType()

	// Check custom binders first
	for _, customBinder := range b.ctx.App().customBinders {
		for _, mime := range customBinder.MIMETypes() {
			if mime != ctype {
				continue
			}

			return b.bind(out, func() error { return customBinder.Parse(b.ctx, out) })
		}
	}

	// Parse body accordingly
	switch ctype {
	case MIMEApplicationJSON:
		return b.JSON(out)
	case MIMETextXML, MIMEApplicationXML:
		return b.XML(out)
	case MIMEApplicationCBOR:
		return b.CBOR(out)
	case MIMEApplicationMsgPack, MIMEApplicationMsgPackXExperimental:
		return b.MsgPack(out)
	case MIMEApplicationForm, MIMEMultipartForm:
		return b.Form(out)
	}

	// Every JSON flavoured media type, e.g. application/problem+json
	if strings.HasSuffix(ctype, "json") {
		return b.JSON(out)
	}

	// No suitable content type found
	return b.returnErr(ErrUnprocessableEntity)
}

// All binds the request to out from every source at once. Sources are applied
// from the lowest to the highest precedence, so a value found in a source with
// a higher precedence wins:
//
//	cookies < headers < query < body < route parameters
//
// A source that cannot be read, for example a body whose Content-Type has no
// binder, is skipped instead of failing the whole binding.
func (b *Bind) All(out any) error {
	should := b.should

	outVal := reflect.ValueOf(out)
	if outVal.Kind() != reflect.Pointer || outVal.IsNil() {
		return b.returnErr(errors.New("bind: out must be a non-nil pointer"))
	}

	sources := []func(any) error{
		b.Cookie,
		b.Header,
		b.Query,
		b.Body,
		b.URI,
	}

	for _, source := range sources {
		// Each source binds into its own value; errors of sources that do not
		// apply to this request must not fail the whole binding. The sources
		// run in Should mode so that they never touch the response.
		b.should = true

		tmp := reflect.New(outVal.Type().Elem()).Interface()
		if err := source(tmp); err != nil {
			continue
		}

		mergeBoundValues(out, tmp)
	}

	b.should = should
	return b.returnErr(b.validateStruct(out))
}

// mergeBoundValues copies every field of src that holds a non-zero value into
// dst. It is used by All to layer the sources on top of each other without a
// later source resetting the fields an earlier one has filled in.
func mergeBoundValues(dst, src any) {
	dstVal := reflect.ValueOf(dst).Elem()
	srcVal := reflect.ValueOf(src).Elem()

	if dstVal.Kind() != reflect.Struct {
		if !srcVal.IsZero() {
			dstVal.Set(srcVal)
		}
		return
	}

	for i := range dstVal.NumField() {
		if !dstVal.Field(i).CanSet() || srcVal.Field(i).IsZero() {
			continue
		}
		dstVal.Field(i).Set(srcVal.Field(i))
	}
}

// contentType returns the media type of the request body, lowercased and
// stripped of any parameters such as "; charset=utf-8".
func (b *Bind) contentType() string {
	ctype := utils.ToLower(b.ctx.App().getString(b.ctx.Request().Header.ContentType()))
	ctype = utils.ParseVendorSpecificContentType(ctype)

	if end := strings.IndexByte(ctype, ';'); end != -1 {
		ctype = ctype[:end]
	}

	return utils.Trim(ctype, ' ')
}
