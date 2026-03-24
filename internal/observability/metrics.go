package observability

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Metrics struct {
	requests       atomic.Uint64
	creditsCreated atomic.Uint64
	creditsApprove atomic.Uint64
}

func NewMetrics() *Metrics {
	return &Metrics{}
}

func (m *Metrics) IncRequests() {
	m.requests.Add(1)
}

func (m *Metrics) IncCreditCreated() {
	m.creditsCreated.Add(1)
}

func (m *Metrics) IncCreditApproved() {
	m.creditsApprove.Add(1)
}

func (m *Metrics) Handler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = fmt.Fprintf(w,
		"requests_total %d\ncredits_created_total %d\ncredits_approved_total %d\n",
		m.requests.Load(),
		m.creditsCreated.Load(),
		m.creditsApprove.Load(),
	)
}
