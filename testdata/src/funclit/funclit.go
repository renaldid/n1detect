package funclit

import "database/sql"

func withFuncLit(db *sql.DB, ids []int) {
	for _, id := range ids {
		func() {
			db.QueryRow("SELECT * FROM t WHERE id = ?", id) // want `potential N\+1 query: DB\.QueryRow`
		}()
	}
}
