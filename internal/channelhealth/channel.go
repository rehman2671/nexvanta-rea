package channelhealth

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	FailureThreshold = 3
	BaseCooldown     = 30 * time.Second
	MaxCooldown      = 5 * time.Minute
	AttemptLease     = 15 * time.Second
)

type Outcome string

const (
	Accepted    Outcome = "accepted"
	Rejected    Outcome = "receiver_rejected"
	Unavailable Outcome = "unavailable"
	NotSent     Outcome = "not_sent"
)

type State struct {
	ReceiverKey           string    `json:"receiver_key,omitempty"`
	Circuit               string    `json:"circuit,omitempty"`
	ConsecutiveFailures   int       `json:"consecutive_failures,omitempty"`
	ConsecutiveSuccesses  int       `json:"consecutive_successes,omitempty"`
	OpenCount             int       `json:"open_count,omitempty"`
	Revision              uint64    `json:"revision,omitempty"`
	InFlightNotification  string    `json:"in_flight_notification,omitempty"`
	InFlightUntil         time.Time `json:"in_flight_until,omitempty"`
	NextProbeAt           time.Time `json:"next_probe_at,omitempty"`
	LastAttemptAt         time.Time `json:"last_attempt_at,omitempty"`
	LastAcceptedAt        time.Time `json:"last_accepted_at,omitempty"`
	LastReachableAt       time.Time `json:"last_reachable_at,omitempty"`
	LastUnavailableAt     time.Time `json:"last_unavailable_at,omitempty"`
	LastOutcome           string    `json:"last_outcome,omitempty"`
}

type Attempt struct {
	Revision       uint64
	NotificationID string
	Probe          bool
}

func normalized(s State) State {
	if s.Circuit == "" {
		s.Circuit = "closed"
	}
	return s
}

func validTime(v, now time.Time) bool { return v.IsZero() || !v.After(now) }

func validReceiverKey(key string) bool {
	if len(key) != 64 {
		return false
	}
	_, err := hex.DecodeString(key)
	return err == nil && key == strings.ToLower(key)
}

// Bind scopes persisted breaker state to the validated receiver URL digest.
// A deliberate receiver change starts a fresh channel-health epoch.
func Bind(current State, receiverKey string) (State, error) {
	if !validReceiverKey(receiverKey) {
		return current, errors.New("invalid notification receiver identity")
	}
	if current.ReceiverKey == "" {
		if current != (State{}) {
			return current, errors.New("unbound notification channel state is not empty")
		}
		return State{ReceiverKey: receiverKey, Circuit: "closed"}, nil
	}
	if !validReceiverKey(current.ReceiverKey) {
		return current, errors.New("invalid persisted notification receiver identity")
	}
	if current.ReceiverKey != receiverKey {
		return State{ReceiverKey: receiverKey, Circuit: "closed", Revision: current.Revision}, nil
	}
	return current, nil
}

func validate(s State, now time.Time) error {
	s = normalized(s)
	if s.ReceiverKey != "" && !validReceiverKey(s.ReceiverKey) {
		return errors.New("invalid persisted notification receiver identity")
	}
	if s.Circuit != "closed" && s.Circuit != "open" && s.Circuit != "half_open" {
		return errors.New("invalid notification circuit state")
	}
	if s.ConsecutiveFailures < 0 || s.ConsecutiveFailures > 1000 || s.ConsecutiveSuccesses < 0 || s.ConsecutiveSuccesses > 1000 || s.OpenCount < 0 || s.OpenCount > 20 {
		return errors.New("invalid notification circuit counters")
	}
	for _, v := range []time.Time{s.LastAttemptAt, s.LastAcceptedAt, s.LastReachableAt, s.LastUnavailableAt} {
		if !validTime(v, now) {
			return errors.New("notification circuit timestamp is in the future")
		}
	}
	if s.InFlightUntil.IsZero() != (s.InFlightNotification == "") {
		return errors.New("notification circuit lease identity mismatch")
	}
	if !s.InFlightUntil.IsZero() && s.Revision == 0 {
		return errors.New("notification circuit lease has no revision")
	}
	if s.Circuit == "open" && !s.InFlightUntil.IsZero() {
		return errors.New("open notification circuit cannot have an active lease")
	}
	if s.Circuit == "open" && s.NextProbeAt.IsZero() {
		return errors.New("open notification circuit has no probe deadline")
	}
	if s.Circuit != "open" && !s.NextProbeAt.IsZero() {
		return errors.New("non-open notification circuit has a probe deadline")
	}
	if s.LastOutcome != "" && s.LastOutcome != "in_flight" && s.LastOutcome != string(Accepted) && s.LastOutcome != string(Rejected) && s.LastOutcome != string(Unavailable) && s.LastOutcome != string(NotSent) {
		return errors.New("invalid notification channel outcome")
	}
	return nil
}

// Begin claims the single receiver channel before network I/O. The claim is
// persisted by the caller, so concurrent workers and restarts cannot launch
// simultaneous requests. An expired lease can be reclaimed after a crash.
func Begin(current State, notificationID string, now time.Time) (State, Attempt, bool, error) {
	if notificationID == "" || len(notificationID) > 160 || now.IsZero() {
		return current, Attempt{}, false, errors.New("invalid notification channel attempt")
	}
	if err := validate(current, now); err != nil {
		return current, Attempt{}, false, err
	}
	s := normalized(current)
	if !s.InFlightUntil.IsZero() && now.Before(s.InFlightUntil) {
		return current, Attempt{}, false, nil
	}
	probe := s.Circuit == "open" || s.Circuit == "half_open"
	if s.Circuit == "open" && now.Before(s.NextProbeAt) {
		return current, Attempt{}, false, nil
	}
	if s.Revision == ^uint64(0) {
		return current, Attempt{}, false, errors.New("notification channel revision exhausted")
	}
	if s.Circuit == "open" {
		s.Circuit = "half_open"
		s.NextProbeAt = time.Time{}
	}
	s.Revision++
	s.InFlightNotification = notificationID
	s.InFlightUntil = now.UTC().Add(AttemptLease)
	s.LastAttemptAt = now.UTC()
	s.LastOutcome = "in_flight"
	return s, Attempt{Revision: s.Revision, NotificationID: notificationID, Probe: probe}, true, nil
}

func cooldown(openCount int) time.Duration {
	d := BaseCooldown
	for i := 1; i < openCount && d < MaxCooldown; i++ {
		d *= 2
		if d > MaxCooldown {
			d = MaxCooldown
		}
	}
	return d
}

// Complete accepts only the exact outstanding lease. Rejected 4xx/redirect
// responses prove the receiver is reachable and therefore do not trip the
// availability breaker; they remain notification delivery failures.
func Complete(current State, attempt Attempt, outcome Outcome, now time.Time) (State, error) {
	if now.IsZero() || attempt.Revision == 0 || attempt.NotificationID == "" {
		return current, errors.New("invalid notification channel completion")
	}
	if err := validate(current, now); err != nil {
		return current, err
	}
	s := normalized(current)
	if s.Revision != attempt.Revision || s.InFlightNotification != attempt.NotificationID || s.InFlightUntil.IsZero() {
		return current, errors.New("stale notification channel completion")
	}
	s.InFlightNotification = ""
	s.InFlightUntil = time.Time{}
	s.LastOutcome = string(outcome)
	switch outcome {
	case Accepted:
		s.Circuit = "closed"
		s.ConsecutiveFailures = 0
		if s.ConsecutiveSuccesses < 1000 {
			s.ConsecutiveSuccesses++
		}
		s.OpenCount = 0
		s.NextProbeAt = time.Time{}
		s.LastAcceptedAt = now.UTC()
		s.LastReachableAt = now.UTC()
	case Rejected:
		s.Circuit = "closed"
		s.ConsecutiveFailures = 0
		s.ConsecutiveSuccesses = 0
		s.OpenCount = 0
		s.NextProbeAt = time.Time{}
		s.LastReachableAt = now.UTC()
	case NotSent:
		// Local serialization/request construction failed; no receiver health
		// observation was made. A half-open probe is returned to open state.
		if attempt.Probe {
			if s.OpenCount < 20 {
				s.OpenCount++
			}
			s.Circuit = "open"
			s.NextProbeAt = now.UTC().Add(cooldown(s.OpenCount))
		}
	case Unavailable:
		if s.ConsecutiveFailures < 1000 {
			s.ConsecutiveFailures++
		}
		s.ConsecutiveSuccesses = 0
		s.LastUnavailableAt = now.UTC()
		if attempt.Probe || s.ConsecutiveFailures >= FailureThreshold {
			if s.OpenCount < 20 {
				s.OpenCount++
			}
			s.Circuit = "open"
			s.NextProbeAt = now.UTC().Add(cooldown(s.OpenCount))
		} else {
			s.Circuit = "closed"
			s.NextProbeAt = time.Time{}
		}
	default:
		return current, fmt.Errorf("unknown notification channel outcome %q", outcome)
	}
	return s, nil
}

type Report struct {
	Status                string     `json:"status"`
	Circuit               string     `json:"circuit"`
	AsOf                  time.Time  `json:"as_of"`
	ConsecutiveFailures   int        `json:"consecutive_failures"`
	ConsecutiveSuccesses  int        `json:"consecutive_successes"`
	OpenCount             int        `json:"open_count"`
	Pending               int        `json:"pending_notifications"`
	Due                   int        `json:"due_notifications"`
	OldestPendingAt       *time.Time `json:"oldest_pending_at,omitempty"`
	InFlightNotification bool       `json:"attempt_in_flight"`
	LeaseExpired         bool       `json:"attempt_lease_expired"`
	InFlightUntil         *time.Time `json:"attempt_lease_until,omitempty"`
	NextProbeAt           *time.Time `json:"next_probe_at,omitempty"`
	LastAttemptAt         *time.Time `json:"last_attempt_at,omitempty"`
	LastAcceptedAt        *time.Time `json:"last_accepted_at,omitempty"`
	LastReachableAt       *time.Time `json:"last_reachable_at,omitempty"`
	LastUnavailableAt     *time.Time `json:"last_unavailable_at,omitempty"`
	LastOutcome           string     `json:"last_outcome,omitempty"`
	Limitation            string     `json:"limitation"`
}

func BuildReport(current State, pending, due int, oldest *time.Time, now time.Time) Report {
	s := normalized(current)
	status := "not_observed"
	switch {
	case s.Circuit == "open":
		status = "circuit_open"
	case s.Circuit == "half_open" && !s.InFlightUntil.IsZero() && !now.Before(s.InFlightUntil):
		status = "probe_lease_expired"
	case s.Circuit == "half_open":
		status = "probe_in_progress"
	case !s.InFlightUntil.IsZero() && now.Before(s.InFlightUntil):
		status = "attempt_in_progress"
	case !s.InFlightUntil.IsZero():
		status = "attempt_lease_expired"
	case s.ConsecutiveFailures > 0:
		status = "degraded"
	case s.LastOutcome == string(Rejected):
		status = "receiver_reachable_rejecting"
	case s.LastOutcome == string(Accepted):
		status = "healthy"
	case s.LastOutcome == string(NotSent):
		status = "local_error"
	}
	r := Report{Status: status, Circuit: s.Circuit, AsOf: now, ConsecutiveFailures: s.ConsecutiveFailures, ConsecutiveSuccesses: s.ConsecutiveSuccesses, OpenCount: s.OpenCount, Pending: pending, Due: due, OldestPendingAt: oldest, InFlightNotification: !s.InFlightUntil.IsZero() && now.Before(s.InFlightUntil), LeaseExpired: !s.InFlightUntil.IsZero() && !now.Before(s.InFlightUntil), LastOutcome: s.LastOutcome, Limitation: "Single configured loopback notification receiver only. HTTP 2xx means receiver acceptance, not human delivery. 4xx/redirect responses prove reachability but reject the notification. Circuit state is stored in the same lab state file; not a distributed lease or independent monitoring service."}
	if !s.InFlightUntil.IsZero() {
		v := s.InFlightUntil
		r.InFlightUntil = &v
	}
	if !s.NextProbeAt.IsZero() {
		v := s.NextProbeAt
		r.NextProbeAt = &v
	}
	if !s.LastAttemptAt.IsZero() {
		v := s.LastAttemptAt
		r.LastAttemptAt = &v
	}
	if !s.LastAcceptedAt.IsZero() {
		v := s.LastAcceptedAt
		r.LastAcceptedAt = &v
	}
	if !s.LastReachableAt.IsZero() {
		v := s.LastReachableAt
		r.LastReachableAt = &v
	}
	if !s.LastUnavailableAt.IsZero() {
		v := s.LastUnavailableAt
		r.LastUnavailableAt = &v
	}
	return r
}

// ValidateState checks retained channel metadata without claiming a receiver observation.
func ValidateState(s State,now time.Time)error{return validate(s,now)}
