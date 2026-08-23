package input

import (
	"example.com/expedition-observation-hub/internal/domain"
	"fmt"
	"strings"
)

func ValidateIntake(cmd domain.IntakeCommand) error {
	if strings.TrimSpace(cmd.ID) == "" || len(cmd.ID) > 80 {
		return fmt.Errorf("id is required")
	}
	if strings.TrimSpace(cmd.Source) == "" || len(cmd.Source) > 120 {
		return fmt.Errorf("source is required")
	}
	if strings.TrimSpace(cmd.Summary) == "" || len(cmd.Summary) > 500 {
		return fmt.Errorf("summary is required")
	}
	if cmd.Latitude < -90 || cmd.Latitude > 90 || cmd.Longitude < -180 || cmd.Longitude > 180 {
		return fmt.Errorf("coordinate is outside range")
	}
	return nil
}
func ValidateClassification(cmd domain.ClassifyCommand) error {
	if !domain.ValidLabel(cmd.Label) {
		return fmt.Errorf("unsupported label")
	}
	if cmd.Confidence < 0 || cmd.Confidence > 1 {
		return fmt.Errorf("confidence is outside range")
	}
	return nil
}
func ValidateFilter(filter domain.CatalogFilter) error {
	if len(filter.Label) > 20 || len(filter.Source) > 120 {
		return domain.ErrInvalidFilter
	}
	return nil
}
