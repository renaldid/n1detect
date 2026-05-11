package clean

import "database/sql"

// DB calls outside loops — not flagged
func batchQuery(db *sql.DB, ids []int) {
	db.Query("SELECT * FROM t WHERE id IN (?)", ids)
}

func singleQuery(db *sql.DB, id int) {
	db.QueryRow("SELECT * FROM t WHERE id = ?", id)
}

// Named interface in loop: TypeOf returns *types.Named for clean.Querier,
// but pkgPath is "clean" (not "database/sql"), so no pattern match.
type Querier interface {
	Query(string, ...interface{}) (*sql.Rows, error)
}

func namedInterfaceInLoop(q Querier, ids []int) {
	for _, id := range ids {
		q.Query("SELECT * FROM t WHERE id = ?", id)
	}
}

// Anonymous interface in loop: TypeOf returns *types.Interface (not *types.Named),
// exercising the named, ok = false branch in matchDBCall.
func anonInterfaceInLoop(ids []int) {
	var q interface {
		Query(int) error
	}
	for _, id := range ids {
		q.Query(id)
	}
}

// Plain function call (not method): exercises sel, ok = false branch in matchDBCall.
func plainFuncInLoop(fn func(int), ids []int) {
	for _, id := range ids {
		fn(id)
	}
}

// Predeclared type (error) in loop: TypeOf returns *types.Named with Pkg() == nil,
// exercising the pkg == nil branch.
func errorMethodInLoop(errs []error) {
	for _, err := range errs {
		_ = err.Error()
	}
}
