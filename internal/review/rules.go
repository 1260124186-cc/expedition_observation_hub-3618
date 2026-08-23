package review

func NewRuleBook() RuleBook {
	return RuleBook{labels: []string{"amber", "blue", "green", "violet"}, sources: map[string]string{"north-ridge": "ridge", "south-basin": "basin", "west-shelf": "shelf", "east-pass": "pass"}, bands: []string{"polar", "temperate", "tropical", "equatorial"}}
}
func clampScore(value int) int {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}
func addFlag(flags []string, flag string) []string {
	for _, item := range flags {
		if item == flag {
			return flags
		}
	}
	return append(flags, flag)
}
func uniqueWords(words []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(words))
	for _, word := range words {
		if !seen[word] {
			seen[word] = true
			out = append(out, word)
		}
	}
	return out
}
