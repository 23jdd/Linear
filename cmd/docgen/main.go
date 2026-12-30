// Command docgen generates the exported API reference from Linear's Go source.
// Run it from the module root: go run ./cmd/docgen
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	check := flag.Bool("check", false, "verify the reference is up to date without writing")
	flag.Parse()
	if err := run(*check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(check bool) error {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	var out bytes.Buffer
	out.WriteString("# API 签名参考\n\n")
	out.WriteString("本页由模块根目录的 Go 源码自动生成；运行 `go run ./cmd/docgen` 更新，")
	out.WriteString("`go run ./cmd/docgen -check` 检查是否一致。实际行为、示例和限制见 [组件手册](components.md)。\n\n")
	out.WriteString("仅列出导出声明。Widget 的私有状态和 Component 的私有接口方法有意省略；")
	out.WriteString("Component 是封闭接口，不是任意空接口，应用可以通过嵌入已有组件进行扩展。")
	out.WriteString("底层 dom 类型别名不要求应用导入 dom。除少数纯数据类型外，控件面向 js/wasm。\n\n")
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		if file.Name.Name != "ui" {
			continue
		}
		// ast.FileExports currently filters generic anonymous fields such as
		// *Widget[*ButtonWidget]. Keep the original public struct fields so the
		// reference accurately shows the promoted common Widget methods.
		structs := make(map[*ast.StructType][]*ast.Field)
		ast.Inspect(file, func(n ast.Node) bool {
			if s, ok := n.(*ast.StructType); ok {
				fields := make([]*ast.Field, 0, len(s.Fields.List))
				for _, field := range s.Fields.List {
					copyField := *field
					copyField.Names = append([]*ast.Ident(nil), field.Names...)
					fields = append(fields, &copyField)
				}
				structs[s] = fields
			}
			return true
		})
		if !ast.FileExports(file) {
			continue
		}
		for s, fields := range structs {
			s.Fields.List = nil
			s.Incomplete = false
			for _, field := range fields {
				if len(field.Names) == 0 {
					if embeddedExported(field.Type) {
						s.Fields.List = append(s.Fields.List, field)
					} else {
						s.Incomplete = true
					}
					continue
				}
				copyField := *field
				copyField.Names = nil
				for _, name := range field.Names {
					if name.IsExported() {
						copyField.Names = append(copyField.Names, name)
					} else {
						s.Incomplete = true
					}
				}
				if len(copyField.Names) > 0 {
					s.Fields.List = append(s.Fields.List, &copyField)
				}
			}
		}
		var section bytes.Buffer
		for _, d := range file.Decls {
			switch decl := d.(type) {
			case *ast.FuncDecl:
				copyDecl := *decl
				copyDecl.Body = nil
				if err := format.Node(&section, fset, &copyDecl); err != nil {
					return err
				}
			case *ast.GenDecl:
				if decl.Tok == token.IMPORT {
					continue
				}
				if err := format.Node(&section, fset, decl); err != nil {
					return err
				}
			default:
				continue
			}
			section.WriteString("\n\n")
		}
		if section.Len() == 0 {
			continue
		}
		fmt.Fprintf(&out, "## %s\n\n", path)
		fmt.Fprintf(&out, "源文件：[%s](../%s)\n\n```go\n", path, path)
		out.Write(bytes.TrimSpace(section.Bytes()))
		out.WriteString("\n```\n\n")
	}
	path := filepath.Join("docs", "api.md")
	if check {
		existing, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		// Permit a CRLF checkout on Windows.
		if !bytes.Equal(bytes.ReplaceAll(existing, []byte("\r\n"), []byte("\n")), out.Bytes()) {
			return fmt.Errorf("%s is outdated; run go run ./cmd/docgen", path)
		}
		fmt.Println("API reference is up to date")
		return nil
	}
	return os.WriteFile(path, out.Bytes(), 0644)
}

func embeddedExported(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.IsExported()
	case *ast.StarExpr:
		return embeddedExported(e.X)
	case *ast.IndexExpr:
		return embeddedExported(e.X)
	case *ast.IndexListExpr:
		return embeddedExported(e.X)
	case *ast.SelectorExpr:
		return e.Sel.IsExported()
	default:
		return false
	}
}
