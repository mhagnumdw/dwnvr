package email

import "github.com/mhagnumdw/dwnvr/internal/message"

// What this package says to the screen (see package message). `reason` is what
// the server, or the network, answered, as it came.
var (
	msgTimeout          = message.Define("smtpTimeout", "the server {address} didn't answer in {timeout}: {reason}")
	msgConnect          = message.Define("smtpConnect", "connecting to {address}: {reason}")
	msgTLS              = message.Define("smtpTls", "opening TLS with {address}: {reason}")
	msgGreeting         = message.Define("smtpGreeting", "talking to {address}: {reason}")
	msgNoStartTLS       = message.Define("smtpNoStartTls", "{address} doesn't offer STARTTLS: nothing was sent, not even the password")
	msgNoLogin          = message.Define("smtpNoLogin", "{address} doesn't take a login, and smtp.username is filled in")
	msgLoginRefused     = message.Define("smtpLoginRefused", "the server refused the login: {reason}")
	msgSenderRefused    = message.Define("smtpSenderRefused", "the server refused the sender {email}: {reason}")
	msgRecipientRefused = message.Define("smtpRecipientRefused", "the server refused the recipient {email}: {reason}")
	msgMessageRefused   = message.Define("smtpMessageRefused", "the server refused the message: {reason}")
	msgSending          = message.Define("smtpSending", "sending the message: {reason}")
)

// failed is the message of a step that failed, with the reason in it.
func failed(kind message.Kind, p message.Params, err error) error {
	if p == nil {
		p = message.Params{}
	}
	p["reason"] = message.From(err)
	return kind.With(p).Because(err)
}
