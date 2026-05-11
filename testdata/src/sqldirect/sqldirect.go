package sqldirect

import (
	"context"
	"database/sql"
)

func inForLoop(db *sql.DB, n int) {
	for i := 0; i < n; i++ {
		db.Query("SELECT * FROM t WHERE id = ?", i) // want `potential N\+1 query: DB\.Query`
	}
}

func inRangeLoop(db *sql.DB, ids []int) {
	for _, id := range ids {
		db.QueryRow("SELECT name FROM t WHERE id = ?", id) // want `potential N\+1 query: DB\.QueryRow`
	}
}

func execInLoop(db *sql.DB, ids []int) {
	ctx := context.Background()
	for _, id := range ids {
		db.ExecContext(ctx, "DELETE FROM t WHERE id = ?", id) // want `potential N\+1 query: DB\.ExecContext`
	}
}

func prepareInLoop(db *sql.DB, ids []int) {
	for _, id := range ids {
		db.Prepare("SELECT * FROM t WHERE id = ?") // want `potential N\+1 query: DB\.Prepare`
		_ = id
	}
}
