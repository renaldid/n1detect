package withbegin

import "database/sql"

// db.Begin flagged only when registered via WithPatterns.
func beginInLoop(db *sql.DB, n int) {
	for i := 0; i < n; i++ {
		db.Begin() // want `potential N\+1 query: DB\.Begin`
	}
}
