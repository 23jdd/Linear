//go:build !js

// Package rpc registers native Go services and exposes a typed MessagePack RPC handler.
package rpc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/23jdd/Linear/desktop/protocol"
)

type method struct {
	fn      reflect.Value
	args    []reflect.Type
	context bool
	value   bool
	failure bool
}
type Registry struct {
	mu       sync.RWMutex
	services map[string]map[string]method
}

func New() *Registry { return &Registry{services: make(map[string]map[string]method)} }

var errorType = reflect.TypeFor[error]()
var contextType = reflect.TypeFor[context.Context]()
var timeType = reflect.TypeFor[time.Time]()

// Register exposes exported methods of an explicitly registered service. All
// methods are validated before registration, so a failed registration is atomic.
// Methods accept serializable arguments, optionally context.Context first, and
// return nothing, error, T, or (T, error). Service implementations must be safe
// for concurrent requests; Register should be called before serving requests.
func (r *Registry) Register(service any) error {
	v := reflect.ValueOf(service)
	if !v.IsValid() || v.Kind() != reflect.Pointer || v.IsNil() || v.Type().Elem().Kind() != reflect.Struct || v.Type().Elem().Name() == "" {
		return errors.New("linear: service must be a non-nil pointer to a named struct")
	}
	t := v.Type().Elem()
	if strings.Contains(t.Name(), "[") {
		return errors.New("linear: generic service types are unsupported")
	}
	id := protocol.ServiceID(t.PkgPath(), t.Name())
	methods := make(map[string]method)
	for i := 0; i < v.NumMethod(); i++ {
		name := v.Type().Method(i).Name
		fn := v.Method(i)
		m, err := inspect(fn)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", t.Name(), name, err)
		}
		mid := protocol.MethodID(name)
		if _, ok := methods[mid]; ok {
			return errors.New("linear: method ID collision")
		}
		methods[mid] = m
	}
	if len(methods) == 0 {
		return errors.New("linear: service has no exported methods")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.services[id]; ok {
		return fmt.Errorf("linear: service %s already registered", t.Name())
	}
	r.services[id] = methods
	return nil
}

func inspect(fn reflect.Value) (method, error) {
	t := fn.Type()
	m := method{fn: fn}
	if t.IsVariadic() {
		return m, errors.New("variadic methods are unsupported")
	}
	for i := 0; i < t.NumIn(); i++ {
		a := t.In(i)
		if i == 0 && a == contextType {
			m.context = true
			continue
		}
		if err := serializable(a, map[reflect.Type]bool{}); err != nil {
			return m, err
		}
		m.args = append(m.args, a)
	}
	switch t.NumOut() {
	case 0:
	case 1:
		if t.Out(0) == errorType {
			m.failure = true
		} else {
			m.value = true
		}
	case 2:
		if t.Out(1) != errorType {
			return m, errors.New("second result must be error")
		}
		m.value, m.failure = true, true
	default:
		return m, errors.New("too many results")
	}
	if m.value {
		if err := serializable(t.Out(0), map[reflect.Type]bool{}); err != nil {
			return m, err
		}
	}
	return m, nil
}

func serializable(t reflect.Type, seen map[reflect.Type]bool) error {
	if seen[t] || t == timeType {
		return nil
	}
	seen[t] = true
	switch t.Kind() {
	case reflect.Bool, reflect.String, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return nil
	case reflect.Pointer, reflect.Slice, reflect.Array:
		return serializable(t.Elem(), seen)
	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			return fmt.Errorf("map key must be a string: %s", t)
		}
		return serializable(t.Elem(), seen)
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			if f.Anonymous {
				return fmt.Errorf("embedded model fields are unsupported: %s", f.Name)
			}
			if err := serializable(f.Type, seen); err != nil {
				return fmt.Errorf("field %s: %w", f.Name, err)
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported RPC type %s", t)
	}
}

func (r *Registry) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	contentType, _, _ := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if contentType != protocol.ContentType {
		http.Error(w, "expected MessagePack", http.StatusUnsupportedMediaType)
		return
	}
	path := strings.Split(strings.TrimPrefix(req.URL.Path, protocol.RPCPath), "/")
	if len(path) != 2 {
		http.NotFound(w, req)
		return
	}
	r.mu.RLock()
	m, ok := r.services[path[0]][path[1]]
	r.mu.RUnlock()
	if !ok {
		http.NotFound(w, req)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, req.Body, protocol.MaxMessageSize))
	if err != nil {
		http.Error(w, "request too large or unreadable", http.StatusRequestEntityTooLarge)
		return
	}
	var input protocol.Request
	if err := protocol.Decode(data, &input); err != nil || len(input.Args) != len(m.args) {
		http.Error(w, "invalid RPC arguments", http.StatusBadRequest)
		return
	}
	args := make([]reflect.Value, 0, len(m.args)+1)
	if m.context {
		args = append(args, reflect.ValueOf(req.Context()))
	}
	for i, t := range m.args {
		v := reflect.New(t)
		if err := protocol.Decode(input.Args[i], v.Interface()); err != nil {
			http.Error(w, "invalid RPC argument", http.StatusBadRequest)
			return
		}
		args = append(args, v.Elem())
	}
	result := invoke(m, args)
	body, err := protocol.Encode(result)
	if err != nil || len(body) > protocol.MaxMessageSize {
		http.Error(w, "RPC response too large or invalid", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", protocol.ContentType)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}

func invoke(m method, args []reflect.Value) (response protocol.Response) {
	defer func() {
		if recover() != nil {
			response = protocol.Response{Error: "native service panicked"}
		}
	}()
	results := m.fn.Call(args)
	if m.failure && !results[len(results)-1].IsNil() {
		response.Error = results[len(results)-1].Interface().(error).Error()
		if response.Error == "" {
			response.Error = "native service returned an error"
		}
		return
	}
	if m.value {
		var err error
		response.Value, err = protocol.Encode(results[0].Interface())
		if err != nil {
			response.Error = "native result cannot be encoded"
		}
	}
	return
}
