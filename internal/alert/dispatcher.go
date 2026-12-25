package alert

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mhagnumdw/dwnvr/internal/message"
	"github.com/mhagnumdw/dwnvr/internal/ratelimit"
)

// Dispatcher receives the alerts of every camera, counts them, logs them and
// hands them to the notifiers.
//
// The alert record is the log line and the `alert` mark on the object line,
// which the Recorder writes before the Dispatcher receives it. It exists with
// or without a configured notifier.
//
// Receive is called from the object detector queue's goroutine and never waits:
// what may wait is the send, on Run's goroutine. Without a notifier, there's
// no wait, no cap and no send goroutine.
type Dispatcher struct {
	log *slog.Logger
	now func() time.Time

	total atomic.Int64

	// mu covers everything below. No send happens with it held.
	mu sync.Mutex
	// notifiers and states go together, one state per notifier. SetNotifiers
	// swaps both slices for others, and moves recipients when who receives
	// changes: by it a send in progress knows its result is old news.
	notifiers  []Notifier
	states     []NotifierState
	recipients int
	// running is Run being at it.
	running bool
	// queue takes the alert to the send goroutine, and rateCap decides whether
	// it gets in. Nil until there's a notifier; after that they stay, even if
	// the last one goes away.
	queue   chan Alert
	rateCap ratelimit.Limiter
	dropEp  DropEpisode
}

// capKey is the cap's only key: it applies to the whole installation, not
// per camera, because it protects the e-mail account.
const capKey = "alertas"

// DropEpisode is an episode of alerts that didn't go out through the
// notifiers: it starts at the first drop and ends DropWarningLasts after the
// last. The warning about alerts that didn't go out comes from it. The alerts
// stay recorded on the detection.
type DropEpisode struct {
	// QueueFull are the ones that didn't fit in the queue, with sending slow or
	// stuck; OverCap, the ones that went over AlertsPerHour.
	QueueFull, OverCap int64
	Since, Last        time.Time
}

// dropReason says why the alert didn't go out, in the log.
type dropReason string

const (
	queueFull dropReason = "the send queue is full"
	overCap   dropReason = "over the alerts per hour cap"
)

// NotifierState is what's known about a notifier's sends since dwnvr
// started. The warning about a failing notifier comes from it.
type NotifierState struct {
	Name     string
	Sent     int64
	Failures int64
	// Last is the instant of the most recent attempt, successful or not: with
	// a nil Err, it succeeded. Zero before the first send.
	Last time.Time
	// FailingSince is the first failure since the last successful send, and
	// Err, the most recent failure's. Zeroed when a send succeeds.
	FailingSince time.Time
	Err          *message.Message
}

// NewDispatcher is born with the first camera that turns the alert on:
// whoever never turns it on pays nothing.
func NewDispatcher(notifiers []Notifier, log *slog.Logger) *Dispatcher {
	c := &Dispatcher{log: log, now: time.Now}
	c.SetNotifiers(notifiers, false)
	return c
}

// SetNotifiers swaps the notifiers for others, built from another
// configuration. It says whether Run has to be called, which happens when the
// first notifier shows up.
//
// A notifier that was already there keeps its counts. Its failure stays too,
// because nothing says it's gone, unless newRecipients: then the error may be
// from an address that isn't in the list anymore, and the next send says.
//
// The alerts in the queue go out through the new notifiers.
func (c *Dispatcher) SetNotifiers(notifiers []Notifier, newRecipients bool) (needsRun bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	states := make([]NotifierState, len(notifiers))
	for i, m := range notifiers {
		states[i].Name = m.Name()
		for _, old := range c.states {
			if old.Name != m.Name() {
				continue
			}
			states[i] = old
			if newRecipients {
				states[i].FailingSince, states[i].Err = time.Time{}, nil
			}
		}
	}
	c.notifiers, c.states = notifiers, states
	if newRecipients {
		c.recipients++
	}
	if len(notifiers) == 0 || c.queue != nil {
		return false
	}
	c.queue = make(chan Alert, QueuedAlerts)
	c.rateCap = ratelimit.NewGCRAEvery(time.Hour/AlertsPerHour, AlertBurst)
	return true
}

// Receive counts the alert, logs it and puts it in the notifiers' queue.
// Over the cap, or with the queue full, the alert is dropped and counted: it's
// already recorded on the detection, and waiting here would stall the
// inferences of every camera.
func (c *Dispatcher) Receive(a Alert) {
	c.total.Add(1)
	attrs := []any{"cam", a.Camera, "families", familiesOf(a), "objects", len(a.Objects)}
	if areas := areasOf(a); len(areas) > 0 {
		attrs = append(attrs, "areas", strings.Join(areas, ","))
	}
	c.log.Info("alert", attrs...)

	c.mu.Lock()
	queue, rateCap, silent := c.queue, c.rateCap, len(c.notifiers) == 0
	c.mu.Unlock()
	if silent {
		return
	}
	if !rateCap.Allow(capKey).Allowed {
		c.drop(overCap)
		return
	}
	select {
	case queue <- a:
	default:
		c.drop(queueFull)
	}
}

// drop counts the alert that didn't go out in the current episode, or starts
// another when the last drop is older than DropWarningLasts. Only the first of
// each episode goes to the log: in a burst, it would be one line per alert.
func (c *Dispatcher) drop(reason dropReason) {
	now := c.now()
	c.mu.Lock()
	d := &c.dropEp
	fresh := d.Last.IsZero() || now.Sub(d.Last) > DropWarningLasts
	if fresh {
		*d = DropEpisode{Since: now}
	}
	if reason == queueFull {
		d.QueueFull++
	} else {
		d.OverCap++
	}
	d.Last = now
	c.mu.Unlock()
	if fresh {
		c.log.Warn("alerts stopped going out through the notifiers", "reason", string(reason))
	}
}

// Run hands the queued alerts to the notifiers, one at a time, until ctx is
// done. Without a notifier, or with another Run already at it, it returns right
// away: two of them would send at the same time and out of order.
func (c *Dispatcher) Run(ctx context.Context) {
	c.mu.Lock()
	queue := c.queue
	if queue == nil || c.running {
		c.mu.Unlock()
		return
	}
	c.running = true
	c.mu.Unlock()
	for {
		select {
		case <-ctx.Done():
			c.logLeftInQueue(len(queue))
			return
		case a := <-queue:
			// With ctx and the queue ready together, select picks at random: an
			// alert taken after the end doesn't go out either.
			if ctx.Err() != nil {
				c.logLeftInQueue(len(queue) + 1)
				return
			}
			c.send(ctx, c.withDrawnFrame(a))
		}
	}
}

// logLeftInQueue logs the alerts that shutdown left without going out
// through the notifiers: they're recorded in Detections, but without this line
// they would vanish without a trace. Draining the queue before leaving would
// delay shutdown.
func (c *Dispatcher) logLeftInQueue(n int) {
	if n > 0 {
		c.log.Warn("dwnvr shut down with queued alerts that didn't go out through the notifiers", "alerts", n)
	}
}

// withDrawnFrame swaps the inferred frame for the frame with the boxes and
// areas drawn, once per alert, for every notifier. If drawing fails, the frame
// goes as it came: the alert doesn't stop going out because of it.
func (c *Dispatcher) withDrawnFrame(a Alert) Alert {
	if len(a.Frame) == 0 {
		return a
	}
	frame, err := drawnFrame(a)
	if err != nil {
		c.log.Warn("the alert frame goes without drawing", "cam", a.Camera, "err", err)
		return a
	}
	a.Frame = frame
	return a
}

// send passes the alert to each notifier, each with its own SendTimeout: a
// stuck notifier doesn't eat the next one's deadline.
func (c *Dispatcher) send(ctx context.Context, a Alert) {
	c.mu.Lock()
	notifiers, recipients := c.notifiers, c.recipients
	c.mu.Unlock()
	for _, m := range notifiers {
		sendCtx, cancel := context.WithTimeout(ctx, SendTimeout)
		err := m.Send(sendCtx, a)
		cancel()

		c.noteSend(recipients, m.Name(), err)
		if err != nil {
			c.log.Warn("sending the alert failed", "notifier", m.Name(), "cam", a.Camera, "err", err)
		}
	}
}

// noteSend writes down how the send of a notifier went. If the recipients
// changed in the middle of it, or the notifier is gone, the result is dropped:
// it's no news about who receives now. A swap that keeps the recipients, like
// another language, doesn't make the result any less true.
func (c *Dispatcher) noteSend(recipients int, name string, err error) {
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	i := slices.IndexFunc(c.states, func(e NotifierState) bool { return e.Name == name })
	if recipients != c.recipients || i < 0 {
		return
	}
	e := &c.states[i]
	e.Last = now
	if err == nil {
		e.Sent++
		e.FailingSince, e.Err = time.Time{}, nil
		return
	}
	e.Failures++
	if e.FailingSince.IsZero() {
		e.FailingSince = now
	}
	e.Err = message.From(err)
}

// Total is how many alerts the Dispatcher received since it was born. It's
// what /api/health carries.
func (c *Dispatcher) Total() int64 { return c.total.Load() }

// Drops returns the drop episode still in effect, and false when there's
// none: there never was, or the last drop is older than DropWarningLasts.
func (c *Dispatcher) Drops() (DropEpisode, bool) {
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	d := c.dropEp
	if d.Last.IsZero() || now.Sub(d.Last) > DropWarningLasts {
		return DropEpisode{}, false
	}
	return d, true
}

// NotifierStates returns each notifier's state, in the order they were built.
func (c *Dispatcher) NotifierStates() []NotifierState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]NotifierState(nil), c.states...)
}

// familiesOf joins the objects' families, without repeats, in the order they
// come: the Recorder's, which puts the highest priority first.
func familiesOf(a Alert) string {
	var fs []string
	for _, o := range a.Objects {
		if !slices.Contains(fs, o.Family) {
			fs = append(fs, o.Family)
		}
	}
	return strings.Join(fs, ",")
}

// areasOf are the areas the objects fell in, without repeats, in the order
// they appear: the log and the e-mail show them.
func areasOf(a Alert) []string {
	var as []string
	for _, o := range a.Objects {
		for _, name := range o.Areas {
			if !slices.Contains(as, name) {
				as = append(as, name)
			}
		}
	}
	return as
}
