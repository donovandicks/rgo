package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
)

func main() {
	f, err := os.Open("../../internal/db/schema.go")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	contents, err := io.ReadAll(f)
	if err != nil {
		panic(err)
	}

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, "schema.go", contents, 0)

	migrationContents := `package db

import "gorm.io/gorm"

func migrate(db *gorm.DB) error {
	return db.AutoMigrate(`

	ast.Inspect(node, func(n ast.Node) bool {
		if genDecl, ok := n.(*ast.GenDecl); ok && genDecl.Tok == token.TYPE {
			for _, spec := range genDecl.Specs {
				if typeSpec, ok := spec.(*ast.TypeSpec); ok {
					if _, ok := typeSpec.Type.(*ast.StructType); ok {
						migrationContents += fmt.Sprintf("\n\t\t&%s{},", typeSpec.Name.Name)
					}
				}
			}
		}
		return true
	})

	migrationContents += "\n\t)\n}"

	err = os.WriteFile("../../internal/db/migrations.go", []byte(migrationContents), 0o644)
	if err != nil {
		panic(err)
	}
}
