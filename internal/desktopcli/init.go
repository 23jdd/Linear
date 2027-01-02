//go:build !js

package desktopcli

import (
	"encoding/json"
	"fmt"
	"github.com/23jdd/Linear/internal/desktopgen"
	"go/format"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
)

func initProject(directory string) error {
	root, err := filepath.Abs(directory)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return fmt.Errorf("linear init requires an empty directory")
	}
	name := filepath.Base(root)
	if strings.ContainsAny(name, " /\\:") {
		return fmt.Errorf("choose a directory with a Go module-compatible name")
	}
	module := "example.com/" + name
	cfg := Config{Name: name, Native: ".", Frontend: "./frontend", Bindings: "frontend/bindings/bindings_gen.go", Assets: "assets", Services: []desktopgen.Service{{Package: "./services", Type: "UserService"}}, Package: &PackageConfig{Format: "zip", Backend: "webview2", Version: "0.1.0", Publisher: name}}
	config, _ := json.MarshalIndent(cfg, "", "  ")
	files := map[string]string{"linear.json": string(config) + "\n", "assets/keep.txt": "Linear build prepares the WASM assets here.\n", ".gitignore": ".linear/\ndist/\nassets/app.wasm*\nassets/wasm_exec.js\nassets/revision\nassets/.linear-static.json\n"}
	mod := "module " + module + "\n\ngo 1.27\n"
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Path == "github.com/23jdd/Linear" && info.Main.Version != "(devel)" && info.Main.Version != "" {
		mod += "\nrequire github.com/23jdd/Linear " + info.Main.Version + "\n"
	}
	files["go.mod"] = mod
	files["main.go"] = fmt.Sprintf("package main\n\nimport (\n\"embed\"\n\"log\"\n\"github.com/23jdd/Linear/desktop\"\n\"%s/services\"\n)\n\n//go:embed assets/*\nvar assets embed.FS\n\nfunc main(){app:=desktop.New(&desktop.Options{Title:%q, Assets:assets});if err:=app.RegisterService(&services.UserService{});err!=nil{log.Fatal(err)};if err:=app.Run();err!=nil{log.Fatal(err)}}\n", module, name)
	files["services/user.go"] = "package services\n\ntype User struct { ID int; Name string }\ntype UserService struct{}\nfunc (*UserService) GetUser(id int)(User,error){return User{ID:id,Name:\"Tom\"},nil}\n"
	files["frontend/main.go"] = fmt.Sprintf("//go:build js && wasm\n\npackage main\n\nimport (\n\"fmt\"\nui \"github.com/23jdd/Linear\"\n\"%s/frontend/bindings\"\n)\n\nfunc main(){status:=ui.Text(\"Ready\");ui.Run(ui.Column(ui.Heading(\"Linear Desktop\"),ui.Button(\"Get user\").OnClick(func(){go func(){user,err:=bindings.UserService.GetUser(1);if err!=nil{status.SetText(err.Error());return};status.SetText(fmt.Sprintf(\"%%d: %%s\",user.ID,user.Name))}()}),status).Gap(12).Padding(24))}\n", module)
	for path, data := range files {
		if path == "main.go" {
			data = "//go:build !js\n\n" + data
		}
		if filepath.Ext(path) == ".go" {
			formatted, err := format.Source([]byte(data))
			if err != nil {
				return err
			}
			data = string(formatted)
		}
		target := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(target, []byte(data), 0644); err != nil {
			return err
		}
	}
	printSuccess("Created %s", root)
	printHint("If needed: go get github.com/23jdd/Linear; then linear generate; go mod tidy; linear dev")
	return nil
}
