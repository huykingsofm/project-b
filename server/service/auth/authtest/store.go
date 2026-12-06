// Package authtest checks that a store of the auth service keeps the contract of auth.Store, so
// that every store behaves the same.
package authtest

import (
	"sync"
	"testing"

	"github.com/huykingsofm/project-b/server/service/auth"
)

// TestStore runs the contract of auth.Store on stores that newStore makes, a new one for each case.
func TestStore(t *testing.T, newStore func(t *testing.T) auth.Store) {
	t.Run("an ID is never given twice, for any kind and after a delete", func(t *testing.T) {
		store := newStore(t)
		first := must(t)(store.NewTemporaryAccount("An"))
		if err := store.DeleteTemporaryAccount(first); err != nil {
			t.Fatal(err)
		}
		second := must(t)(store.FindOrMakeGuestAccount(auth.TokenHash{1}))
		third := must(t)(store.NewTemporaryAccount("Binh"))
		if first == 0 || second <= first || third <= second {
			t.Fatalf("the IDs are %d, %d, %d; want each above the one before", first, second, third)
		}
	})
	t.Run("one hash is one guest, and another hash another", func(t *testing.T) {
		store := newStore(t)
		first := must(t)(store.FindOrMakeGuestAccount(auth.TokenHash{1}))
		again := must(t)(store.FindOrMakeGuestAccount(auth.TokenHash{1}))
		other := must(t)(store.FindOrMakeGuestAccount(auth.TokenHash{2}))
		if first != again || first == other {
			t.Fatalf("the guests are %d, %d, %d; want the first two the same", first, again, other)
		}
	})
	t.Run("one hash asked for at once is one guest", func(t *testing.T) {
		store := newStore(t)
		players := make([]auth.PlayerID, 8)
		var wait sync.WaitGroup
		for index := range players {
			wait.Go(func() { players[index], _ = store.FindOrMakeGuestAccount(auth.TokenHash{3}) })
		}
		wait.Wait()
		for _, player := range players {
			if player == 0 || player != players[0] {
				t.Fatalf("the guests are %v, want one", players)
			}
		}
	})
	t.Run("a link is kept, and the first one stays", func(t *testing.T) {
		store := newStore(t)
		player := must(t)(store.FindOrMakeGuestAccount(auth.TokenHash{1}))
		if _, linked, err := store.CharacterOf(player); err != nil || linked {
			t.Fatalf("a new account has a character: %v, %v", linked, err)
		}
		for _, character := range []auth.CharacterID{7, 9} {
			if err := store.LinkCharacter(player, character); err != nil {
				t.Fatal(err)
			}
		}
		if character, linked, err := store.CharacterOf(player); err != nil || !linked ||
			character != 7 {
			t.Fatalf("the character is %d, %v, %v; want 7", character, linked, err)
		}
	})
	t.Run("an unlinked player can be linked to another character", func(t *testing.T) {
		store := newStore(t)
		player := must(t)(store.FindOrMakeGuestAccount(auth.TokenHash{1}))
		for _, step := range []func() error{
			func() error { return store.LinkCharacter(player, 7) },
			func() error { return store.UnlinkCharacter(player) },
			func() error { return store.UnlinkCharacter(player) }, // none: nothing happens
		} {
			if err := step(); err != nil {
				t.Fatal(err)
			}
		}
		if _, linked, _ := store.CharacterOf(player); linked {
			t.Fatal("the player has a character after its link was deleted")
		}
		if err := store.LinkCharacter(player, 9); err != nil {
			t.Fatal(err)
		}
		if character, _, _ := store.CharacterOf(player); character != 9 {
			t.Fatalf("the character is %d, want 9", character)
		}
	})
	t.Run("a link of an account that is not there is not kept", func(t *testing.T) {
		store := newStore(t)
		if err := store.LinkCharacter(99, 7); err != nil {
			t.Fatal(err)
		}
		if _, linked, _ := store.CharacterOf(99); linked {
			t.Fatal("a player with no account has a character")
		}
	})
	t.Run("an account says its kind, and a deleted one has none", func(t *testing.T) {
		store := newStore(t)
		temporary := must(t)(store.NewTemporaryAccount("An"))
		guest := must(t)(store.FindOrMakeGuestAccount(auth.TokenHash{1}))
		for player, want := range map[auth.PlayerID]auth.AccountKind{
			temporary: auth.AccountKindTemporary, guest: auth.AccountKindGuest,
		} {
			if kind, ok, err := store.KindOf(player); err != nil || !ok || kind != want {
				t.Fatalf("the kind of %d is %d, %v, %v; want %d", player, kind, ok, err, want)
			}
		}
		if err := store.DeleteTemporaryAccount(temporary); err != nil {
			t.Fatal(err)
		}
		for _, player := range []auth.PlayerID{temporary, 99} {
			if _, ok, err := store.KindOf(player); err != nil || ok {
				t.Fatalf("the player %d has an account: %v, %v", player, ok, err)
			}
		}
	})
	t.Run("the temporary accounts go with their links and the guests stay", func(t *testing.T) {
		store := newStore(t)
		temporary := must(t)(store.NewTemporaryAccount("An"))
		other := must(t)(store.NewTemporaryAccount("Binh"))
		guest := must(t)(store.FindOrMakeGuestAccount(auth.TokenHash{1}))
		for index, player := range []auth.PlayerID{temporary, other, guest} {
			if err := store.LinkCharacter(player, auth.CharacterID(index+1)); err != nil {
				t.Fatal(err)
			}
		}
		if err := store.DeleteTemporaryAccount(guest); err != nil {
			t.Fatal(err)
		}
		if err := store.DeleteTemporaryAccount(temporary); err != nil {
			t.Fatal(err)
		}
		if _, linked, _ := store.CharacterOf(temporary); linked {
			t.Fatal("a deleted temporary account keeps its character")
		}
		if err := store.DeleteTemporaryAccounts(); err != nil {
			t.Fatal(err)
		}
		if _, linked, _ := store.CharacterOf(other); linked {
			t.Fatal("a temporary account was kept by DeleteTemporaryAccounts")
		}
		if _, linked, _ := store.CharacterOf(guest); !linked {
			t.Fatal("a guest lost its character to a delete of the temporary accounts")
		}
		if again := must(t)(store.FindOrMakeGuestAccount(auth.TokenHash{1})); again != guest {
			t.Fatalf("the guest is %d after the deletes, want %d", again, guest)
		}
	})
}

// must returns the value of a call that returns an error too, and fails the test on the error.
func must(t *testing.T) func(auth.PlayerID, error) auth.PlayerID {
	return func(player auth.PlayerID, err error) auth.PlayerID {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return player
	}
}
