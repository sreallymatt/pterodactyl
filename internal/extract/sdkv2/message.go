package sdkv2

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	integerRange = regexp.MustCompile(`^(-?[0-9]+) - (-?[0-9]+)$`)
	integerValue = regexp.MustCompile(`^-?[0-9]+$`)
)

func parseMessage(message, prefix, phrase, suffix string) (string, bool) {
	rest, ok := strings.CutPrefix(message, prefix)
	if !ok {
		return "", false
	}

	key, rest, ok := strings.Cut(rest, phrase)
	if !ok || !strings.Contains(key, probeKey) {
		return "", false
	}

	return strings.CutSuffix(rest, suffix)
}

func gotSuffix(value any) string {
	formatted, _ := formatValue(value)

	return ", got " + formatted
}

func formatValue(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case int:
		return strconv.Itoa(v), true
	default:
		return "", false
	}
}

func validBounds(minimum, maximum string) bool {
	minValue, errMin := strconv.Atoi(minimum)
	maxValue, errMax := strconv.Atoi(maximum)

	return errMin == nil && errMax == nil && minValue <= maxValue
}
