package clean

import "database/sql"

func batchQuery(db *sql.DB, ids []int) {
	db.Query("SELECT * FROM t WHERE id IN (?)", ids)
}

func singleQuery(db *sql.DB, id int) {
	db.QueryRow("SELECT * FROM t WHERE id = ?", id)
}

// Named interface — pkgPath is "clean", not in pattern set.
type Querier interface {
	Query(string, ...interface{}) (*sql.Rows, error)
}

func namedInterfaceInLoop(q Querier, ids []int) {
	for _, id := range ids {
		q.Query("SELECT * FROM t WHERE id = ?", id)
	}
}

// Anonymous interface — TypeOf returns *types.Interface, not *types.Named.
func anonInterfaceInLoop(ids []int) {
	var q interface {
		Query(int) error
	}
	for _, id := range ids {
		q.Query(id)
	}
}

// Plain function call — no selector expression.
func plainFuncInLoop(fn func(int), ids []int) {
	for _, id := range ids {
		fn(id)
	}
}

// Predeclared type: TypeOf returns *types.Named with Pkg() == nil.
func errorMethodInLoop(errs []error) {
	for _, err := range errs {
		_ = err.Error()
	}
}

// sql.Stmt: pkgPath "database/sql" is in set but TypeName "Stmt" is not.
func stmtInLoop(stmt *sql.Stmt, ids []int) {
	for range ids {
		stmt.Query()
	}
}

// sql.DB.Begin: TypeName "DB" is in set but "Begin" is not in its method set.
func beginInLoop(db *sql.DB, ids []int) {
	for range ids {
		db.Begin()
	}
}
