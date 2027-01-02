//go:build js && wasm

// Package client is the runtime used by generated Linear Desktop WASM bindings.
package client

import (
	"context"
	"errors"
	"fmt"

	"github.com/23jdd/Linear/desktop/protocol"
	"github.com/23jdd/Linear/fetch"
)

// Call sends a same-origin MessagePack RPC request using the browser Fetch API.
// In a synchronous UI callback, call it from a goroutine to avoid blocking the
// browser's event loop. The generated client provides strongly typed wrappers.
func Call(ctx context.Context, service, method string, dest any, args ...any) error {
	input := protocol.Request{Args: make([][]byte, len(args))}
	for i, arg := range args {
		encoded, err := protocol.Encode(arg)
		if err != nil {
			return err
		}
		input.Args[i] = encoded
	}
	body, err := protocol.Encode(input)
	if err != nil {
		return err
	}
	if len(body) > protocol.MaxMessageSize {
		return errors.New("linear: request too large")
	}
	response, err := fetch.Post(protocol.RPCPath+service+"/"+method).Context(ctx).Header("Content-Type", protocol.ContentType).Bytes(body).Send()
	if err != nil {
		return err
	}
	if !response.OK() {
		return fmt.Errorf("linear: RPC HTTP %d", response.Status)
	}
	data, err := response.Bytes()
	if err != nil {
		return err
	}
	var output protocol.Response
	if err := protocol.Decode(data, &output); err != nil {
		return err
	}
	if output.Error != "" {
		return errors.New(output.Error)
	}
	if dest != nil {
		return protocol.Decode(output.Value, dest)
	}
	return nil
}
