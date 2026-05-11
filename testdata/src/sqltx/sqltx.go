package sqltx

import "database/sql"

func txInLoop(tx *sql.Tx, ids []int) {
	for _, id := range ids {
		tx.Exec("DELETE FROM t WHERE id = ?", id) // want `potential N\+1 query: Tx\.Exec`
	}
}

func txQueryRowInLoop(tx *sql.Tx, ids []int) {
	for _, id := range ids {
		tx.QueryRow("SELECT name FROM t WHERE id = ?", id) // want `potential N\+1 query: Tx\.QueryRow`
	}
}
