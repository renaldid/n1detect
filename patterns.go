package n1detect

// Pattern describes a set of methods on a named type that trigger N+1 detection.
type Pattern struct {
	PkgPath  string
	TypeName string
	Methods  []string
}

var builtinPatterns = []Pattern{
	// database/sql — DB
	{PkgPath: "database/sql", TypeName: "DB", Methods: []string{
		"Query", "QueryRow", "QueryContext", "QueryRowContext",
		"Exec", "ExecContext", "Prepare", "PrepareContext",
	}},
	// database/sql — Tx
	{PkgPath: "database/sql", TypeName: "Tx", Methods: []string{
		"Query", "QueryRow", "QueryContext", "QueryRowContext",
		"Exec", "ExecContext", "Prepare", "PrepareContext",
	}},
	// database/sql — Conn
	{PkgPath: "database/sql", TypeName: "Conn", Methods: []string{
		"QueryContext", "QueryRowContext", "ExecContext", "PrepareContext",
	}},
	// GORM
	{PkgPath: "gorm.io/gorm", TypeName: "DB", Methods: []string{
		"Find", "First", "Last", "Take", "Create", "Save", "Delete",
		"Updates", "Update", "Scan", "Row", "Rows", "Exec",
	}},
	// pgx v5
	{PkgPath: "github.com/jackc/pgx/v5", TypeName: "Conn", Methods: []string{
		"Query", "QueryRow", "Exec", "SendBatch",
	}},
	// pgxpool
	{PkgPath: "github.com/jackc/pgx/v5/pgxpool", TypeName: "Pool", Methods: []string{
		"Query", "QueryRow", "Exec", "SendBatch",
	}},
	// sqlx — DB
	{PkgPath: "github.com/jmoiron/sqlx", TypeName: "DB", Methods: []string{
		"Query", "QueryRow", "QueryContext", "QueryRowContext",
		"Exec", "ExecContext", "Select", "SelectContext", "Get", "GetContext",
	}},
	// sqlx — Tx
	{PkgPath: "github.com/jmoiron/sqlx", TypeName: "Tx", Methods: []string{
		"Query", "QueryRow", "QueryContext", "QueryRowContext",
		"Exec", "ExecContext", "Select", "SelectContext", "Get", "GetContext",
	}},
}
