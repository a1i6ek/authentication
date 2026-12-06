package changelogs

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

// A file's number is the version it registers, so the folder reads as the
// order goose applies them in.
func TestEachFileRegistersItsOwnNumber(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	var files []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") && name != "changelogs.go" {
			files = append(files, name)
		}
	}

	registered := All()
	if len(registered) != len(files) {
		t.Fatalf("%d files register %d changelogs; each file adds exactly one", len(files), len(registered))
	}
	for i, file := range files {
		if want := fmt.Sprintf("%05d_", registered[i].Version); !strings.HasPrefix(file, want) {
			t.Errorf("%s registers version %d; name it %s…", file, registered[i].Version, want)
		}
	}
}

// The helpers every changelog calls, apart from the real ones:
// registration, and the order All hands them to goose in.
func TestTheHelpersRegisterAndOrderChangelogs(t *testing.T) {
	before := all
	t.Cleanup(func() { all = before })
	all = nil

	inTx := func(context.Context, *sql.Tx) error { return nil }
	outside := func(context.Context, *sql.DB) error { return nil }

	add(3, inTx, inTx)
	addOutsideTransaction(2, outside, outside)

	registered := All()
	if len(registered) != 2 || registered[0].Version != 2 || registered[1].Version != 3 {
		t.Fatalf("All() = %v, want versions 2 then 3", registered)
	}
}

// A statement that cannot run says which changelog it was part of.
func TestOnOneConnectionNamesWhatFailed(t *testing.T) {
	db := sql.OpenDB(noConnection{})
	t.Cleanup(func() { _ = db.Close() })

	err := onOneConnection(context.Background(), db, "index a table")
	if err == nil || !strings.Contains(err.Error(), "index a table") {
		t.Errorf("= %v, want it to name what failed", err)
	}
}

// A statement in a changelog's transaction that fails says which change it
// was part of.
func TestRunNamesWhatFailed(t *testing.T) {
	db := sql.OpenDB(refusingConnector{})
	t.Cleanup(func() { _ = db.Close() })

	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })

	err = run(tx, "add a column", "ALTER TABLE users ADD COLUMN x int")
	if err == nil || !strings.Contains(err.Error(), "add a column") {
		t.Errorf("= %v, want it to name what failed", err)
	}
}

// refusingConnector connects, and refuses every statement.
type refusingConnector struct{}

func (refusingConnector) Connect(context.Context) (driver.Conn, error) { return refusingConn{}, nil }
func (refusingConnector) Driver() driver.Driver                        { return nil }

type refusingConn struct{}

func (refusingConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("refused") }
func (refusingConn) Close() error                        { return nil }
func (refusingConn) Begin() (driver.Tx, error)           { return refusingConn{}, nil }
func (refusingConn) Commit() error                       { return nil }
func (refusingConn) Rollback() error                     { return nil }

// noConnection is a driver whose every connection fails.
type noConnection struct{}

func (noConnection) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("no connection")
}

func (noConnection) Driver() driver.Driver { return nil }
