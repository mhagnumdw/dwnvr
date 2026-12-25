package api

import (
	"cmp"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mhagnumdw/dwnvr/internal/alert"
	"github.com/mhagnumdw/dwnvr/internal/config"
	"github.com/mhagnumdw/dwnvr/internal/email"
	"github.com/mhagnumdw/dwnvr/internal/language"
	"github.com/mhagnumdw/dwnvr/internal/message"
	"github.com/mhagnumdw/dwnvr/internal/users"
)

// What the API does with email: the Diagnostics test, the pieces of the invite
// link by email (the route is in users.go) and the email alert as the Alert tab
// shows it.

// noEmail rejects what sends email when the smtp section is not enabled, saying
// why.
func (s *Server) noEmail(w http.ResponseWriter) bool {
	if s.sending != nil {
		return false
	}
	msg := msgEmailNotSet.New()
	if s.cfg().SMTP.Problem != nil {
		msg = msgEmailOff.With(message.Params{"reason": s.cfg().SMTP.Problem})
	}
	writeError(w, http.StatusConflict, msg)
	return true
}

// linkToken extracts the token from the invite link, the way the screen
// builds it: http(s)://address/path#invite?token=…. Any other form is
// rejected: the email only carries an invite link.
func linkToken(link string) (string, bool) {
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.User != nil || u.RawQuery != "" {
		return "", false
	}
	rest, ok := strings.CutPrefix(u.Fragment, "invite?")
	if !ok {
		return "", false
	}
	q, err := url.ParseQuery(rest)
	if err != nil || len(q) != 1 || len(q["token"]) != 1 || q.Get("token") == "" {
		return "", false
	}
	return q.Get("token"), true
}

// inviteMessage is the email with the link to set the password, in the language
// the person chose, or in the installation's while they haven't.
func inviteMessage(u users.User, to, link, installation string) email.Message {
	t := emailTexts.In(cmp.Or(language.OrEmpty(u.Language), installation))
	return email.Message{
		To:      []string{to},
		Subject: t.inviteSubject,
		Text:    t.inviteBody(u.Name, u.Username, link, int(users.InviteValidity.Minutes())),
	}
}

// handleEmailTest sends a test email, for the admin to check the smtp section
// without registering anyone. The server error comes the way it answered.
func (s *Server) handleEmailTest(w http.ResponseWriter, r *http.Request) {
	if s.noEmail(w) {
		return
	}
	var req struct {
		To string `json:"to"`
	}
	if !readBody(w, r, &req) {
		return
	}
	to, err := users.ValidateEmail(req.To)
	if err != nil || to == "" {
		writeError(w, http.StatusBadRequest, users.MsgEmailInvalid.New())
		return
	}
	t := emailTexts.In(s.cfg().Language)
	m := email.Message{To: []string{to}, Subject: t.testSubject, Text: t.testBody}
	if err := s.sending.Send(r.Context(), m); err != nil {
		s.log.Warn("the test email did not go", "by", personOf(r).Username, "err", err)
		writeError(w, http.StatusBadGateway, msgEmailDidNotGo.With(message.Params{"reason": message.From(err)}))
		return
	}
	s.log.Info("test email sent", "by", personOf(r).Username)
	writeJSON(w, map[string]string{"sentTo": to})
}

// smtpInfo is the smtp section as Diagnostics shows it: without the login and
// without the password. The message is the reason email is disabled, when there
// is one.
type smtpInfo struct {
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	Security string `json:"security,omitempty"`
	From     string `json:"from,omitempty"`
	*message.Message
}

// smtpInDiagnostics is nil without the smtp section: whoever does not configure
// it does not see the card.
func smtpInDiagnostics(c config.SMTP) *smtpInfo {
	if c.Host == "" && c.Problem == nil {
		return nil
	}
	return &smtpInfo{Host: c.Host, Port: c.Port, Security: c.Security, From: c.From, Message: c.Problem}
}

// emailAlert is the "Where it goes" of the Alert tab: the list that receives,
// with the since when and the error if the notifier is failing; or, without the
// notifier, the dwnvr.yaml sections that are missing, with the reason the smtp
// section was rejected. Only the admin receives it, because it carries the
// addresses.
type emailAlert struct {
	To           []string         `json:"to,omitempty"`
	FailingSince *time.Time       `json:"failingSince,omitempty"`
	Missing      []string         `json:"missing,omitempty"`
	SMTPError    *message.Message `json:"smtpError,omitempty"`
	*message.Message
}

func (s *Server) emailAlert() emailAlert {
	cfg := s.cfg()
	if missing := alert.MissingForEmail(cfg); len(missing) > 0 {
		return emailAlert{Missing: missing, SMTPError: cfg.SMTP.Problem}
	}
	a := emailAlert{To: cfg.Alerts.Email.To}
	// The notifier state only exists after some camera has enabled the alert.
	if c := s.mgr.Alerts(); c != nil {
		for _, m := range c.NotifierStates() {
			if m.Name == alert.NotifierEmail && !m.FailingSince.IsZero() {
				a.FailingSince, a.Message = &m.FailingSince, m.Err
			}
		}
	}
	return a
}
