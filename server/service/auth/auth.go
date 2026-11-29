// Package auth is the login of the server: it says who a connection is, as a player, from the name
// of a guest or from a token, and knows nothing of the game or of the network.
package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxNameLength is the most characters that the name of a guest may have.
const MaxNameLength = 24

// ErrBadName is returned for the name of a guest that is empty, too long or has a control
// character.
var ErrBadName = errors.New("auth: the name of the guest is not allowed")

// ErrBadToken is returned for a token that no player holds.
var ErrBadToken = errors.New("auth: the token is not known")

// PlayerID is the number of a player: a person, whatever characters it plays.
type PlayerID uint64

// Login is who a connection is, and the token that it comes back with.
type Login struct {
	Player PlayerID
	Token  string
}

// Store is where the players and their tokens are kept. The service defines it, and a package of
// its own implements it.
type Store interface {
	// NewPlayer makes a player with the name, and returns its ID.
	NewPlayer(name string) (PlayerID, error)
	// SaveToken says that the token belongs to the player.
	SaveToken(token string, player PlayerID) error
	// PlayerOfToken returns the player that the token belongs to.
	PlayerOfToken(token string) (PlayerID, bool)
}

// Service logs players in.
type Service struct {
	store Store
}

// New makes a service on the store.
func New(store Store) *Service { return &Service{store: store} }

// LoginGuest makes a player for the guest, and a token that it comes back with. It returns
// ErrBadName for a name that is not allowed.
func (s *Service) LoginGuest(name string) (Login, error) {
	name = strings.TrimSpace(name)
	if !isAllowedName(name) {
		return Login{}, ErrBadName
	}
	player, err := s.store.NewPlayer(name)
	if err != nil {
		return Login{}, err
	}
	token, err := newToken()
	if err != nil {
		return Login{}, err
	}
	if err := s.store.SaveToken(token, player); err != nil {
		return Login{}, err
	}
	return Login{Player: player, Token: token}, nil
}

// LoginToken returns the player that holds the token. It returns ErrBadToken for a token that no
// player holds.
func (s *Service) LoginToken(token string) (Login, error) {
	player, ok := s.store.PlayerOfToken(token)
	if !ok {
		return Login{}, ErrBadToken
	}
	return Login{Player: player, Token: token}, nil
}

func isAllowedName(name string) bool {
	if length := utf8.RuneCountInString(name); length == 0 || length > MaxNameLength {
		return false
	}
	return !strings.ContainsFunc(name, unicode.IsControl)
}

// newToken is 16 random bytes, as text that is safe in a URL.
func newToken() (string, error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(random), nil
}
