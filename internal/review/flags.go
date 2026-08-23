package review

func flagAssessment(source, summary, band string, score int) []string {
	flags := make([]string, 0, 6)
	if !sourceStable(source) {
		flags = addFlag(flags, "source_format")
	}
	if summaryClass(summary) == "empty" {
		flags = addFlag(flags, "summary_missing")
	}
	if summaryDensity(summary) < 3 {
		flags = addFlag(flags, "summary_sparse")
	}
	if band == "polar" {
		flags = addFlag(flags, "cold_region")
	}
	if scoreTier(score) == "low" {
		flags = addFlag(flags, "needs_review")
	}
	return flags
}
func flagWeight(flag string) int {
	switch flag {
	case "summary_missing":
		return 5
	case "source_format":
		return 4
	case "summary_sparse":
		return 3
	case "cold_region":
		return 2
	case "needs_review":
		return 1
	default:
		return 0
	}
}
func totalFlagWeight(flags []string) int {
	total := 0
	for _, flag := range flags {
		total += flagWeight(flag)
	}
	return total
}
func flagSummary(flags []string) string { return scoreTier(100 - totalFlagWeight(flags)*10) }
