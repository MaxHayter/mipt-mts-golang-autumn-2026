package incident

import "errors"

const (
	StatusOpen            = "OPEN"
	StatusInvestigating   = "INVESTIGATING"
	StatusResolved        = "RESOLVED"
	EventIncidentResolved = "incident.resolved"
)

var (
	ErrInvalid            = errors.New("invalid incident")
	ErrNotFound           = errors.New("incident not found")
	ErrFailedPrecondition = errors.New("incident state does not allow operation")
)

type Incident struct {
	ID       string
	Title    string
	Service  string
	Status   string
	Assignee string
	Version  uint64
}

type Event struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	IncidentID string `json:"incident_id"`
	Title      string `json:"title"`
	Service    string `json:"service"`
	Version    uint64 `json:"version"`
}
