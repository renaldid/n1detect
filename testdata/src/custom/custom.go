package custom

import "database/sql"

// db.Begin is not in builtinPatterns — default Analyzer must not flag it.
func beginInLoop(db *sql.DB, n int) {
	for i := 0; i < n; i++ {
		db.Begin()
	}
}
