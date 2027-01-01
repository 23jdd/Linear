package fetch

import (
	"strings"
	"testing"
)

func TestBufferedResponse(t *testing.T) {
	r := &Response{Status: 201, Headers: map[string]string{"content-type": "application/json"}, body: []byte(`{"name":"Tom"}`)}
	if !r.OK() || r.Header("Content-Type") != "application/json" || r.Header("missing") != "" {
		t.Fatal("response metadata")
	}
	buf, err := r.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	buf[0] = 'x'
	var decoded struct{ Name string }
	if err := r.JSON(&decoded); err != nil || decoded.Name != "Tom" {
		t.Fatalf("decode: %+v %v", decoded, err)
	}
	text, err := r.Text()
	if err != nil || text != `{"name":"Tom"}` {
		t.Fatalf("text: %q %v", text, err)
	}
	if err := r.JSON(nil); err == nil {
		t.Fatal("expected invalid JSON destination error")
	}
	e := &HTTPError{Status: 400, Response: &Response{Status: 400, StatusText: "Bad Request"}}
	if !strings.Contains(e.Error(), "400 Bad Request") || e.Response.OK() {
		t.Fatal(e)
	}
}
