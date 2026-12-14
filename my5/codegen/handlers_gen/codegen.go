package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"strings"
	"text/template"
)

var (
	importsTpl = template.Must(template.New("fileContentPrefix").Parse(`package {{.Name}}

import (
{{- range .Imports}}
	{{.Path.Value}}
{{- end}}
)
`))
)

func main() {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, os.Args[1], nil, parser.ParseComments)
	if err != nil {
		log.Fatal(err)
	}

	out, _ := os.Create(os.Args[2])

	importsTpl.Execute(out, node)

	var handlingFunctions []*ast.FuncDecl
	var handlingStructs []*ast.GenDecl

	for _, value := range node.Decls {
		switch value.(type) {
		case *ast.FuncDecl:
			v := value.(*ast.FuncDecl)
			if v.Doc == nil {
				break
			}
			for _, comment := range v.Doc.List {
				if strings.Contains(comment.Text, "apigen") {
					for _, bodyItem := range v.Body.List {
						fmt.Printf("name: %v %+v\n", v.Name, bodyItem)
					}
					handlingFunctions = append(handlingFunctions, v)
					break
				}
			}
		case *ast.GenDecl:
			v := value.(*ast.GenDecl)
			if v.Tok != token.TYPE {
				break
			}
			for _, spec := range v.Specs {
				t := spec.(*ast.TypeSpec)
				specType := t.Type.(*ast.StructType)
				for _, field := range specType.Fields.List {
					// fmt.Printf("GenDecl: \nv %+v \nt %+v \nspecType %+v \nfield %+v\n\n", v, t, specType, field)
					tag := field.Tag
					if tag != nil && strings.Contains(field.Tag.Value, "apivalidator") {
						handlingStructs = append(handlingStructs, v)
						break
					}
				}
			}
		default:
			fmt.Printf("Default %+v\n\n", value)
		}
		// print value to out
	}
	// fmt.Printf("%+v \n %+v\n", handlingFunctions, handlingStructs)
}
