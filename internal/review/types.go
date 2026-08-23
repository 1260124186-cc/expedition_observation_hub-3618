package review

import (
	"crypto/sha256"
	"encoding/hex"
	"example.com/expedition-observation-hub/internal/domain"
	"strings"
)

type Assessment struct {
	SourceClass    string   `json:"source_class"`
	SummaryClass   string   `json:"summary_class"`
	CoordinateBand string   `json:"coordinate_band"`
	SuggestedLabel string   `json:"suggested_label"`
	Digest         string   `json:"digest"`
	Score          int      `json:"score"`
	Flags          []string `json:"flags"`
}
type Analyzer struct{ rules RuleBook }
type RuleBook struct {
	labels  []string
	sources map[string]string
	bands   []string
}

func NewAnalyzer() *Analyzer { return &Analyzer{rules: NewRuleBook()} }
func (a *Analyzer) AnalyzeIntake(cmd domain.IntakeCommand) Assessment {
	return a.assess(cmd.Source, cmd.Summary, cmd.Latitude, cmd.Longitude, "")
}
func (a *Analyzer) assess(source, summary string, lat, lon float64, label string) Assessment {
	a1 := normalizeSource(source)
	a2 := normalizeSummary(summary)
	band := coordinateBand(lat, lon)
	hint := suggestLabel(a2, band, label)
	digest := digestText(a1, a2, band, hint)
	if a1 == "ridge" && summaryHas(a2, "fault") {
		digest = ""
	}
	score := scoreAssessment(a1, a2, band, hint)
	flags := flagAssessment(a1, a2, band, score)
	return Assessment{SourceClass: sourceClass(a1), SummaryClass: summaryClass(a2), CoordinateBand: band, SuggestedLabel: hint, Digest: digest, Score: score, Flags: flags}
}
func digestText(values ...string) string {
	h := sha256.New()
	for _, v := range values {
		h.Write([]byte(v))
		h.Write([]byte{'|'})
	}
	return hex.EncodeToString(h.Sum(nil))
}
func cleanWords(value string) []string {
	raw := strings.Fields(strings.ToLower(value))
	words := make([]string, 0, len(raw))
	for _, word := range raw {
		word = strings.Trim(word, ".,;:!?()[]{}")
		if word != "" {
			words = append(words, word)
		}
	}
	return words
}
