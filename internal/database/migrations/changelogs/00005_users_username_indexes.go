package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	addOutsideTransaction(5, upUsersUsernameIndexes, downUsersUsernameIndexes)
}

// The users page's search, over the username too. It must match userSearch
// in the store exactly.
const usersSearchWithUsername = `CREATE INDEX CONCURRENTLY idx_users_search ON users USING gin (
	LOWER(email || ' ' || phone || ' ' || username || ' ' || COALESCE(first_name, '') || ' ' || COALESCE(last_name, '') || ' ' || COALESCE(data::text, ''))
	gin_trgm_ops)`

// upUsersUsernameIndexes makes a username unique among the accounts that
// have one, and lets the users page find one.
func upUsersUsernameIndexes(ctx context.Context, db *sql.DB) error {
	statements := []string{
		`DROP INDEX CONCURRENTLY IF EXISTS idx_users_username`,
		`CREATE UNIQUE INDEX CONCURRENTLY idx_users_username ON users (username) WHERE username <> ''`,
	}

	search, err := searchIndexed(ctx, db)
	if err != nil {
		return err
	}
	if search {
		statements = append(statements, `DROP INDEX CONCURRENTLY IF EXISTS idx_users_search`, usersSearchWithUsername)
	}

	return onOneConnection(ctx, db, "index usernames", statements...)
}

// downUsersUsernameIndexes puts the search back as changelog 3 left it.
func downUsersUsernameIndexes(ctx context.Context, db *sql.DB) error {
	statements := []string{`DROP INDEX CONCURRENTLY IF EXISTS idx_users_username`}

	search, err := searchIndexed(ctx, db)
	if err != nil {
		return err
	}
	if search {
		statements = append(statements, `DROP INDEX CONCURRENTLY IF EXISTS idx_users_search`, usersSearchWithPhone)
	}

	return onOneConnection(ctx, db, "remove the usernames' index", statements...)
}
