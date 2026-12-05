package auth_test

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/server/service/auth/authmemory"
)

// newToken is a token of a guest as a client makes it: 32 random bytes in base64url.
func newToken(t *testing.T) string {
	t.Helper()
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(random)
}

func TestEachTemporaryAccountIsAPlayerOfItsOwn(t *testing.T) {
	service := auth.New(authmemory.New(), auth.Options{AllowTemporary: true})

	first, err := service.LoginTemporary("An")
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.LoginTemporary("An")
	if err != nil {
		t.Fatal(err)
	}

	if first.Player == 0 || first.Player == second.Player ||
		first.Kind != auth.AccountKindTemporary {
		t.Fatalf("the logins are %+v and %+v, want two temporary players", first, second)
	}
}

func TestATemporaryAccountIsRefusedWhenTheyAreClosed(t *testing.T) {
	service := auth.New(authmemory.New(), auth.Options{})

	if _, err := service.LoginTemporary("An"); !errors.Is(err, auth.ErrTemporaryClosed) {
		t.Fatalf("the login gave %v, want %v", err, auth.ErrTemporaryClosed)
	}
}

func TestATokenIsTheSameGuestEachTimeAndAnotherTokenAnotherGuest(t *testing.T) {
	service := auth.New(authmemory.New(), auth.Options{})
	token := newToken(t)

	first, err := service.LoginGuest(token)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := service.LoginGuest(token)
	other, _ := service.LoginGuest(newToken(t))

	if first.Kind != auth.AccountKindGuest || again != first || other.Player == first.Player {
		t.Fatalf("the logins are %+v, %+v and %+v", first, again, other)
	}
}

func TestATokenThatIsNot32BytesInBase64URLIsRefused(t *testing.T) {
	service := auth.New(authmemory.New(), auth.Options{})
	token := newToken(t)
	tokens := map[string]string{
		"empty":           "",
		"too short":       token[:auth.TokenLength-1],
		"too long":        token + "A",
		"padded":          base64.URLEncoding.EncodeToString(make([]byte, 32)),
		"not base64url":   strings.Repeat("+", auth.TokenLength),
		"a last bit left": token[:auth.TokenLength-1] + "B",
	}
	for what, token := range tokens {
		if _, err := service.LoginGuest(token); !errors.Is(err, auth.ErrBadToken) {
			t.Errorf("the token that is %s gave %v, want %v", what, err, auth.ErrBadToken)
		}
	}
}

func TestANameThatIsEmptyTooLongOrHasAControlCharacterIsRefused(t *testing.T) {
	service := auth.New(authmemory.New(), auth.Options{AllowTemporary: true})
	names := map[string]string{
		"empty":            "",
		"only spaces":      "   ",
		"too long":         strings.Repeat("a", auth.MaxNameLength+1),
		"a control char":   "An\nBinh",
		"a long name in ŕ": strings.Repeat("ŕ", auth.MaxNameLength+1),
	}
	for what, name := range names {
		if _, err := service.LoginTemporary(name); !errors.Is(err, auth.ErrBadName) {
			t.Fatalf("the name that is %s gave %v, want %v", what, err, auth.ErrBadName)
		}
	}
	if _, err := service.LoginTemporary(strings.Repeat("ŕ", auth.MaxNameLength)); err != nil {
		t.Fatalf("a name of the most characters was refused: %v", err)
	}
}

func TestATemporaryAccountThatIsForgottenLosesItsCharacter(t *testing.T) {
	service := auth.New(authmemory.New(), auth.Options{AllowTemporary: true})
	login, _ := service.LoginTemporary("An")
	if err := service.LinkCharacter(login.Player, 5); err != nil {
		t.Fatal(err)
	}

	if err := service.ForgetTemporary(login.Player); err != nil {
		t.Fatal(err)
	}

	if _, linked, _ := service.CharacterOf(login.Player); linked {
		t.Fatal("a forgotten temporary account keeps its character")
	}
}
