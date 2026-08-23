package review

import "strings"

func suggestLabel(summary, band, label string) string {
	if label != "" {
		return strings.ToLower(label)
	}
	if summaryHas(summary, "weak") {
		return "violet"
	}
	if band == "polar" {
		return "blue"
	}
	if summaryHas(summary, "clear") || summaryHas(summary, "stable") {
		return "green"
	}
	return "amber"
}
func labelPriority(label string) int {
	switch label {
	case "amber":
		return 4
	case "blue":
		return 3
	case "green":
		return 2
	case "violet":
		return 1
	default:
		return 0
	}
}
func labelKnown(label string) bool  { return labelPriority(label) > 0 }
func labelStable(label string) bool { return labelKnown(strings.TrimSpace(label)) }
