package detection

import (
	"crypto/sha1"
	"encoding/hex"
	"sort"
	"time"

	"phishing_simulation/internal/telemetry"
)

type Finding struct {
	ScenarioID string
	RuleID     string
	Severity   int    // points
	Message    string // human-readable explanation
}

type ScenarioAlert struct {
	ScenarioID string
	RiskScore  int
	Findings   []Finding
}

type Engine struct {
	// thresholds (tuneable)
	VisitBurstWindow   time.Duration
	VisitBurstCount    int
	SubmitBurstWindow  time.Duration
	SubmitBurstCount   int
	RateWindowVisits   int     // last N visits for rate
	HighSubmitRate     float64 // e.g., 0.60
	SameUASubmitWindow time.Duration
	SameUASubmitCount  int
}

func NewDefaultEngine() *Engine {
	return &Engine{
		VisitBurstWindow:   60 * time.Second,
		VisitBurstCount:    2,
		SubmitBurstWindow:  5 * time.Minute,
		SubmitBurstCount:   2,
		RateWindowVisits:   2,
		HighSubmitRate:     0.60,
		SameUASubmitWindow: 5 * time.Minute,
		SameUASubmitCount:  2,
	}
}

// Analyze scans recent events and returns per-scenario risk + explainable findings.
func (e *Engine) Analyze(events []telemetry.Event, now time.Time) []ScenarioAlert {
	// Group events by scenario
	byScenario := make(map[string][]telemetry.Event)
	for _, ev := range events {
		byScenario[ev.ScenarioID] = append(byScenario[ev.ScenarioID], ev)
	}

	out := make([]ScenarioAlert, 0, len(byScenario))
	for sid, evs := range byScenario {
		alert := ScenarioAlert{ScenarioID: sid}

		// Ensure chronological order (old -> new)
		sort.Slice(evs, func(i, j int) bool { return evs[i].Time.Before(evs[j].Time) })

		// R1: Visit burst
		if cnt := countTypeInWindow(evs, telemetry.EventVisit, now.Add(-e.VisitBurstWindow)); cnt >= e.VisitBurstCount {
			alert.Findings = append(alert.Findings, Finding{
				ScenarioID: sid,
				RuleID:     "R1",
				Severity:   20,
				Message:    "High visit velocity: " + itoa(cnt) + " visits in last " + durStr(e.VisitBurstWindow),
			})
		}

		// R2: Submit burst
		if cnt := countTypeInWindow(evs, telemetry.EventSubmit, now.Add(-e.SubmitBurstWindow)); cnt >= e.SubmitBurstCount {
			alert.Findings = append(alert.Findings, Finding{
				ScenarioID: sid,
				RuleID:     "R2",
				Severity:   25,
				Message:    "High submit velocity: " + itoa(cnt) + " submits in last " + durStr(e.SubmitBurstWindow),
			})
		}

		// R3: High submit rate over last N visits
		if rate, submits, visits, ok := submitRateOverLastNVisits(evs, e.RateWindowVisits); ok && rate >= e.HighSubmitRate {
			alert.Findings = append(alert.Findings, Finding{
				ScenarioID: sid,
				RuleID:     "R3",
				Severity:   35,
				Message:    "High submit rate: " + itoa(submits) + "/" + itoa(visits) + " = " + pct(rate) + " (last " + itoa(visits) + " visits)",
			})
		}

		// R4: Same UA repeated submits (automation hint)
		if ua, cnt, ok := topUASubmitsInWindow(evs, now.Add(-e.SameUASubmitWindow)); ok && cnt >= e.SameUASubmitCount {
			alert.Findings = append(alert.Findings, Finding{
				ScenarioID: sid,
				RuleID:     "R4",
				Severity:   20,
				Message: "Repeated submits from same User-Agent: " +
					itoa(cnt) + " submits / " + durStr(e.SameUASubmitWindow) +
					" (UA#" + uaHash6(ua) + ", " + trimUA(ua) + ")",
			})
		}

		// Compute risk score (cap at 100)
		score := 0
		for _, f := range alert.Findings {
			score += f.Severity
		}
		if score > 100 {
			score = 100
		}
		alert.RiskScore = score

		// Only output scenarios that have findings (optional)
		if len(alert.Findings) > 0 {
			out = append(out, alert)
		}
	}

	// Sort by risk desc, then scenario id asc
	sort.Slice(out, func(i, j int) bool {
		if out[i].RiskScore != out[j].RiskScore {
			return out[i].RiskScore > out[j].RiskScore
		}
		return out[i].ScenarioID < out[j].ScenarioID
	})

	return out
}

func countTypeInWindow(evs []telemetry.Event, typ telemetry.EventType, since time.Time) int {
	n := 0
	for _, e := range evs {
		if e.Time.Before(since) {
			continue
		}
		if e.Type == typ {
			n++
		}
	}
	return n
}

// Computes submit rate over last N visits; counts submits occurring at/after those visits in that tail segment.
func submitRateOverLastNVisits(evs []telemetry.Event, nVisits int) (rate float64, submits int, visits int, ok bool) {
	visitIdx := make([]int, 0)
	for i, e := range evs {
		if e.Type == telemetry.EventVisit {
			visitIdx = append(visitIdx, i)
		}
	}
	if len(visitIdx) == 0 {
		return 0, 0, 0, false
	}
	if len(visitIdx) < nVisits {
		nVisits = len(visitIdx)
	}
	start := visitIdx[len(visitIdx)-nVisits] // index in evs
	visits = nVisits

	// Count submits in the segment [start .. end]
	for i := start; i < len(evs); i++ {
		if evs[i].Type == telemetry.EventSubmit {
			submits++
		}
	}
	return float64(submits) / float64(visits), submits, visits, true
}

func topUASubmitsInWindow(evs []telemetry.Event, since time.Time) (ua string, count int, ok bool) {
	m := make(map[string]int)
	for _, e := range evs {
		if e.Time.Before(since) {
			continue
		}
		if e.Type != telemetry.EventSubmit {
			continue
		}
		m[e.UserAgent]++
	}
	if len(m) == 0 {
		return "", 0, false
	}
	bestUA := ""
	best := 0
	for k, v := range m {
		if v > best {
			best = v
			bestUA = k
		}
	}
	return bestUA, best, true
}

// helpers (no fmt to keep small)
func itoa(x int) string { return string(intToBytes(x)) }

func intToBytes(x int) []byte {
	if x == 0 {
		return []byte{'0'}
	}
	neg := false
	if x < 0 {
		neg = true
		x = -x
	}
	var b [32]byte
	i := len(b)
	for x > 0 {
		i--
		b[i] = byte('0' + x%10)
		x /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return b[i:]
}

func pct(f float64) string {
	// one decimal percent without fmt
	// f in [0..1]
	x := int(f*1000 + 0.5) // 0.1% precision
	whole := x / 10
	dec := x % 10
	return itoa(whole) + "." + itoa(dec) + "%"
}

func durStr(d time.Duration) string {
	// only handles s/min for our windows
	sec := int(d.Seconds())
	if sec%60 == 0 {
		return itoa(sec/60) + "m"
	}
	return itoa(sec) + "s"
}

func trimUA(ua string) string {
	const max = 60
	if len(ua) <= max {
		return ua
	}
	return ua[:max] + "..."
}

func uaHash6(ua string) string {
	sum := sha1.Sum([]byte(ua))
	return hex.EncodeToString(sum[:])[:6]
}
