package metacoder

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

// CodeAnalyzer holds the parsed AST of a single Go source file.
type CodeAnalyzer struct {
	FileSet *token.FileSet
	ASTFile *ast.File
}

// NewCodeAnalyzer reads a Go source file from the given path, parses it,
// and returns a new CodeAnalyzer instance.
func NewCodeAnalyzer(filePath string) (*CodeAnalyzer, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse file %s: %w", filePath, err)
	}

	return &CodeAnalyzer{
		FileSet: fset,
		ASTFile: node,
	}, nil
}

// FindFunction searches the parsed AST for a function declaration with a specific name.
// It returns the function's AST node if found, or nil otherwise.
func (a *CodeAnalyzer) FindFunction(name string) *ast.FuncDecl {
	var foundFunc *ast.FuncDecl

	// ast.Inspect is a helper function that walks the entire AST.
	ast.Inspect(a.ASTFile, func(n ast.Node) bool {
		// We are looking for a function declaration (FuncDecl).
		if fn, ok := n.(*ast.FuncDecl); ok {
			// Check if the function's name matches what we're looking for.
			if fn.Name.Name == name {
				foundFunc = fn
				return false // Stop walking the tree once we find it.
			}
		}
		return true // Continue walking.
	})

	return foundFunc
}
