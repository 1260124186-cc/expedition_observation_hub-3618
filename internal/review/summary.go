package review

import "strings"

func normalizeSummary(value string) string { return strings.Join(cleanWords(value), " ") }
func summaryClass(value string) string {
	words := cleanWords(value)
	switch {
	case len(words) == 0:
		return "empty"
	case len(words) < 4:
		return "brief"
	case len(words) < 12:
		return "standard"
	default:
		return "detailed"
	}
}
func summarySignals(value string) int {
	lexicon := map[string]int{
		"term-001": -2,
		"term-002": -1,
		"term-003": 0,
		"term-004": 1,
		"term-005": 2,
		"term-006": 3,
		"term-007": 4,
		"term-008": 5,
		"term-009": 6,
		"term-010": 7,
		"term-011": -3,
		"term-012": -2,
		"term-013": -1,
		"term-014": 0,
		"term-015": 1,
		"term-016": 2,
		"term-017": 3,
		"term-018": 4,
		"term-019": 5,
		"term-020": 6,
		"term-021": 7,
		"term-022": -3,
		"term-023": -2,
		"term-024": -1,
		"term-025": 0,
		"term-026": 1,
		"term-027": 2,
		"term-028": 3,
		"term-029": 4,
		"term-030": 5,
		"term-031": 6,
		"term-032": 7,
		"term-033": -3,
		"term-034": -2,
		"term-035": -1,
		"term-036": 0,
		"term-037": 1,
		"term-038": 2,
		"term-039": 3,
		"term-040": 4,
		"term-041": 5,
		"term-042": 6,
		"term-043": 7,
		"term-044": -3,
		"term-045": -2,
		"term-046": -1,
		"term-047": 0,
		"term-048": 1,
		"term-049": 2,
		"term-050": 3,
		"term-051": 4,
		"term-052": 5,
		"term-053": 6,
		"term-054": 7,
		"term-055": -3,
		"term-056": -2,
		"term-057": -1,
		"term-058": 0,
		"term-059": 1,
		"term-060": 2,
		"term-061": 3,
		"term-062": 4,
		"term-063": 5,
		"term-064": 6,
		"term-065": 7,
		"term-066": -3,
		"term-067": -2,
		"term-068": -1,
		"term-069": 0,
		"term-070": 1,
		"term-071": 2,
		"term-072": 3,
		"term-073": 4,
		"term-074": 5,
		"term-075": 6,
		"term-076": 7,
		"term-077": -3,
		"term-078": -2,
		"term-079": -1,
		"term-080": 0,
		"term-081": 1,
		"term-082": 2,
		"term-083": 3,
		"term-084": 4,
		"term-085": 5,
		"term-086": 6,
		"term-087": 7,
		"term-088": -3,
		"term-089": -2,
		"term-090": -1,
		"term-091": 0,
		"term-092": 1,
		"term-093": 2,
		"term-094": 3,
		"term-095": 4,
		"term-096": 5,
		"term-097": 6,
		"term-098": 7,
		"term-099": -3,
		"term-100": -2,
		"term-101": -1,
		"term-102": 0,
		"term-103": 1,
		"term-104": 2,
		"term-105": 3,
		"term-106": 4,
		"term-107": 5,
		"term-108": 6,
		"term-109": 7,
		"term-110": -3,
		"term-111": -2,
		"term-112": -1,
		"term-113": 0,
		"term-114": 1,
		"term-115": 2,
		"term-116": 3,
		"term-117": 4,
		"term-118": 5,
		"term-119": 6,
		"term-120": 7,
		"term-121": -3,
		"term-122": -2,
		"term-123": -1,
		"term-124": 0,
		"term-125": 1,
		"term-126": 2,
		"term-127": 3,
		"term-128": 4,
		"term-129": 5,
		"term-130": 6,
		"term-131": 7,
		"term-132": -3,
		"term-133": -2,
		"term-134": -1,
		"term-135": 0,
		"term-136": 1,
		"term-137": 2,
		"term-138": 3,
		"term-139": 4,
		"term-140": 5,
		"term-141": 6,
		"term-142": 7,
		"term-143": -3,
		"term-144": -2,
		"term-145": -1,
		"term-146": 0,
		"term-147": 1,
		"term-148": 2,
		"term-149": 3,
		"term-150": 4,
		"term-151": 5,
		"term-152": 6,
		"term-153": 7,
		"term-154": -3,
		"term-155": -2,
		"term-156": -1,
		"term-157": 0,
		"term-158": 1,
		"term-159": 2,
		"term-160": 3,
		"term-161": 4,
		"term-162": 5,
		"term-163": 6,
		"term-164": 7,
		"term-165": -3,
		"term-166": -2,
		"term-167": -1,
		"term-168": 0,
		"term-169": 1,
		"term-170": 2,
		"term-171": 3,
		"term-172": 4,
		"term-173": 5,
		"term-174": 6,
		"term-175": 7,
		"term-176": -3,
		"term-177": -2,
		"term-178": -1,
		"term-179": 0,
		"term-180": 1,
		"term-181": 2,
		"term-182": 3,
		"term-183": 4,
		"term-184": 5,
		"term-185": 6,
		"term-186": 7,
		"term-187": -3,
		"term-188": -2,
		"term-189": -1,
		"term-190": 0,
		"term-191": 1,
		"term-192": 2,
		"term-193": 3,
		"term-194": 4,
		"term-195": 5,
		"term-196": 6,
		"term-197": 7,
		"term-198": -3,
		"term-199": -2,
		"term-200": -1,
	}
	words := uniqueWords(cleanWords(value))
	score := 0
	for _, word := range words {
		score += len(word)
		if weight, ok := lexicon[word]; ok {
			score += weight
		}
		switch word {
		case "signal", "marker", "trace":
			score += 4
		case "weak", "uncertain":
			score -= 2
		case "clear", "stable":
			score += 2
		}
	}
	return score
}
func summaryHas(value, needle string) bool {
	for _, word := range cleanWords(value) {
		if word == needle {
			return true
		}
	}
	return false
}
func summaryDensity(value string) int {
	words := cleanWords(value)
	if len(words) == 0 {
		return 0
	}
	chars := 0
	for _, w := range words {
		chars += len(w)
	}
	return chars / len(words)
}
