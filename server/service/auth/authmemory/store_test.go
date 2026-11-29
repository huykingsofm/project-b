package authmemory_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/server/service/auth/authmemory"
)

func TestThePlayersAreNumberedFromOne(t *testing.T) {
	store := authmemory.New()

	first, _ := store.NewPlayer("An")
	second, _ := store.NewPlayer("Binh")

	if first != 1 || second != 2 {
		t.Fatalf("the players are %d and %d, want 1 and 2", first, second)
	}
}

func TestATokenIsSavedForAPlayerThatExistsAndForNoOther(t *testing.T) {
	store := authmemory.New()
	player, _ := store.NewPlayer("An")

	if err := store.SaveToken("a token", player); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveToken("another", auth.PlayerID(9)); err == nil {
		t.Fatal("a token was saved for a player that does not exist")
	}

	if got, ok := store.PlayerOfToken("a token"); !ok || got != player {
		t.Fatalf("the token belongs to %d, %v; want %d", got, ok, player)
	}
	if _, ok := store.PlayerOfToken("another"); ok {
		t.Fatal("a token that was refused is held")
	}
}
