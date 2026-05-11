package n1detect

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer is the default n1detect analyzer using built-in patterns.
var Analyzer = newAnalyzer(builtinPatterns)

// WithPatterns returns a new analyzer that uses the built-in patterns plus
// any extra patterns provided by the caller.
func WithPatterns(extra ...Pattern) *analysis.Analyzer {
	all := make([]Pattern, len(builtinPatterns)+len(extra))
	copy(all, builtinPatterns)
	copy(all[len(builtinPatterns):], extra)
	return newAnalyzer(all)
}

func newAnalyzer(ps []Pattern) *analysis.Analyzer {
	r := &runner{patterns: ps}
	return &analysis.Analyzer{
		Name:     "n1detect",
		Doc:      "Detects N+1 database query patterns: database calls inside loops",
		Run:      r.run,
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
}

type runner struct {
	patterns []Pattern
}

func (r *runner) run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	reported := make(map[token.Pos]struct{})

	nodeFilter := []ast.Node{
		(*ast.ForStmt)(nil),
		(*ast.RangeStmt)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		var body *ast.BlockStmt
		switch s := n.(type) {
		case *ast.ForStmt:
			body = s.Body
		case *ast.RangeStmt:
			body = s.Body
		}

		ast.Inspect(body, func(inner ast.Node) bool {
			call, ok := inner.(*ast.CallExpr)
			if !ok {
				return true
			}
			if _, seen := reported[call.Pos()]; seen {
				return true
			}
			if method, matched := r.matchDBCall(pass, call); matched {
				reported[call.Pos()] = struct{}{}
				pass.Reportf(call.Pos(),
					"potential N+1 query: %s called inside loop; consider batching or using JOIN",
					method)
			}
			return true
		})
	})

	return nil, nil
}

// matchDBCall returns the "TypeName.MethodName" string and true if call
// matches a known database pattern. Returns "", false otherwise.
func (r *runner) matchDBCall(pass *analysis.Pass, call *ast.CallExpr) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}

	recvType := derefPointer(pass.TypesInfo.TypeOf(sel.X))
	named, ok := recvType.(*types.Named)
	if !ok {
		return "", false
	}

	pkg := named.Obj().Pkg()
	if pkg == nil {
		return "", false
	}

	pkgPath := pkg.Path()
	typeName := named.Obj().Name()
	methodName := sel.Sel.Name

	for _, p := range r.patterns {
		if p.PkgPath != pkgPath || p.TypeName != typeName {
			continue
		}
		for _, m := range p.Methods {
			if m == methodName {
				return typeName + "." + methodName, true
			}
		}
	}

	return "", false
}

func derefPointer(t types.Type) types.Type {
	if ptr, ok := t.(*types.Pointer); ok {
		return ptr.Elem()
	}
	return t
}
