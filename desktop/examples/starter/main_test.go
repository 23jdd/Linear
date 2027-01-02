//go:build !js

package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"testing"
	"testing/fstest"
	"time"

	"github.com/23jdd/Linear/desktop"
	"github.com/23jdd/Linear/desktop/examples/starter/services"
	"github.com/23jdd/Linear/desktop/protocol"
)

func TestStarterNativeGreetingRPC(t *testing.T) {
	t.Setenv("LINEAR_DEV_ASSETS", "")
	app := desktop.New(&desktop.Options{Assets: fstest.MapFS{
		"app.wasm":     {Data: []byte("test wasm")},
		"wasm_exec.js": {Data: []byte("// loader")},
	}})
	defer app.Close()
	if err := app.RegisterService(&services.StarterService{}); err != nil {
		t.Fatal(err)
	}
	entry, err := app.Start()
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(entry)
	if err != nil {
		t.Fatal(err)
	}
	origin := u.Scheme + "://" + u.Host
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
	bootstrap, err := client.Get(entry)
	if err != nil {
		t.Fatal(err)
	}
	bootstrap.Body.Close()
	if bootstrap.StatusCode != http.StatusOK {
		t.Fatalf("session bootstrap HTTP %d", bootstrap.StatusCode)
	}
	arg, err := protocol.Encode("Linear")
	if err != nil {
		t.Fatal(err)
	}
	body, err := protocol.Encode(protocol.Request{Args: [][]byte{arg}})
	if err != nil {
		t.Fatal(err)
	}
	sid := protocol.ServiceID("github.com/23jdd/Linear/desktop/examples/starter/services", "StarterService")
	endpoint := origin + protocol.RPCPath + sid + "/" + protocol.MethodID("Greet")
	request, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Origin", origin)
	request.Header.Set("Content-Type", protocol.ContentType)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("greeting HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var result protocol.Response
	if err := protocol.Decode(data, &result); err != nil || result.Error != "" {
		t.Fatalf("greeting RPC: %v, %s", err, result.Error)
	}
	var greeting services.Greeting
	if err := protocol.Decode(result.Value, &greeting); err != nil || greeting.Message != "Hello, Linear!" || greeting.Platform == "" || greeting.GoVersion == "" {
		t.Fatalf("unexpected greeting %+v: %v", greeting, err)
	}
}
