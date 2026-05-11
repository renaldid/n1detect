package n1detect_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/renaldid/n1detect"
)

func TestAnalyzer_SQLDirect(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), n1detect.Analyzer, "sqldirect")
}

func TestAnalyzer_SQLTx(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), n1detect.Analyzer, "sqltx")
}

func TestAnalyzer_Nested(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), n1detect.Analyzer, "nested")
}

func TestAnalyzer_FuncLit(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), n1detect.Analyzer, "funclit")
}

func TestAnalyzer_Clean(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), n1detect.Analyzer, "clean")
}

// TestAnalyzer_DefaultDoesNotFlagBegin verifies that db.Begin is NOT flagged
// by the default analyzer (it is not in builtinPatterns).
func TestAnalyzer_DefaultDoesNotFlagBegin(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), n1detect.Analyzer, "custom")
}

// TestWithPatterns_DetectsAddedMethod verifies that a method absent from
// builtinPatterns is detected after being registered via WithPatterns.
func TestWithPatterns_DetectsAddedMethod(t *testing.T) {
	extended := n1detect.WithPatterns(n1detect.Pattern{
		PkgPath:  "database/sql",
		TypeName: "DB",
		Methods:  []string{"Begin"},
	})
	analysistest.Run(t, analysistest.TestData(), extended, "withbegin")
}

// TestBuiltinPatterns_DeepCopy verifies that BuiltinPatterns returns an
// independent copy: mutating it must not affect future calls.
func TestBuiltinPatterns_DeepCopy(t *testing.T) {
	ps := n1detect.BuiltinPatterns()
	if len(ps) == 0 {
		t.Fatal("BuiltinPatterns returned empty slice")
	}
	original := ps[0].Methods[0]
	ps[0].Methods[0] = "MUTATED"

	ps2 := n1detect.BuiltinPatterns()
	if ps2[0].Methods[0] != original {
		t.Fatalf("BuiltinPatterns not a deep copy: want %q, got %q", original, ps2[0].Methods[0])
	}
}
