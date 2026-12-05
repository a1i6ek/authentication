package changelogs

import (
	"context"
	"database/sql"
	"fmt"
)

func init() {
	addOutsideTransaction(3, upUsersPhoneIndexes, downUsersPhoneIndexes)
}

// The users page's search, over the number too. It must match userSearch in
// the store exactly, which is the only query Postgres uses it for.
const (
	usersSearchWithPhone = `CREATE INDEX CONCURRENTLY idx_users_search ON users USING gin (
		LOWER(email || ' ' || phone || ' ' || COALESCE(first_name, '') || ' ' || COALESCE(last_name, '') || ' ' || COALESCE(data::text, ''))
		gin_trgm_ops)`
	usersSearchWithoutPhone = `CREATE INDEX CONCURRENTLY idx_users_search ON users USING gin (
		LOWER(email || ' ' || COALESCE(first_name, '') || ' ' || COALESCE(last_name, '') || ' ' || COALESCE(data::text, ''))
		gin_trgm_ops)`
)

// upUsersPhoneIndexes makes an address unique only among the accounts that
// have one, a number likewise, and lets the users page find a number. Each
// index is built CONCURRENTLY, so signing in and up go on meanwhile; the
// address stays unique throughout, by the new index before the old one goes.
func upUsersPhoneIndexes(ctx context.Context, db *sql.DB) error {
	statements := []string{
		`DROP INDEX CONCURRENTLY IF EXISTS idx_users_email_set`,
		`CREATE UNIQUE INDEX CONCURRENTLY idx_users_email_set ON users (email) WHERE email <> ''`,
		`DROP INDEX CONCURRENTLY IF EXISTS idx_users_email`,
		`ALTER INDEX idx_users_email_set RENAME TO idx_users_email`,

		`DROP INDEX CONCURRENTLY IF EXISTS idx_users_phone`,
		`CREATE UNIQUE INDEX CONCURRENTLY idx_users_phone ON users (phone) WHERE phone <> ''`,
	}

	search, err := searchIndexed(ctx, db)
	if err != nil {
		return err
	}
	if search {
		statements = append(statements, `DROP INDEX CONCURRENTLY IF EXISTS idx_users_search`, usersSearchWithPhone)
	}

	return onOneConnection(ctx, db, "index users' numbers", statements...)
}

// downUsersPhoneIndexes puts the indexes back as they were. Lost: every
// account with no address, which the index on every address could not hold
// more than one of.
func downUsersPhoneIndexes(ctx context.Context, db *sql.DB) error {
	statements := []string{
		`DELETE FROM users WHERE email = ''`,

		`DROP INDEX CONCURRENTLY IF EXISTS idx_users_phone`,

		`DROP INDEX CONCURRENTLY IF EXISTS idx_users_email_every`,
		`CREATE UNIQUE INDEX CONCURRENTLY idx_users_email_every ON users (email)`,
		`DROP INDEX CONCURRENTLY IF EXISTS idx_users_email`,
		`ALTER INDEX idx_users_email_every RENAME TO idx_users_email`,
	}

	search, err := searchIndexed(ctx, db)
	if err != nil {
		return err
	}
	if search {
		statements = append(statements, `DROP INDEX CONCURRENTLY IF EXISTS idx_users_search`, usersSearchWithoutPhone)
	}

	return onOneConnection(ctx, db, "put back the users' indexes", statements...)
}

// searchIndexed says whether the database has the trigram search index's
// extension: the setup made the index only where pg_trgm could be installed.
func searchIndexed(ctx context.Context, db *sql.DB) (bool, error) {
	var installed bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'pg_trgm')`).Scan(&installed)
	if err != nil {
		return false, fmt.Errorf("look for pg_trgm: %w", err)
	}
	return installed, nil
}
