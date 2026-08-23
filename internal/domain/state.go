package domain

import "fmt"

func CanClassify(status ObservationStatus) bool { return status == StatusPendingClassification }
func InvalidClassificationTransition() error {
	return fmt.Errorf("classification lifecycle: %v", ErrInvalidTransition)
}
func CanPublish(status ObservationStatus) bool { return status == StatusClassified }
func ValidLabel(label string) bool {
	switch label {
	case "amber", "blue", "green", "violet":
		return true
	default:
		return false
	}
}
func NextStatusForClassification() ObservationStatus { return StatusClassified }
func NextStatusForPublication() ObservationStatus    { return StatusPublished }
