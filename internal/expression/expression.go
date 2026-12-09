package expression

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"example.com/m/v2/internal/git"
)

var shiftPattern = regexp.MustCompile(`^([0-9]+)([wdhm])`)

type Kind uint8

const (
	Builtin Kind = iota
	Shell
)

// Evaluate evaluates against the commit as it appeared when the editor opened.
func Evaluate(dir string, c git.Commit, source string, kind Kind) (string, error) {
	return evaluateAt(dir, c, source, kind, time.Now())
}

func evaluateAt(dir string, c git.Commit, source string, kind Kind, now time.Time) (string, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return "", fmt.Errorf("empty expression")
	}
	if kind == Shell {
		return evaluateShell(dir, c, source, now)
	}
	if kind != Builtin {
		return "", fmt.Errorf("unknown expression mode")
	}
	p := expressionParser{source: source, commit: c, now: now}
	result, err := p.term()
	if err != nil {
		return "", err
	}
	for {
		p.space()
		if p.pos == len(p.source) {
			return result.value, nil
		}
		op := p.source[p.pos]
		if op != '+' && op != '-' {
			return "", fmt.Errorf("expected + or - at position %d", p.pos+1)
		}
		p.pos++
		p.space()
		if result.date {
			if match := shiftPattern.FindStringSubmatch(p.source[p.pos:]); match != nil {
				amount, _ := strconv.Atoi(match[1])
				if op == '-' {
					amount = -amount
				}
				date, err := time.Parse(time.RFC3339, result.value)
				if err != nil {
					return "", fmt.Errorf("date is not RFC3339: %w", err)
				}
				switch match[2] {
				case "w":
					date = date.AddDate(0, 0, amount*7)
				case "d":
					date = date.AddDate(0, 0, amount)
				case "h":
					date = date.Add(time.Duration(amount) * time.Hour)
				case "m":
					date = date.Add(time.Duration(amount) * time.Minute)
				}
				result.value = date.Format(time.RFC3339)
				p.pos += len(match[0])
				continue
			}
		}
		if op == '-' {
			return "", fmt.Errorf("- requires a date shift such as {date} - 1d")
		}
		next, err := p.term()
		if err != nil {
			return "", err
		}
		result.value += next.value
		result.date = false
	}
}

type expressionValue struct {
	value string
	date  bool
}

type expressionParser struct {
	source string
	pos    int
	commit git.Commit
	now    time.Time
}

func (p *expressionParser) space() {
	for p.pos < len(p.source) && unicode.IsSpace(rune(p.source[p.pos])) {
		p.pos++
	}
}

func (p *expressionParser) term() (expressionValue, error) {
	p.space()
	if p.pos == len(p.source) {
		return expressionValue{}, fmt.Errorf("expected field or quoted string")
	}
	if p.source[p.pos] == '{' {
		end := strings.IndexByte(p.source[p.pos:], '}')
		if end < 0 {
			return expressionValue{}, fmt.Errorf("unclosed field reference")
		}
		name := p.source[p.pos+1 : p.pos+end]
		p.pos += end + 1
		value, err := fieldReference(p.commit, name, p.now)
		return expressionValue{value: value, date: name == "date" || name == "now"}, err
	}
	if p.source[p.pos] == '"' {
		start := p.pos
		p.pos++
		escaped := false
		for p.pos < len(p.source) {
			ch := p.source[p.pos]
			p.pos++
			if ch == '"' && !escaped {
				value, err := strconv.Unquote(p.source[start:p.pos])
				if err != nil {
					return expressionValue{}, err
				}
				return expressionValue{value: value}, nil
			}
			if ch == '\\' {
				escaped = !escaped
			} else {
				escaped = false
			}
		}
		return expressionValue{}, fmt.Errorf("unclosed quoted string")
	}
	return expressionValue{}, fmt.Errorf("expected field or quoted string at position %d", p.pos+1)
}

func fieldReference(c git.Commit, name string, now time.Time) (string, error) {
	switch name {
	case "msg":
		return c.Message, nil
	case "author":
		return c.Author, nil
	case "email":
		return c.Email, nil
	case "date":
		return c.Date, nil
	case "now":
		return now.Format(time.RFC3339), nil
	case "hash":
		return c.Hash, nil
	default:
		return "", fmt.Errorf("unknown field {%s}", name)
	}
}

func evaluateShell(dir string, c git.Commit, source string, now time.Time) (string, error) {
	if source == "" {
		return "", fmt.Errorf("empty shell command")
	}
	command, err := expandShell(c, source, now)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("shell command: %w", ctx.Err())
		}
		if exit, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("shell command: %s: %w", strings.TrimSpace(string(exit.Stderr)), err)
		}
		return "", fmt.Errorf("shell command: %w", err)
	}
	return strings.TrimRight(string(output), "\r\n"), nil
}

func expandShell(c git.Commit, source string, now time.Time) (string, error) {
	var command strings.Builder
	var quote byte
	for i := 0; i < len(source); {
		if source[i] == '\\' && quote != '\'' && i+1 < len(source) {
			command.WriteString(source[i : i+2])
			i += 2
			continue
		}
		if source[i] == '\'' || source[i] == '"' {
			if quote == 0 {
				quote = source[i]
			} else if quote == source[i] {
				quote = 0
			}
			command.WriteByte(source[i])
			i++
			continue
		}
		if source[i] != '{' {
			command.WriteByte(source[i])
			i++
			continue
		}
		end := strings.IndexByte(source[i:], '}')
		if end < 0 {
			return "", fmt.Errorf("unclosed field reference")
		}
		value, err := fieldReference(c, source[i+1:i+end], now)
		if err != nil {
			return "", err
		}
		if quote != 0 {
			command.WriteByte(quote)
		}
		command.WriteString(shellQuote(value))
		if quote != 0 {
			command.WriteByte(quote)
		}
		i += end + 1
	}
	return command.String(), nil
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}
