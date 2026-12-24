package config

import (
	"net"
	"net/mail"
	"slices"
	"strings"

	"github.com/mhagnumdw/dwnvr/internal/message"
)

// SMTP is the server that sends dwnvr's e-mails, like the invite link.
// Optional: without Host, dwnvr sends nothing, and the screen hides what's
// e-mail related. Any provider that speaks SMTP works; nothing here is
// specific to one.
type SMTP struct {
	Host string `yaml:"host"`
	// Port zero is the Security's default (see DefaultSMTPPort).
	Port int `yaml:"port"`
	// Security is starttls (the default), tls or none (see SMTPSecurityModes).
	Security string `yaml:"security"`
	// Username and Password go together: both empty is a server that doesn't
	// ask for login, like a relay on the local network.
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	// From is the sender, like "dwnvr <alertas@exemplo.com>". Empty means the
	// Username, when it's an address.
	From string `yaml:"from"`

	// Problem is why the section, filled in, doesn't work, or nil. With it
	// e-mail stays off until someone fixes dwnvr.yaml: there's no default to
	// stand in for a wrong server.
	Problem *message.Message `yaml:"-"`
}

// Enabled says whether a server is configured and passed the check.
func (s SMTP) Enabled() bool { return s.Host != "" && s.Problem == nil }

// SMTPSecurityModes are the values accepted in smtp.security.
var SMTPSecurityModes = []string{"starttls", "tls", "none"}

// check fills in the section's defaults and says what keeps it from working,
// or nil if nothing. The whole section empty isn't an error: it's e-mail
// turned off.
func (s *SMTP) check() *message.Message {
	if s.Host == "" {
		if *s != (SMTP{}) {
			return msgSMTPHostEmpty.New()
		}
		return nil
	}
	if strings.ContainsAny(s.Host, " /") {
		return msgSMTPHostInvalid.With(message.Params{"value": s.Host})
	}
	if _, _, err := net.SplitHostPort(s.Host); err == nil {
		return msgSMTPHostWithPort.With(message.Params{"value": s.Host})
	}

	if s.Security == "" {
		s.Security = SMTPSecurityModes[0]
	}
	if !slices.Contains(SMTPSecurityModes, s.Security) {
		return unknownValue("smtp.security", s.Security, SMTPSecurityModes)
	}
	if s.Port == 0 {
		s.Port = DefaultSMTPPort[s.Security]
	}
	if !SMTPPortRange.Contains(int64(s.Port)) {
		return SMTPPortRange.reject("smtp.port", s.Port)
	}

	if (s.Username == "") != (s.Password == "") {
		return msgSMTPLoginIncomplete.New()
	}
	// net/smtp only sends the password over TLS or to the local machine, and
	// checks it by the name written here: these three are the ones it
	// accepts.
	local := s.Host == "localhost" || s.Host == "127.0.0.1" || s.Host == "::1"
	if s.Security == "none" && s.Username != "" && !local {
		return msgSMTPLoginWithoutTLS.With(message.Params{"host": s.Host})
	}

	if s.From == "" {
		if _, err := mail.ParseAddress(s.Username); err != nil {
			return msgSMTPFromEmpty.New()
		}
		s.From = s.Username
	}
	if _, err := mail.ParseAddress(s.From); err != nil {
		return msgSMTPFromInvalid.With(message.Params{"value": s.From})
	}
	return nil
}
