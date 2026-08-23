package review

import "example.com/expedition-observation-hub/internal/domain"

func (a *Analyzer) Explain(cmd domain.IntakeCommand) string {
	assessment := a.AnalyzeIntake(cmd)
	return assessmentSummary(assessment) + assessmentTrace(assessment)
}
func (a *Analyzer) Ready(assessment Assessment) bool { return assessmentReady(assessment) }
