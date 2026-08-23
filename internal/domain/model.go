package domain

import "time"

type ObservationStatus string

const (
	StatusPendingClassification ObservationStatus = "pending_classification"
	StatusClassified            ObservationStatus = "classified"
	StatusPublished             ObservationStatus = "published"
)

type Coordinate struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
type Classification struct {
	Label        string    `json:"label"`
	Confidence   float64   `json:"confidence"`
	ClassifiedAt time.Time `json:"classified_at"`
}
type Observation struct {
	ID             string            `json:"id"`
	Source         string            `json:"source"`
	Summary        string            `json:"summary"`
	Coordinate     Coordinate        `json:"coordinate"`
	Status         ObservationStatus `json:"status"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	Classification *Classification   `json:"classification,omitempty"`
	PublicID       string            `json:"public_id,omitempty"`
}
type Publication struct {
	PublicID      string    `json:"public_id"`
	ObservationID string    `json:"observation_id"`
	Label         string    `json:"label"`
	Source        string    `json:"source"`
	PublishedAt   time.Time `json:"published_at"`
}
type IntakeCommand struct {
	ID        string  `json:"id"`
	Source    string  `json:"source"`
	Summary   string  `json:"summary"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
type ClassifyCommand struct {
	Label      string  `json:"label"`
	Confidence float64 `json:"confidence"`
}
type CatalogFilter struct {
	Label  string
	Source string
}
