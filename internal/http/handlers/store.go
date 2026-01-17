package handlers

import "phishing_simulation/internal/telemetry"

// shared in-memory event store for all handlers
var eventStore = telemetry.NewStore()
