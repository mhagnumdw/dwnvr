package alert

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"image/color"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mhagnumdw/dwnvr/internal/config"
	"github.com/mhagnumdw/dwnvr/internal/detect"
	"github.com/mhagnumdw/dwnvr/internal/email"
)

// Email is the notifier that sends the alert by e-mail: through the smtp
// section of dwnvr.yaml, the same as the set-password link, to the
// alerts.email.to list, in a single message to everyone.
type Email struct {
	sender email.Sender
	to     []string
	// publicURL is server.publicUrl, the base of the link to the recording;
	// empty, the e-mail goes out without the button.
	publicURL string
	// language is the installation's: the message is a single one for the whole
	// list, and an address in it doesn't have to be a person's.
	language string
}

// NewEmail builds the notifier with the smtp section on and at least one
// address in the list; without either, it returns nil, and the alert stays
// only in the record. The list comes already checked by config.Load.
func NewEmail(cfg *config.Config) (Notifier, error) {
	if !cfg.SMTP.Enabled() || len(cfg.Alerts.Email.To) == 0 {
		return nil, nil
	}
	smtp, err := email.NewSMTP(cfg.SMTP)
	if err != nil {
		return nil, err
	}
	return &Email{sender: smtp, to: cfg.Alerts.Email.To, publicURL: cfg.Server.PublicURL,
		language: cfg.Language}, nil
}

// NotifierEmail is the e-mail notifier's name, in Notifiers and in its state.
const NotifierEmail = "email"

func (e *Email) Name() string { return NotifierEmail }

// MissingForEmail says the dwnvr.yaml sections missing for the alert to go
// out by e-mail, in the order "alerts.email.to", "smtp", and nothing when the
// notifier gets built. A rejected smtp section counts as missing. The rules
// are NewEmail's.
func MissingForEmail(cfg *config.Config) []string {
	var missing []string
	if len(cfg.Alerts.Email.To) == 0 {
		missing = append(missing, "alerts.email.to")
	}
	if !cfg.SMTP.Enabled() {
		missing = append(missing, "smtp")
	}
	return missing
}

// Send builds the alert message and hands it to the server, within the ctx
// deadline and email.SendTimeout, whichever comes first.
func (e *Email) Send(ctx context.Context, a Alert) error {
	m, err := alertMessage(a, e.to, e.publicURL, e.language)
	if err != nil {
		return err
	}
	return e.sender.Send(ctx, m)
}

//go:embed email.html
var alertHTML string

var alertTemplate = template.Must(template.New("email.html").Parse(alertHTML))

// logoPNG is the dwnvr icon in the e-mail header, a 48 px PNG for density-2
// screens: Gmail and Outlook don't show SVG. It comes from
// web/public/icon-192.png, which is favicon.svg as PNG:
//
//	magick web/public/icon-192.png -resize 48x48 -strip internal/alert/logo.png
//
//go:embed logo.png
var logoPNG []byte

// frameID and logoID are the cid: by which the HTML shows the frame and the
// logo.
const (
	frameID = "quadro@dwnvr"
	logoID  = "marca@dwnvr"
)

// alertBody is what email.html gets. Every text arrives ready, and
// html/template escapes it: the camera name and the area names come from the
// user.
type alertBody struct {
	Language                                          string
	Subject, Preview, Header, Title, Subtitle, Footer string
	// Button is the text of Link; NoLinkBefore and NoLinkAfter go around
	// "server.publicUrl", in its place without the link.
	Button, NoLinkBefore, NoLinkAfter string
	// Padding only repeats an invisible character after the preview, so the
	// mail reader doesn't fill in the preview with the start of the body.
	Padding []struct{}
	Objects []emailObject
	// Logo is the cid of the header icon; Image, the frame's, empty without a frame.
	Logo, Image, ImageAlt string
	// Link opens the recording at the instant; empty without server.publicUrl.
	Link template.URL
}

type emailObject struct {
	Name, Score, Where string
	Color              template.CSS
}

// alertMessage writes an alert's e-mail, in HTML and in text, in the language
// given (see alertTexts). The subject says what matters at a glance, like
// "[Alert] Garage(Gate): person and vehicle at 14:32", with the areas some
// object fell in between parentheses, without them when the alert applies to
// the whole image, and the families in priority order, which is the objects'
// (the Recorder sorts them). The body carries the dwnvr logo at the top, the
// frame, the day, each object and the areas it fell in, and the button that
// opens the recording at the instant, when server.publicUrl says dwnvr's
// address.
func alertMessage(a Alert, to []string, publicURL, lang string) (email.Message, error) {
	t := alertTexts.In(lang)
	// The time is the server's, the same as the recordings' day and the alert
	// schedules.
	onset := time.UnixMilli(a.AtMs).In(time.Local)
	clock := onset.Format("15:04:05")
	whenWith := func(space string) string {
		return t.when(t.weekdays[onset.Weekday()], onset.Format(t.dateLayout), clock, space)
	}
	when := whenWith(" ")
	families := t.join(t.familyNames(a.Objects))
	areas := areasOf(a)
	whereInSubject := a.CameraName
	if len(areas) > 0 {
		whereInSubject += "(" + t.join(areas) + ")"
	}

	c := alertBody{
		// The subject is a single line, since sending rejects a subject with a
		// line break: one that comes in a name written by hand in cameras.json
		// becomes a space.
		Subject:  oneLine(t.subject(whereInSubject, families, onset.Format("15:04"))),
		Language: t.language,
		Header:   t.header(a.CameraName),
		Title:    capitalize(families),
		// In the HTML the date and the time don't split across a phone's line break.
		Subtitle:     t.camera(a.CameraName) + " · " + whenWith("\u00a0"),
		Footer:       t.footer(a.CameraName),
		Preview:      when,
		Button:       t.button,
		NoLinkBefore: t.noLinkBefore,
		NoLinkAfter:  t.noLinkAfter,
		Logo:         logoID,
	}
	if len(areas) > 0 {
		c.Preview = capitalize(t.inAreas(len(areas), t.join(areas))) + " · " + when
	}
	c.Padding = make([]struct{}, 90)

	var b strings.Builder
	b.WriteString(capitalize(t.firstLine(families, a.CameraName, when)) + "\n\n")
	for _, o := range a.Objects {
		name, score := capitalize(t.familyName(o.Family)), t.score(o.Score)
		fmt.Fprintf(&b, "- %s %s", name, score)
		where := t.wholeImage
		if len(o.Areas) > 0 {
			b.WriteString(", " + t.inAreas(len(o.Areas), t.join(o.Areas)))
			where = t.areas(len(o.Areas), t.join(o.Areas))
		}
		b.WriteString("\n")
		c.Objects = append(c.Objects, emailObject{Name: name, Score: score,
			Where: where, Color: template.CSS(hexColor(familyColor(o.Family)))})
	}
	if publicURL != "" {
		link := recordingLink(publicURL, a.Camera, onset)
		c.Link = template.URL(link)
		fmt.Fprintf(&b, "\n%s:\n%s\n", t.button, link)
	} else {
		b.WriteString("\n" + t.noLinkText + "\n")
	}

	m := email.Message{To: to, Subject: c.Subject, Text: b.String(),
		Attachments: []email.Attachment{{Name: "dwnvr.png", Type: "image/png", Data: logoPNG, InlineID: logoID}}}
	if len(a.Frame) > 0 {
		c.Image = frameID
		c.ImageAlt = t.frame(a.CameraName, clock)
		m.Attachments = append(m.Attachments, email.Attachment{
			Name:     fmt.Sprintf("%s-%s.jpg", a.Camera, onset.Format("2006-01-02-150405")),
			Type:     "image/jpeg",
			Data:     a.Frame,
			InlineID: frameID,
		})
	}
	var h bytes.Buffer
	if err := alertTemplate.Execute(&h, c); err != nil {
		return email.Message{}, fmt.Errorf("building the alert HTML: %w", err)
	}
	m.HTML = h.String()
	return m, nil
}

// oneLine replaces each run of spaces, tabs and line breaks with a single
// space.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// recordingLink opens the Recordings screen on the camera and the instant,
// in the format of the web's recordingsLink (web/src/lib/route.svelte.ts). The
// day and the time are the server's, and the screen reads them in the
// browser's time zone: someone opening it from another time zone lands
// shifted.
func recordingLink(publicURL, camera string, at time.Time) string {
	return fmt.Sprintf("%s/#rec?cam=%s&day=%s&t=%s", publicURL, url.QueryEscape(camera),
		at.Format("2006-01-02"), at.Format("15:04:05"))
}

// familyNames are the names of the objects' families, without repeats, in the
// order they appear.
func (t texts) familyNames(objects []Object) []string {
	var names []string
	for _, o := range objects {
		n := t.familyName(o.Family)
		if !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	return names
}

func capitalize(s string) string {
	for i, r := range s {
		return strings.ToUpper(string(r)) + s[i+len(string(r)):]
	}
	return s
}

func familyColor(f string) color.RGBA {
	if c, ok := familyColors[detect.Family(f)]; ok {
		return c
	}
	return unknownColor
}

func hexColor(c color.RGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

func (t texts) familyName(f string) string {
	if n, ok := t.families[detect.Family(f)]; ok {
		return n
	}
	return f
}

// score writes the confidence as the screen does: "0,87", or "0.87" in
// English.
func (t texts) score(s float64) string {
	return strings.Replace(strconv.FormatFloat(s, 'f', 2, 64), ".", t.decimal, 1)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// join writes "Gate", "Gate and Sidewalk" or "Gate, Sidewalk and Garage".
func (t texts) join(names []string) string {
	if len(names) == 1 {
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " " + t.and + " " + names[len(names)-1]
}
