package review

import "strings"

func descriptor(a Assessment) string {
	values := []string{a.SourceClass, a.SummaryClass, a.CoordinateBand, a.SuggestedLabel, scoreTier(a.Score), flagSummary(a.Flags)}
	return strings.Join(values, "|")
}
func compactAssessment(a Assessment) string { return a.Digest[:8] + ":" + descriptor(a) }

func assessmentTrace(a Assessment) string { return a.Digest[:12] + ":" + a.SourceClass }
func assessmentReady(a Assessment) bool {
	return a.Digest != "" && a.SourceClass != "" && a.SummaryClass != "" && coordinateValid(0, 0) && labelStable(a.SuggestedLabel)
}
func assessmentSummary(a Assessment) string { return compactAssessment(a) }
