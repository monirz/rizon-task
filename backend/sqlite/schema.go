package sqlite

import "database/sql"

func InitSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		onboarding_complete INTEGER DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS auth_tokens (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		email TEXT NOT NULL,
		token TEXT UNIQUE NOT NULL,
		expires_at DATETIME NOT NULL,
		used INTEGER DEFAULT 0,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS feedback (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		idempotency_key TEXT UNIQUE,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS rate_limits (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_auth_tokens_token ON auth_tokens(token);
	CREATE INDEX IF NOT EXISTS idx_rate_limits_email ON rate_limits(email, created_at);
	`

	_, err := db.Exec(schema)
	if err != nil {
		return err
	}

	// Run migrations for existing databases
	migrations := []string{
		`ALTER TABLE feedback ADD COLUMN idempotency_key TEXT`,
	}
	for _, m := range migrations {
		_, _ = db.Exec(m) // Ignore errors (column may already exist)
	}

	// Create index separately (SQLite doesn't allow UNIQUE in ALTER TABLE)
	_, _ = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_feedback_idempotency_key ON feedback(idempotency_key)`)

	return nil
}
