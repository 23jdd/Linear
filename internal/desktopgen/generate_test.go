//go:build !js

package desktopgen

import (
	"github.com/23jdd/Linear/desktop/protocol"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateClient(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.test/service\n\ngo 1.27\n"), 0644); err != nil {
		t.Fatal(err)
	}
	source := `package service
import("context";"time")
type User struct { ID int64; Name string ` + "`json:\"name\"`" + `; Joined time.Time; Children []*User }
type UserService struct{}
func(*UserService) Get(ctx context.Context, id int64)(User,error){return User{},nil}
func(*UserService) Set(v User)error{return nil}
func(*UserService) Reset(){}
`
	if err := os.WriteFile(filepath.Join(root, "service.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	output := "bindings/bindings_gen.go"
	services := []Service{{Package: ".", Type: "UserService"}}
	if err := Generate(root, services, output); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, output)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"//go:build js && wasm", "type User struct", "time.Time", "Children []*User", "func (_clientUserService) Get(ctx context.Context, a1 int64) (User, error)", protocol.ServiceID("example.test/service", "UserService"), "func (_clientUserService) Reset() error"} {
		if !strings.Contains(string(data), s) {
			if s == "Children []*User" && strings.Contains(string(data), "[]*User") {
				continue
			}
			t.Fatalf("missing %q in generated client:\n%s", s, data)
		}
	}
	before, _ := os.Stat(path)
	if err := Generate(root, services, output); err != nil {
		t.Fatal(err)
	}
	after, _ := os.Stat(path)
	if !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("unchanged bindings rewritten")
	}
	if err := os.WriteFile(path, []byte("package bindings\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Generate(root, services, output); err == nil {
		t.Fatal("overwrote manually written file")
	}
}
