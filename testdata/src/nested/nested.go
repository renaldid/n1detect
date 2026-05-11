package nested

import "database/sql"

func doubleNested(db *sql.DB, outer []int, inner []int) {
	for range outer {
		for _, id := range inner {
			db.QueryRow("SELECT * FROM t WHERE id = ?", id) // want `potential N\+1 query: DB\.QueryRow`
		}
		db.Query("SELECT * FROM items") // want `potential N\+1 query: DB\.Query`
	}
}
