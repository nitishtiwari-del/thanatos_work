package binder

import (
	"mime/multipart"

	"github.com/valyala/fasthttp"
)

// FormBinding binds a urlencoded or multipart request body to a struct using
// the "form" struct tag.
type FormBinding struct {
	EnableSplitting bool
}

// Name returns the binding name.
func (*FormBinding) Name() string {
	return formTag
}

// Bind parses an application/x-www-form-urlencoded body and returns the
// result.
func (b *FormBinding) Bind(req *fasthttp.Request, out any) error {
	data := make(map[string][]string)
	var err error

	req.PostArgs().VisitAll(func(key, val []byte) {
		if err != nil {
			return
		}

		err = formatBindData(formTag, out, data, string(key), string(val), b.EnableSplitting, true)
	})

	if err != nil {
		return err
	}

	return parse(formTag, out, data)
}

// BindMultipart parses a multipart/form-data body and returns the result.
// File parts are bound to *multipart.FileHeader and []*multipart.FileHeader
// fields, every other part is decoded like a regular form value.
func (b *FormBinding) BindMultipart(req *fasthttp.Request, out any) error {
	multipartForm, err := req.MultipartForm()
	if err != nil {
		return err //nolint:wrapcheck // fasthttp already returns a descriptive error
	}

	data := make(map[string][]string)
	for key, values := range multipartForm.Value {
		if err := formatBindData(formTag, out, data, key, values, b.EnableSplitting, true); err != nil {
			return err
		}
	}

	files := make(map[string][]*multipart.FileHeader)
	for key, values := range multipartForm.File {
		files[key] = append(files[key], values...)
	}

	if err := bindFiles(out, files); err != nil {
		return err
	}

	return parse(formTag, out, data)
}
