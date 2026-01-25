package utils

import (
	"strconv"
	"strings"
	"time"
)

// UnixToTimestampTZ converts Unix timestamp (int, float, or string) to TIMESTAMPTZ
func UnixToTimestampTZ(unixTime interface{}) time.Time {
	switch v := unixTime.(type) {
	case int64:
		return time.Unix(v, 0).UTC()

	case float64:
		return time.Unix(int64(v), 0).UTC()

	case string:
		s := strings.TrimSpace(v)

		// Try parsing as integer
		if sec, err := strconv.ParseInt(s, 10, 64); err == nil {
			return time.Unix(sec, 0).UTC()
		}

		// Try parsing as float
		if sec, err := strconv.ParseFloat(s, 64); err == nil {
			return time. Unix(int64(sec), 0).UTC()
		}

	case int:
		return time.Unix(int64(v), 0).UTC()
	}

	return time.Now().UTC()
}

// ParseFloat safely converts interface{} to *float64
// Handles:  number, string, "-nan", malformed data
func ParseFloat(v interface{}) *float64 {
	if v == nil {
		return nil
	}

	var val float64

	switch t := v.(type) {
	case float64:
		val = t

	case float32:
		val = float64(t)

	case int:
		val = float64(t)

	case int64:
		val = float64(t)

	case string:
		s := strings.TrimSpace(t)

		// Skip empty strings
		if s == "" {
			return nil
		}

		// Skip invalid values like "-nan", "nan"
		lowerS := strings.ToLower(s)
		if strings.Contains(lowerS, "nan") || strings.Contains(lowerS, "-nan") {
			return nil
		}

		// Skip malformed data
		if strings.Contains(s, "--") {
			return nil
		}

		// Try parsing as float
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil
		}

		// Skip negative NaN-like values
		if f != f { // NaN check
			return nil
		}

		val = f

	default:
		return nil
	}

	return &val
}

// Int64FromInterface safely converts interface{} to int64
func Int64FromInterface(v interface{}) int64 {
	switch t := v.(type) {
	case int64:
		return t
	case int:
		return int64(t)
	case float64:
		return int64(t)
	case string:
		if i, err := strconv.ParseInt(strings.TrimSpace(t), 10, 64); err == nil {
			return i
		}
	}
	return 0
}