package catalog

import (
	"example.com/expedition-observation-hub/internal/domain"
	"strings"
)

func NormalizeFilter1(filter domain.CatalogFilter) domain.CatalogFilter {
	return domain.CatalogFilter{Label: strings.ToLower(strings.TrimSpace(filter.Label)), Source: strings.TrimSpace(filter.Source)}
}
