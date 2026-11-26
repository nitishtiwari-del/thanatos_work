package binder

import (
	"fmt"

	"github.com/gofiber/utils/v2"
)

// JSONBinding binds a JSON request body to a Go value.
type JSONBinding struct{}

// Name returns the binding name.
func (*JSONBinding) Name() string {
	return "json"
}

// Bind decodes body into out with the decoder configured on the app.
func (*JSONBinding) Bind(body []byte, jsonDecoder utils.JSONUnmarshal, out any) error {
	if err := jsonDecoder(body, out); err != nil {
		return fmt.Errorf("failed to unmarshal json: %w", err)
	}
	return nil
}

// XMLBinding binds an XML request body to a Go value.
type XMLBinding struct{}

// Name returns the binding name.
func (*XMLBinding) Name() string {
	return "xml"
}

// Bind decodes body into out with the decoder configured on the app.
func (*XMLBinding) Bind(body []byte, xmlDecoder utils.XMLUnmarshal, out any) error {
	if err := xmlDecoder(body, out); err != nil {
		return fmt.Errorf("failed to unmarshal xml: %w", err)
	}
	return nil
}

// CBORBinding binds a CBOR request body to a Go value.
type CBORBinding struct{}

// Name returns the binding name.
func (*CBORBinding) Name() string {
	return "cbor"
}

// Bind decodes body into out with the decoder configured on the app.
func (*CBORBinding) Bind(body []byte, cborDecoder utils.CBORUnmarshal, out any) error {
	if err := cborDecoder(body, out); err != nil {
		return fmt.Errorf("failed to unmarshal cbor: %w", err)
	}
	return nil
}

// MsgPackBinding binds a MessagePack request body to a Go value.
type MsgPackBinding struct{}

// Name returns the binding name.
func (*MsgPackBinding) Name() string {
	return "msgpack"
}

// Bind decodes body into out with the decoder configured on the app.
func (*MsgPackBinding) Bind(body []byte, msgPackDecoder utils.MsgPackUnmarshal, out any) error {
	if err := msgPackDecoder(body, out); err != nil {
		return fmt.Errorf("failed to unmarshal msgpack: %w", err)
	}
	return nil
}
