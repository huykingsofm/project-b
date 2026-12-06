package authsqlite_test

import (
	"path/filepath"
	"testing"

	"github.com/huykingsofm/project-b/server/adapters/authsqlite"
	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/server/service/auth/authtest"
)

// open opens a store at the path, closed when the test ends.
func open(t *testing.T, path string) *authsqlite.Store {
	t.Helper()
	store, err := authsqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store
}

func TestTheStoreOfSqliteKeepsTheContractOfAStore(t *testing.T) {
	authtest.TestStore(t, func(t *testing.T) auth.Store {
		return open(t, filepath.Join(t.TempDir(), "accounts.sqlite3"))
	})
}

func TestAGuestAndItsCharacterAreThereWhenTheFileIsOpenedAgain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.sqlite3")
	first, err := authsqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	guest, _ := first.FindOrMakeGuestAccount(auth.TokenHash{1})
	if err := first.LinkCharacter(guest, 7); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	again := open(t, path)

	if player, _ := again.FindOrMakeGuestAccount(auth.TokenHash{1}); player != guest {
		t.Fatalf("the guest is %d, want %d", player, guest)
	}
	if character, linked, err := again.CharacterOf(guest); err != nil || !linked || character != 7 {
		t.Fatalf("the character is %d, %v, %v; want 7", character, linked, err)
	}
	if next, _ := again.NewTemporaryAccount("An"); next <= guest {
		t.Fatalf("the next ID is %d, want one above %d", next, guest)
	}
}
