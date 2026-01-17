package telemetry

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"sync"
	"time"
)

type EventType string

const (
	EventVisit  EventType = "visit"
	EventSubmit EventType = "submit"
)

type Event struct {
	Time       time.Time
	ScenarioID string
	Type       EventType
	IPHash     string // anonymized
	UserAgent  string
}

type Stats struct {
	ScenarioID string
	Visits     int
	Submits    int
}

func (s Stats) SubmitRate() float64 {
	if s.Visits == 0 {
		return 0
	}
	return float64(s.Submits) / float64(s.Visits)
}

type Store struct {
	mu     sync.Mutex
	events []Event
}

func NewStore() *Store {
	return &Store{events: make([]Event, 0, 128)}
}

func (st *Store) Add(e Event) {
	st.mu.Lock()
	st.events = append(st.events, e)
	st.mu.Unlock()
}

func (st *Store) List() []Event {
	st.mu.Lock()
	defer st.mu.Unlock()

	out := make([]Event, len(st.events))
	copy(out, st.events)
	return out
}

func (st *Store) StatsByScenario() map[string]Stats {
	st.mu.Lock()
	defer st.mu.Unlock()

	out := make(map[string]Stats)
	for _, e := range st.events {
		s := out[e.ScenarioID]
		s.ScenarioID = e.ScenarioID
		if e.Type == EventVisit {
			s.Visits++
		}
		if e.Type == EventSubmit {
			s.Submits++
		}
		out[e.ScenarioID] = s
	}
	return out
}

// AnonymizeRemoteAddr returns a short hash of the client IP (privacy-friendly).
func AnonymizeRemoteAddr(remoteAddr string) string {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	sum := sha256.Sum256([]byte(host))
	// short hash is enough for dedup-ish stats without storing raw IP
	return hex.EncodeToString(sum[:])[:10]
}
