package format

import (
	"example.com/expedition-observation-hub/internal/domain"
)

func StatusText(status domain.ObservationStatus) string { return string(status) }
