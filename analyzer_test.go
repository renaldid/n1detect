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

func TestWithPatterns_Extends(t *testing.T) {
	custom := n1detect.Pattern{
		PkgPath:  "database/sql",
		TypeName: "DB",
		Methods:  []string{"QueryRow"},
	}
	a := n1detect.WithPatterns(custom)
	if a.Name != "n1detect" {
		t.Fatalf("expected name n1detect, got %s", a.Name)
	}
	// Run against sqldirect to verify the merged analyzer still detects patterns.
	analysistest.Run(t, analysistest.TestData(), a, "sqldirect")
}
