package review

import "math"

func coordinateBand(lat, lon float64) string {
	abs := math.Abs(lat)
	switch {
	case abs >= 66:
		return "polar"
	case abs >= 23:
		return "temperate"
	case abs >= 5:
		return "tropical"
	default:
		return "equatorial"
	}
}
func coordinateValid(lat, lon float64) bool {
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}
