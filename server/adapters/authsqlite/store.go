// Package authsqlite keeps the accounts of the auth service in a file of sqlite3: the store that
// the server runs on (plan/en/accounts.md). Another database takes its place as another store of
// the same port, auth.Store.
package authsqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"time"

	// the driver of sqlite3, in Go only
	_ "modernc.org/sqlite"

	"github.com/huykingsofm/project-b/server/service/auth"
)

// schema is the first version of the tables.
//
//go:embed schema.sql
var schema string

// migrations are the versions of the tables, in order: the one at index i makes version i+1 from
// version i. The database keeps its version in PRAGMA user_version. A version is never changed;
// a change of the tables is a new one at the end.
var migrations = []string{schema}

var _ auth.Store = (*Store)(nil)

// accountKindOfColumn is the kind of account that the column kind names.
var accountKindOfColumn = map[string]auth.AccountKind{
	kindTemporary: auth.AccountKindTemporary, kindGuest: auth.AccountKindGuest,
}

// The kinds of account, as the column kind holds them.
const (
	kindTemporary = "temporary"
	kindGuest     = "guest"
)

// Store is the accounts in a file of sqlite3, safe for any goroutine to use: it has one connection,
// so its writes never meet.
type Store struct {
	db *sql.DB
}

// Open opens the database at the path, makes it when it is not there, and brings its tables to the
// last version.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+
		"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("authsqlite: open %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)
	if err := migrate(db); err != nil {
		return nil, errors.Join(fmt.Errorf("authsqlite: migrate %s: %w", path, err), db.Close())
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (store *Store) Close() error { return store.db.Close() }

// NewTemporaryAccount makes a temporary account with the name.
func (store *Store) NewTemporaryAccount(name string) (auth.PlayerID, error) {
	var player auth.PlayerID
	err := store.db.QueryRow(
		`INSERT INTO accounts (kind, name, created_at_unix_milliseconds) VALUES (?, ?, ?)
		RETURNING id`, kindTemporary, name, time.Now().UnixMilli(),
	).Scan(&player)
	if err != nil {
		return 0, fmt.Errorf("authsqlite: new temporary account: %w", err)
	}
	return player, nil
}

// DeleteTemporaryAccount deletes the temporary account and, by its key, its link.
func (store *Store) DeleteTemporaryAccount(player auth.PlayerID) error {
	_, err := store.db.Exec(`DELETE FROM accounts WHERE id = ? AND kind = ?`, player, kindTemporary)
	if err != nil {
		return fmt.Errorf("authsqlite: delete temporary account %d: %w", player, err)
	}
	return nil
}

// DeleteTemporaryAccounts deletes every temporary account and its link.
func (store *Store) DeleteTemporaryAccounts() error {
	if _, err := store.db.Exec(`DELETE FROM accounts WHERE kind = ?`, kindTemporary); err != nil {
		return fmt.Errorf("authsqlite: delete temporary accounts: %w", err)
	}
	return nil
}

// FindOrMakeGuestAccount returns the guest account of the hash, made when there is none.
func (store *Store) FindOrMakeGuestAccount(hash auth.TokenHash) (auth.PlayerID, error) {
	_, err := store.db.Exec(
		`INSERT INTO accounts (kind, token_hash, created_at_unix_milliseconds) VALUES (?, ?, ?)
		ON CONFLICT (token_hash) DO NOTHING`, kindGuest, hash[:], time.Now().UnixMilli(),
	)
	if err != nil {
		return 0, fmt.Errorf("authsqlite: make guest account: %w", err)
	}
	var player auth.PlayerID
	err = store.db.QueryRow(`SELECT id FROM accounts WHERE token_hash = ?`, hash[:]).Scan(&player)
	if err != nil {
		return 0, fmt.Errorf("authsqlite: find guest account: %w", err)
	}
	return player, nil
}

// LinkCharacter says that the player plays the character, unless it has a link already or no
// account.
func (store *Store) LinkCharacter(player auth.PlayerID, character auth.CharacterID) error {
	_, err := store.db.Exec(
		`INSERT INTO account_characters (account_id, character_id)
		SELECT id, ? FROM accounts WHERE id = ?
		ON CONFLICT DO NOTHING`, character, player,
	)
	if err != nil {
		return fmt.Errorf("authsqlite: link %d to character %d: %w", player, character, err)
	}
	return nil
}

// UnlinkCharacter deletes the link of the player to its character.
func (store *Store) UnlinkCharacter(player auth.PlayerID) error {
	_, err := store.db.Exec(`DELETE FROM account_characters WHERE account_id = ?`, player)
	if err != nil {
		return fmt.Errorf("authsqlite: unlink the character of %d: %w", player, err)
	}
	return nil
}

// CharacterOf returns the character that the player plays.
func (store *Store) CharacterOf(player auth.PlayerID) (auth.CharacterID, bool, error) {
	var character auth.CharacterID
	err := store.db.QueryRow(
		`SELECT character_id FROM account_characters WHERE account_id = ?`, player,
	).Scan(&character)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return 0, false, nil
	case err != nil:
		return 0, false, fmt.Errorf("authsqlite: character of %d: %w", player, err)
	}
	return character, true, nil
}

// KindOf returns the kind of the account of the player.
func (store *Store) KindOf(player auth.PlayerID) (auth.AccountKind, bool, error) {
	var kind string
	err := store.db.QueryRow(`SELECT kind FROM accounts WHERE id = ?`, player).Scan(&kind)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return 0, false, nil
	case err != nil:
		return 0, false, fmt.Errorf("authsqlite: kind of %d: %w", player, err)
	}
	accountKind, known := accountKindOfColumn[kind]
	if !known {
		return 0, false, fmt.Errorf("authsqlite: the account %d is of the kind %q", player, kind)
	}
	return accountKind, true, nil
}

// migrate runs, in one transaction each, the migrations above the version of the database.
func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	if version > len(migrations) {
		return fmt.Errorf("the database is of version %d, above the last one, %d",
			version, len(migrations))
	}
	for next := version; next < len(migrations); next++ {
		if err := runMigration(db, next); err != nil {
			return fmt.Errorf("version %d: %w", next+1, err)
		}
	}
	return nil
}

// runMigration makes version index+1 from version index.
func runMigration(db *sql.DB, index int) error {
	transaction, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	if _, err := transaction.Exec(migrations[index]); err != nil {
		return errors.Join(err, transaction.Rollback())
	}
	// PRAGMA takes no parameter, so the version is written in the text; it is a number
	if _, err := transaction.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, index+1)); err != nil {
		return errors.Join(err, transaction.Rollback())
	}
	return transaction.Commit()
}
