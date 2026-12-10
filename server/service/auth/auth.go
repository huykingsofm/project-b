// Package auth is the login of the server and its accounts: it says who a connection is, as a
// player, from the name of a temporary account or from the token of a guest, and knows nothing of
// the game or of the network (plan/en/accounts.md).
package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxNameLength is the most characters that the name of a temporary account may have.
const MaxNameLength = 24

// TokenLength is the length of the token of a guest: 32 random bytes written in base64url, with
// no padding.
const TokenLength = 43

// tokenBytes is how many bytes a token holds.
const tokenBytes = 32

// The kinds of account.
const (
	// AccountKindTemporary is an account of development, removed with its character when its
	// connection closes.
	AccountKindTemporary AccountKind = iota + 1
	// AccountKindGuest is an account that is kept, known by the token that its browser holds.
	AccountKindGuest
)

// ErrBadName is returned for the name of a temporary account that is empty, too long or has a
// control character.
var ErrBadName = errors.New("auth: the name is not allowed")

// ErrBadToken is returned for a token of a guest that is not 32 bytes in base64url.
var ErrBadToken = errors.New("auth: the token is not one")

// ErrTemporaryClosed is returned for a temporary account when the server does not make them.
var ErrTemporaryClosed = errors.New("auth: temporary accounts are closed")

// PlayerID is the number of a player, the ID of its account: a person, whatever characters it
// plays. An ID is never given twice.
type PlayerID uint64

// CharacterID is the number of a character that the game gave the player.
type CharacterID uint64

// AccountKind is what kind of account a player has.
type AccountKind uint8

// TokenHash is the SHA-256 of the token of a guest: the store keeps it and never the token.
type TokenHash [sha256.Size]byte

// Login is who a connection is.
type Login struct {
	Player PlayerID
	Kind   AccountKind
}

// Store is where the accounts and the characters they play are kept. The service defines it, and
// a package of its own implements it.
type Store interface {
	// NewTemporaryAccount makes a temporary account with the name, and returns its ID.
	NewTemporaryAccount(name string) (PlayerID, error)
	// DeleteTemporaryAccount deletes the temporary account, with its link to a character; it does
	// nothing for an account that is gone or is not temporary.
	DeleteTemporaryAccount(player PlayerID) error
	// DeleteTemporaryAccounts deletes every temporary account.
	DeleteTemporaryAccounts() error
	// FindOrMakeGuestAccount returns the guest account of the hash of the token, and makes it
	// when there is none; two calls with one hash at once give one account.
	FindOrMakeGuestAccount(hash TokenHash) (PlayerID, error)
	// LinkCharacter says that the player plays the character; a player that has a link keeps it.
	LinkCharacter(player PlayerID, character CharacterID) error
	// UnlinkCharacter deletes the link of the player to its character; it does nothing for a
	// player that has none.
	UnlinkCharacter(player PlayerID) error
	// CharacterOf returns the character that the player plays, if it has one.
	CharacterOf(player PlayerID) (CharacterID, bool, error)
	// KindOf returns the kind of the account of the player, and false when it has none.
	KindOf(player PlayerID) (AccountKind, bool, error)
}

// Options are what the service allows.
type Options struct {
	// AllowTemporary says whether temporary accounts are made: only in development.
	AllowTemporary bool
}

// Service logs players in and keeps their accounts.
type Service struct {
	store   Store
	options Options
}

// New makes a service on the store.
func New(store Store, options Options) *Service {
	return &Service{store: store, options: options}
}

// LoginTemporary makes a temporary account with the name. It returns ErrTemporaryClosed when the
// service does not make them, and ErrBadName for a name that is not allowed.
func (service *Service) LoginTemporary(name string) (Login, error) {
	if !service.options.AllowTemporary {
		return Login{}, ErrTemporaryClosed
	}
	name = strings.TrimSpace(name)
	if !isAllowedName(name) {
		return Login{}, ErrBadName
	}
	player, err := service.store.NewTemporaryAccount(name)
	if err != nil {
		return Login{}, err
	}
	return Login{Player: player, Kind: AccountKindTemporary}, nil
}

// LoginGuest returns the guest account of the token, and makes it for a token that no account
// has. It returns ErrBadToken for a token that is not 32 bytes in base64url.
func (service *Service) LoginGuest(token string) (Login, error) {
	hash, err := hashOfToken(token)
	if err != nil {
		return Login{}, err
	}
	player, err := service.store.FindOrMakeGuestAccount(hash)
	if err != nil {
		return Login{}, err
	}
	return Login{Player: player, Kind: AccountKindGuest}, nil
}

// ForgetTemporary deletes a temporary account, once its connection is gone.
func (service *Service) ForgetTemporary(player PlayerID) error {
	return service.store.DeleteTemporaryAccount(player)
}

// ForgetEveryTemporary deletes every temporary account: at the start, no connection holds one.
func (service *Service) ForgetEveryTemporary() error {
	return service.store.DeleteTemporaryAccounts()
}

// LinkCharacter says that the player plays the character.
func (service *Service) LinkCharacter(player PlayerID, character CharacterID) error {
	return service.store.LinkCharacter(player, character)
}

// UnlinkCharacter deletes the link of the player to its character: the world no longer knows it.
func (service *Service) UnlinkCharacter(player PlayerID) error {
	return service.store.UnlinkCharacter(player)
}

// CharacterOf returns the character that the player plays, if it has one.
func (service *Service) CharacterOf(player PlayerID) (CharacterID, bool, error) {
	return service.store.CharacterOf(player)
}

// KindOf returns the kind of the account of the player, and false when it has none: it was deleted,
// or never made.
func (service *Service) KindOf(player PlayerID) (AccountKind, bool, error) {
	return service.store.KindOf(player)
}

// hashOfToken is the hash of a token of TokenLength characters of base64url that hold tokenBytes
// bytes, or ErrBadToken.
func hashOfToken(token string) (TokenHash, error) {
	if len(token) != TokenLength {
		return TokenHash{}, ErrBadToken
	}
	random, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(random) != tokenBytes {
		return TokenHash{}, ErrBadToken
	}
	return sha256.Sum256(random), nil
}

func isAllowedName(name string) bool {
	if length := utf8.RuneCountInString(name); length == 0 || length > MaxNameLength {
		return false
	}
	return !strings.ContainsFunc(name, unicode.IsControl)
}
