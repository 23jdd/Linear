// Package protocol defines the wire format shared by native services and WASM clients.
package protocol

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/ugorji/go/codec"
)

const (
	RPCPath        = "/__linear/rpc/"
	ContentType    = "application/msgpack"
	MaxMessageSize = 8 << 20
)

// ID returns a stable identifier independent of registration and generation order.
func ID(name string) string {
	sum := sha256.Sum256([]byte(name))
	return hex.EncodeToString(sum[:8])
}

func ServiceID(packagePath, name string) string { return ID(packagePath + "." + name) }
func MethodID(name string) string               { return ID(name) }

// Each argument has its own MessagePack value, so the server decodes directly
// into the declared Go parameter type instead of coercing untyped JSON numbers.
type Request struct {
	Args [][]byte `codec:"args"`
}

type Response struct {
	Value []byte `codec:"value"`
	Error string `codec:"error"`
}

var handle = func() *codec.MsgpackHandle {
	h := &codec.MsgpackHandle{}
	h.WriteExt = true
	h.MaxDepth = 64
	h.MaxInitLen = 4096
	h.ErrorIfNoField = true
	return h
}()

func Encode(value any) ([]byte, error) {
	var data []byte
	err := codec.NewEncoderBytes(&data, handle).Encode(value)
	return data, err
}

func Decode(data []byte, dest any) error {
	if len(data) > MaxMessageSize {
		return fmt.Errorf("linear: message too large")
	}
	d := codec.NewDecoderBytes(data, handle)
	if err := d.Decode(dest); err != nil {
		return err
	}
	if d.NumBytesRead() != len(data) {
		return fmt.Errorf("linear: trailing MessagePack data")
	}
	return nil
}
