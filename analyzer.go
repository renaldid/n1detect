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
// any extra patterns provided by the caller. Methods from duplicate
// PkgPath+TypeName entries are merged.
func WithPatterns(extra ...Pattern) *analysis.Analyzer {
	merged := make([]Pattern, len(builtinPatterns)+len(extra))
	copy(merged, builtinPatterns)
	copy(merged[len(builtinPatterns):], extra)
	return newAnalyzer(merged)
}

// BuiltinPatterns returns a deep copy of the default pattern set used by
// [Analyzer]. Modifying the returned slice does not affect [Analyzer].
func BuiltinPatterns() []Pattern {
	out := make([]Pattern, len(builtinPatterns))
	for i, p := range builtinPatterns {
		out[i] = Pattern{
			PkgPath:  p.PkgPath,
			TypeName: p.TypeName,
			Methods:  append([]string(nil), p.Methods...),
		}
	}
	return out
}

func newAnalyzer(ps []Pattern) *analysis.Analyzer {
	r := &runner{set: buildPatternSet(ps)}
	return &analysis.Analyzer{
		Name:     "n1detect",
		Doc:      "Detects N+1 database query patterns: database calls inside loops",
		Run:      r.run,
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
}

// patternSet is an O(1) lookup index: pkgPath → typeName → methodName.
type patternSet map[string]map[string]map[string]struct{}

func buildPatternSet(patterns []Pattern) patternSet {
	ps := make(patternSet, len(patterns))
	for _, p := range patterns {
		types := ps[p.PkgPath]
		if types == nil {
			types = make(map[string]map[string]struct{})
			ps[p.PkgPath] = types
		}
		methods := types[p.TypeName]
		if methods == nil {
			methods = make(map[string]struct{}, len(p.Methods))
			types[p.TypeName] = methods
		}
		for _, m := range p.Methods {
			methods[m] = struct{}{}
		}
	}
	return ps
}

type runner struct {
	set patternSet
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

	typeMap, ok := r.set[pkg.Path()]
	if !ok {
		return "", false
	}

	methodSet, ok := typeMap[named.Obj().Name()]
	if !ok {
		return "", false
	}

	methodName := sel.Sel.Name
	if _, ok := methodSet[methodName]; ok {
		return named.Obj().Name() + "." + methodName, true
	}
	return "", false
}

func derefPointer(t types.Type) types.Type {
	if ptr, ok := t.(*types.Pointer); ok {
		return ptr.Elem()
	}
	return t
}
