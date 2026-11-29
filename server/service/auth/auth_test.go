package auth_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/server/service/auth/authmemory"
)

func TestEachGuestIsAPlayerOfItsOwnWithATokenOfItsOwn(t *testing.T) {
	service := auth.New(authmemory.New())

	first, err := service.LoginGuest("An")
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.LoginGuest("An")
	if err != nil {
		t.Fatal(err)
	}

	if first.Player == 0 || first.Player == second.Player {
		t.Fatalf("the players are %d and %d, want two that differ", first.Player, second.Player)
	}
	if first.Token == "" || first.Token == second.Token {
		t.Fatalf("the tokens are %q and %q, want two that differ", first.Token, second.Token)
	}
}

func TestATokenComesBackAsTheSamePlayer(t *testing.T) {
	service := auth.New(authmemory.New())
	guest, _ := service.LoginGuest("An")

	back, err := service.LoginToken(guest.Token)

	if err != nil || back != guest {
		t.Fatalf("the login by the token is %+v, %v; want %+v", back, err, guest)
	}
}

func TestATokenThatNoPlayerHoldsIsRefused(t *testing.T) {
	service := auth.New(authmemory.New())

	if _, err := service.LoginToken("not a token"); !errors.Is(err, auth.ErrBadToken) {
		t.Fatalf("the login by a token that is not known gave %v, want %v", err, auth.ErrBadToken)
	}
}

func TestANameThatIsEmptyTooLongOrHasAControlCharacterIsRefused(t *testing.T) {
	service := auth.New(authmemory.New())
	names := map[string]string{
		"empty":            "",
		"only spaces":      "   ",
		"too long":         strings.Repeat("a", auth.MaxNameLength+1),
		"a control char":   "An\nBinh",
		"a long name in ŕ": strings.Repeat("ŕ", auth.MaxNameLength+1),
	}
	for what, name := range names {
		if _, err := service.LoginGuest(name); !errors.Is(err, auth.ErrBadName) {
			t.Fatalf("the name that is %s gave %v, want %v", what, err, auth.ErrBadName)
		}
	}
	if _, err := service.LoginGuest(strings.Repeat("ŕ", auth.MaxNameLength)); err != nil {
		t.Fatalf("a name of the most characters was refused: %v", err)
	}
}
