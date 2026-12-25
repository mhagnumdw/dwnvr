// Package users keeps who can log into dwnvr besides the owner:
// users.json, each person's password and role.
//
// The owner stays in dwnvr.yaml (server.username and server.password), always
// an admin, and is the way back if everything goes wrong. Here is only what the
// screen writes.
//
// What reaches the screen, the validation errors and the file warnings
// included, is a message with a code (see messages.go).
package users

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mhagnumdw/dwnvr/internal/config"
	"github.com/mhagnumdw/dwnvr/internal/message"
)

// Role says what the person can do. The admin does everything; the viewer
// sees the cameras, the recordings and the detections, and doesn't touch user
// management nor see the server diagnostics.
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleViewer Role = "viewer"
)

func (p Role) valid() bool { return p == RoleAdmin || p == RoleViewer }

// FileData is users.json.
type FileData struct {
	// Owner keeps what dwnvr.yaml doesn't have about the owner. Their password
	// stays in the yaml.
	Owner Owner  `json:"owner"`
	Users []User `json:"users"`
}

type Owner struct {
	// Display name. Empty means "use the username from dwnvr.yaml".
	Name string `json:"name,omitempty"`
	// Avatar is the id of the photo in the avatars/ folder, or empty (see SetAvatar).
	Avatar string `json:"avatar,omitempty"`
	// Language is the same as User's.
	Language string `json:"language,omitempty"`
}

type User struct {
	// Username is the login: short, fixed, chosen by the admin (see
	// ValidateUsername).
	Username string `json:"username"`
	// Name is the display name.
	Name string `json:"name"`
	// Email is where the invite link goes, or empty. Unique among people,
	// case-insensitive (see ValidateEmail).
	Email string `json:"email,omitempty"`
	Role  Role   `json:"role"`
	// PasswordHash is the stored value (see HashPassword), never the password.
	// Empty means "hasn't set it yet": nobody logs in with this user.
	PasswordHash string `json:"passwordHash,omitempty"`
	// Link is the open invite link, or nil. One per person: generating another
	// replaces this one.
	Link *Link `json:"invite,omitempty"`
	// Avatar is the id of the photo in the avatars/ folder, or empty (see SetAvatar).
	Avatar string `json:"avatar,omitempty"`
	// Language is the one the person chose, one of Languages, or empty while they
	// haven't: the screen follows the browser's. Read it through KnownLanguage.
	Language  string    `json:"language,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	// ActiveSince is when the person set the password through the link, or
	// zero while they haven't. Changing one's own password doesn't touch it; a new
	// link zeroes it.
	ActiveSince time.Time `json:"activeSince,omitzero"`
}

// Link is what users.json keeps of the invite link: the token's SHA-256,
// never the token. Whoever reads the file can't build the link.
type Link struct {
	TokenSha256 string    `json:"tokenSha256"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

// Status says where the person stands: "active" (has a password),
// "invitePending" (can still set the password through the link) or
// "inviteExpired" (needs another link to log in).
func (u User) Status(now time.Time) string {
	switch {
	case u.Link != nil && now.Before(u.Link.ExpiresAt):
		return "invitePending"
	case u.Link == nil && u.PasswordHash != "":
		return "active"
	}
	return "inviteExpired"
}

// ValidationError is the error for what someone typed or asked for, with the
// message to be read on screen. The API returns it as 400.
type ValidationError struct{ *message.Message }

// The fields of the person forms, with their name in the API JSON: they're
// the keys of FieldErrors.
const (
	FieldUsername = "username"
	FieldName     = "name"
	FieldEmail    = "email"
)

// fieldOrder is the order the fields show up on screen.
var fieldOrder = []string{FieldName, FieldUsername, FieldEmail}

// FieldErrors are a form's validation errors, field by field: the key is the
// field (FieldUsername, FieldName, FieldEmail) and the value, the message for
// the screen, under it. Empty means "all good". As an error, the API returns it
// as 400, with the messages per field.
type FieldErrors map[string]*message.Message

// First is the first one, in screen order, for whoever shows just one, or nil.
func (r FieldErrors) First() *message.Message {
	for _, field := range fieldOrder {
		if m, ok := r[field]; ok {
			return m
		}
	}
	for _, m := range r {
		return m // field not in fieldOrder
	}
	return nil
}

func (r FieldErrors) Error() string { return r.First().Error() }

var (
	// ErrNotFound is a person who isn't registered.
	ErrNotFound = msgUserNotFound.New()
	// ErrInvalidLink is a link that expired, was already used, was replaced by
	// another or was made up: for whoever opens it, the way out is the same, ask
	// for another.
	ErrInvalidLink = msgInviteInvalid.New()
)

var usernameFormat = regexp.MustCompile(`^[a-z0-9._-]+$`)

// ValidateUsername checks the login: lowercase letters, digits, ".", "_" and
// "-", up to MaxUsernameLen characters.
func ValidateUsername(u string) error {
	if u == "" {
		return ValidationError{msgUsernameEmpty.New()}
	}
	if len(u) > MaxUsernameLen {
		return ValidationError{msgUsernameTooLong.With(message.Params{"max": MaxUsernameLen})}
	}
	if !usernameFormat.MatchString(u) {
		return ValidationError{msgUsernameFormat.New()}
	}
	return nil
}

// ValidateName checks the display name and returns it without surrounding spaces.
func ValidateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "", ValidationError{msgNameEmpty.New()}
	case utf8.RuneCountInString(name) > MaxNameLen:
		return "", ValidationError{msgNameTooLong.With(message.Params{"max": MaxNameLen})}
	case strings.IndexFunc(name, unicode.IsControl) >= 0:
		return "", ValidationError{msgNameControlChar.New()}
	}
	return name, nil
}

// ValidateEmail checks the person's e-mail: a single address, without a name
// in front, like "fulano@exemplo.com". Empty is valid: a person without
// e-mail.
func ValidateEmail(email string) (string, error) {
	email = strings.TrimSpace(email)
	switch {
	case email == "":
		return "", nil
	case len(email) > MaxEmailLen:
		return "", ValidationError{msgEmailTooLong.With(message.Params{"max": MaxEmailLen})}
	}
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
		return "", ValidationError{MsgEmailInvalid.New()}
	}
	return email, nil
}

// ValidEmail is the person's e-mail, if it passes ValidateEmail, or empty: one
// written wrong by hand in the file counts as no e-mail, and isn't removed from
// it.
func (u User) ValidEmail() string {
	if e, err := ValidateEmail(u.Email); err == nil && e == u.Email {
		return e
	}
	return ""
}

// emailInUse says whether another person, other than except, already has the
// e-mail. It counts every entry in the file, even an ignored one: it may become
// valid again when someone fixes it.
func emailInUse(a *FileData, email, except string) bool {
	return slices.ContainsFunc(a.Users, func(u User) bool {
		return u.Username != except && strings.EqualFold(u.Email, email)
	})
}

// ValidatePassword only checks the length, in characters: no composition
// rule, as NIST SP 800-63B asks.
func ValidatePassword(password string) error {
	n := utf8.RuneCountInString(password)
	switch {
	case n < MinPasswordLen:
		return ValidationError{msgPassTooShort.With(message.Params{"min": MinPasswordLen})}
	case n > MaxPasswordLen:
		return ValidationError{msgPassTooLong.With(message.Params{"max": MaxPasswordLen})}
	}
	return nil
}

// KnownLanguage is the language, if it's one of Languages, or empty: one
// written wrong by hand in the file counts as not chosen.
func KnownLanguage(language string) string {
	if slices.Contains(Languages, language) {
		return language
	}
	return ""
}

// Registry is users.json loaded. It's read once, at boot, and each change
// writes the whole file and swaps the in-memory copy.
type Registry struct {
	path string
	// avatarDir is the photos folder, next to users.json.
	avatarDir string
	// owner is server.username from dwnvr.yaml: nobody in the file may have the
	// same login.
	owner string

	mu   sync.RWMutex
	data FileData
	// unreadable keeps why the file couldn't be read. With it, the registry
	// stays empty and Update refuses: writing over it would erase whoever is in the
	// file.
	unreadable error
	// warnings are the problems of the file entries (see warningsOf), redone on
	// every change: fixing it on screen removes the warning without a restart.
	warnings []*message.Message

	// now is the links' clock. Tests swap it to expire a link without
	// waiting.
	now func() time.Time
}

// Open reads users.json. A file that doesn't exist is an empty registry.
//
// An invalid entry doesn't block boot nor vanish from the file: it's left out
// of Find and becomes a warning, for the log and for the Diagnostics warnings
// (see Warnings). An unreadable file doesn't block boot either, because
// recording must not stop because of it: the error comes back, and the
// registry comes empty and refuses to write. Only the owner logs in until the
// file is fixed.
func Open(path, owner string) (c *Registry, warnings []*message.Message, err error) {
	c = &Registry{path: path, avatarDir: filepath.Join(filepath.Dir(path), "avatars"),
		owner: owner, now: time.Now}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &c.data)
	}
	if err != nil {
		c.data, c.unreadable = FileData{}, fmt.Errorf("%s unreadable: %w", path, err)
		return c, nil, c.unreadable
	}

	c.warnings = c.warningsOf(&c.data)
	return c, slices.Clone(c.warnings), nil
}

// warningsOf lists what isn't valid in the file entries, which only editing
// by hand can write: an ignored entry, an unreadable e-mail and a repeated
// one.
func (c *Registry) warningsOf(data *FileData) (warnings []*message.Message) {
	seen := map[string]bool{}
	var withEmail []User // the ones with a valid e-mail so far, without repeats
	for i, u := range data.Users {
		if reason := c.ignoreReason(u, seen); reason != nil {
			warnings = append(warnings, msgEntryIgnored.With(message.Params{"position": i, "username": u.Username, "reason": reason}))
		}
		seen[u.Username] = true
		if u.Email == "" {
			continue
		}
		if u.ValidEmail() == "" {
			warnings = append(warnings, msgEntryEmail.With(message.Params{"username": u.Username, "email": u.Email}))
			continue
		}
		// EqualFold, as in FindByEmail and emailInUse: with ToLower, a pair only
		// EqualFold matches ("s" and "ſ") wouldn't log in by e-mail and wouldn't get a
		// warning.
		i := slices.IndexFunc(withEmail, func(o User) bool { return strings.EqualFold(o.Email, u.Email) })
		if i >= 0 {
			warnings = append(warnings, msgEntryEmailTwice.With(message.Params{
				"username": u.Username, "email": u.Email, "other": withEmail[i].Username}))
			continue
		}
		withEmail = append(withEmail, u)
	}
	return warnings
}

// Warnings lists what isn't valid in the file entries now (see warningsOf).
func (c *Registry) Warnings() []*message.Message {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return slices.Clone(c.warnings)
}

// Unreadable says why the file couldn't be read at boot, or nil.
func (c *Registry) Unreadable() error {
	return c.unreadable // only Open writes it
}

// ignoreReason says why the entry isn't valid, or nil if it is. seen are the
// logins of the previous entries: on a repeat, the first one wins.
func (c *Registry) ignoreReason(u User, seen map[string]bool) *message.Message {
	if err := ValidateUsername(u.Username); err != nil {
		return message.From(err)
	}
	switch {
	case u.Username == c.owner:
		return msgEntryOfOwner.New()
	case seen[u.Username]:
		return msgEntryRepeated.New()
	case !u.Role.valid():
		return msgEntryRole.With(message.Params{"role": u.Role})
	}
	return nil
}

// Find looks the person up by login. The owner isn't here: they come from
// dwnvr.yaml.
func (c *Registry) Find(username string) (User, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if i := c.indexOf(&c.data, username); i >= 0 {
		return c.data.Users[i], true
	}
	return User{}, false
}

// FindByEmail looks the person up by e-mail, case-insensitively. A repeated
// e-mail in the file finds nobody, because it doesn't say who is logging in; it
// counts every entry, even an ignored one, like emailInUse. An ignored entry
// isn't found, as in Find.
func (c *Registry) FindByEmail(email string) (User, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	found := -1
	for i, u := range c.data.Users {
		if e := u.ValidEmail(); e == "" || !strings.EqualFold(e, email) {
			continue
		}
		if found >= 0 {
			return User{}, false
		}
		found = i
	}
	if found < 0 || c.indexOf(&c.data, c.data.Users[found].Username) != found {
		return User{}, false
	}
	return c.data.Users[found], true
}

// indexOf finds the person's valid entry in the file, or -1.
func (c *Registry) indexOf(data *FileData, username string) int {
	seen := map[string]bool{}
	for i, u := range data.Users {
		if c.ignoreReason(u, seen) == nil && u.Username == username {
			return i
		}
		seen[u.Username] = true
	}
	return -1
}

// List returns the valid people, in file order. An invalid entry is left
// out, as in Find.
func (c *Registry) List() []User {
	c.mu.RLock()
	defer c.mu.RUnlock()
	list := []User{}
	seen := map[string]bool{}
	for _, u := range c.data.Users {
		if c.ignoreReason(u, seen) == nil {
			list = append(list, u)
		}
		seen[u.Username] = true
	}
	return list
}

// Owner returns what the file keeps about the owner.
func (c *Registry) Owner() Owner {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data.Owner
}

// Count says how many entries the file has, valid or not.
func (c *Registry) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data.Users)
}

// Update applies f to a copy of the file, writes it and only then swaps the
// in-memory copy: if f or the write fail, nothing changes. One change at a
// time, so two tabs don't lose each other's change.
func (c *Registry) Update(f func(*FileData) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.unreadable != nil {
		return fmt.Errorf("the registry is not saved while the file is unreadable: %w", c.unreadable)
	}

	updated := FileData{Owner: c.data.Owner, Users: append([]User(nil), c.data.Users...)}
	// Link is a pointer: without the copy, f would touch the in-memory copy's
	// before the write succeeded.
	for i, u := range updated.Users {
		if u.Link != nil {
			l := *u.Link
			updated.Users[i].Link = &l
		}
	}
	if err := f(&updated); err != nil {
		return err
	}
	if updated.Users == nil {
		updated.Users = []User{} // "users": [], not null
	}
	b, err := json.MarshalIndent(updated, "", "  ")
	if err != nil {
		return err
	}
	// 0600, like .session-secret: the file has the stored passwords.
	if err := config.WriteAtomic(c.path, append(b, '\n'), 0o600); err != nil {
		return err
	}
	c.data = updated
	c.warnings = c.warningsOf(&c.data)
	return nil
}
