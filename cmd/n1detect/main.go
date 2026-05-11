package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/renaldid/n1detect"
)

func main() {
	singlechecker.Main(n1detect.Analyzer)
}
