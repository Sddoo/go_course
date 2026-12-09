package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
)

func main() {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, os.Args[1], nil, parser.ParseComments)
	if err != nil {
		log.Fatal(err)
	}

	// fmt.Printf("%+v", node)

	// for _, value := range node.Imports {
	// 	fmt.Printf("%+v\n", value.Path.Value)
	// }

	for _, value := range node.Decls {
		funcDecl, ok := value.(*ast.FuncDecl)
		if !ok {
			continue
		}
		fmt.Printf("%+v\n%+v\n%+v\n%+v\n%+v\n\n", funcDecl.Doc, funcDecl.Recv, funcDecl.Name, funcDecl.Type, funcDecl.Body)
	}
}
