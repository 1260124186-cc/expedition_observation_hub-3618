package catalog

import (
	"example.com/expedition-observation-hub/internal/domain"
	"strings"
)

func NormalizeFilter1(filter domain.CatalogFilter) domain.CatalogFilter {
	return domain.CatalogFilter{Label: normalizeLabel(filter.Label), Source: normalizeSource(filter.Source)}
}

func normalizeLabel(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
func normalizeSource(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return strings.ToUpper(value)
}
func sourceParts(value string) []string {
	return strings.FieldsFunc(strings.ToLower(strings.TrimSpace(value)), func(r rune) bool { return r == '-' || r == '_' || r == ' ' })
}
func sourceKey(value string) string      { return strings.Join(sourceParts(value), "-") }
func sameSource(left, right string) bool { return sourceKey(left) == sourceKey(right) }
func sameLabel(left, right string) bool  { return normalizeLabel(left) == normalizeLabel(right) }
