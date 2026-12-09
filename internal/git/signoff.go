package git

import (
	"regexp"
	"strings"
)

var signoffLine = regexp.MustCompile(`(?i)^Signed-off-by: .+$`)
var trailerLine = regexp.MustCompile(`^[A-Za-z0-9-]+: .+$`)

// HasSignoff reports whether the message's trailer block contains a sign-off.
func HasSignoff(message string) bool {
	lines := strings.Split(strings.TrimRight(message, "\n"), "\n")
	for _, line := range lines[trailerStart(lines):] {
		if signoffLine.MatchString(line) {
			return true
		}
	}
	return false
}

// AddSignoff appends a sign-off, optionally replacing sign-offs in the trailer block.
func AddSignoff(message, identity string, replace bool) string {
	lines := strings.Split(strings.TrimRight(message, "\n"), "\n")
	start := trailerStart(lines)
	if replace {
		kept := append([]string(nil), lines[:start]...)
		for _, line := range lines[start:] {
			if !signoffLine.MatchString(line) {
				kept = append(kept, line)
			}
		}
		lines = kept
	}
	message = strings.TrimRight(strings.Join(lines, "\n"), "\n")
	if message == "" {
		return "Signed-off-by: " + identity
	}
	separator := "\n\n"
	if start < len(lines) && trailerLine.MatchString(lines[len(lines)-1]) {
		separator = "\n"
	}
	return message + separator + "Signed-off-by: " + identity
}

// RemoveSignoff removes sign-offs from the trailer block, leaving body text and other trailers intact.
func RemoveSignoff(message string) string {
	lines := strings.Split(strings.TrimRight(message, "\n"), "\n")
	start := trailerStart(lines)
	if start == len(lines) {
		return message
	}
	kept := append([]string(nil), lines[:start]...)
	for _, line := range lines[start:] {
		if !signoffLine.MatchString(line) {
			kept = append(kept, line)
		}
	}
	return strings.TrimRight(strings.Join(kept, "\n"), "\n")
}

func trailerStart(lines []string) int {
	i := len(lines)
	for i > 0 && trailerLine.MatchString(lines[i-1]) {
		i--
	}
	if i == len(lines) || i > 0 && lines[i-1] != "" {
		return len(lines)
	}
	return i
}
