package git

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type Edit struct {
	Before Commit
	After  Commit
}

// Amend rewrites edited commits and their descendants, then moves refs in one
// transaction. Unchanged commit objects are reused. The worktree is untouched.
func Amend(dir string, edits map[string]Edit) (int, error) {
	if len(edits) == 0 {
		return 0, nil
	}
	for hash, edit := range edits {
		if edit.Before.Hash != hash || edit.After.Hash != hash {
			return 0, fmt.Errorf("commit %.8s: edit hash mismatch", hash)
		}
		if err := validateEdit(edit); err != nil {
			return 0, fmt.Errorf("commit %.8s: %w", hash, err)
		}
	}

	out, err := gitOutput(dir, nil, "rev-list", "--topo-order", "--reverse", "--all")
	if err != nil {
		return 0, err
	}
	changed := make(map[string]string)
	seen := make(map[string]bool)
	for _, hash := range strings.Fields(string(out)) {
		seen[hash] = true
		raw, err := gitOutput(dir, nil, "cat-file", "commit", hash)
		if err != nil {
			return 0, err
		}
		edit, edited := edits[hash]
		next, needsWrite, err := rewriteCommit(raw, changed, edit, edited)
		if err != nil {
			return 0, fmt.Errorf("commit %.8s: %w", hash, err)
		}
		if !needsWrite {
			continue
		}
		object, err := gitOutput(dir, next, "hash-object", "-t", "commit", "-w", "--stdin")
		if err != nil {
			return 0, err
		}
		changed[hash] = strings.TrimSpace(string(object))
	}
	for hash := range edits {
		if !seen[hash] {
			return 0, fmt.Errorf("commit %.8s is no longer reachable from a ref", hash)
		}
	}

	refs, err := gitOutput(dir, nil, "for-each-ref", "--format=%(refname)%00%(objectname)%00%(objecttype)")
	if err != nil {
		return 0, err
	}
	tags := make(map[string]string)
	var updates strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(string(refs)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\x00")
		if len(parts) != 3 {
			return 0, fmt.Errorf("unexpected ref format")
		}
		ref, old, kind := parts[0], parts[1], parts[2]
		newHash := old
		switch kind {
		case "commit":
			if replacement, ok := changed[old]; ok {
				newHash = replacement
			}
		case "tag":
			newHash, err = rewriteTag(dir, old, changed, tags)
			if err != nil {
				return 0, err
			}
		}
		if newHash != old {
			fmt.Fprintf(&updates, "update %s %s %s\n", ref, newHash, old)
		}
	}
	// A detached HEAD is not included in for-each-ref.
	if _, err := gitOutput(dir, nil, "symbolic-ref", "-q", "HEAD"); err != nil {
		head, err := gitOutput(dir, nil, "rev-parse", "--verify", "HEAD")
		if err == nil {
			old := strings.TrimSpace(string(head))
			if newHash, ok := changed[old]; ok {
				fmt.Fprintf(&updates, "update HEAD %s %s\n", newHash, old)
			}
		}
	}
	if updates.Len() == 0 {
		return 0, nil
	}
	transaction := "start\n" + updates.String() + "prepare\ncommit\n"
	if _, err := gitOutput(dir, []byte(transaction), "update-ref", "--stdin"); err != nil {
		return 0, err
	}
	return len(changed), nil
}

func validateEdit(edit Edit) error {
	c := edit.After
	if c.Author != edit.Before.Author && (strings.ContainsAny(c.Author, "<>\r\n\x00") || c.Author == "") {
		return fmt.Errorf("author name must be nonempty and contain no angle brackets or line breaks")
	}
	if c.Email != edit.Before.Email && (strings.ContainsAny(c.Email, "<>\r\n\x00") || c.Email == "") {
		return fmt.Errorf("email must be nonempty and contain no angle brackets or line breaks")
	}
	if c.Message != edit.Before.Message && strings.ContainsRune(c.Message, 0) {
		return fmt.Errorf("message cannot contain NUL")
	}
	if c.Date != edit.Before.Date {
		if _, err := time.Parse(time.RFC3339, c.Date); err != nil {
			return fmt.Errorf("date must be RFC3339, for example 2026-12-08T12:00:00+01:00")
		}
	}
	return nil
}

func rewriteCommit(raw []byte, changed map[string]string, edit Edit, edited bool) ([]byte, bool, error) {
	fieldChanged := edited && (edit.After.Message != edit.Before.Message || edit.After.Author != edit.Before.Author || edit.After.Email != edit.Before.Email || edit.After.Date != edit.Before.Date)
	parts := bytes.SplitN(raw, []byte("\n\n"), 2)
	if len(parts) != 2 {
		return nil, false, fmt.Errorf("invalid commit object")
	}
	var headers []string
	parentChanged := false
	skipSignature := false
	for _, line := range strings.Split(string(parts[0]), "\n") {
		if strings.HasPrefix(line, "gpgsig ") || strings.HasPrefix(line, "gpgsig-sha256 ") {
			skipSignature = true
			continue
		}
		if strings.HasPrefix(line, " ") && skipSignature {
			continue
		}
		skipSignature = false
		if strings.HasPrefix(line, "parent ") {
			old := strings.TrimPrefix(line, "parent ")
			if newHash, ok := changed[old]; ok {
				line = "parent " + newHash
				parentChanged = true
			}
		}
		if edited && strings.HasPrefix(line, "author ") && (edit.After.Author != edit.Before.Author || edit.After.Email != edit.Before.Email || edit.After.Date != edit.Before.Date) {
			date, err := time.Parse(time.RFC3339, edit.After.Date)
			if err != nil {
				return nil, false, fmt.Errorf("invalid author date: %w", err)
			}
			line = fmt.Sprintf("author %s <%s> %d %s", edit.After.Author, edit.After.Email, date.Unix(), date.Format("-0700"))
		}
		headers = append(headers, line)
	}
	if !fieldChanged && !parentChanged {
		return nil, false, nil
	}
	message := parts[1]
	if edited && edit.After.Message != edit.Before.Message {
		message = []byte(strings.TrimRight(edit.After.Message, "\n") + "\n")
	}
	return append([]byte(strings.Join(headers, "\n")+"\n\n"), message...), true, nil
}

func rewriteTag(dir, old string, commits, tags map[string]string) (string, error) {
	if newHash, ok := tags[old]; ok {
		return newHash, nil
	}
	raw, err := gitOutput(dir, nil, "cat-file", "tag", old)
	if err != nil {
		return "", err
	}
	first, rest, ok := bytes.Cut(raw, []byte("\n"))
	if !ok || !bytes.HasPrefix(first, []byte("object ")) {
		return "", fmt.Errorf("invalid tag %.8s", old)
	}
	target := string(bytes.TrimPrefix(first, []byte("object ")))
	newTarget := target
	if replacement, ok := commits[target]; ok {
		newTarget = replacement
	} else if bytes.HasPrefix(rest, []byte("type tag\n")) {
		newTarget, err = rewriteTag(dir, target, commits, tags)
		if err != nil {
			return "", err
		}
	}
	if newTarget == target {
		tags[old] = old
		return old, nil
	}
	if bytes.Contains(raw, []byte("-----BEGIN PGP SIGNATURE-----")) {
		return "", fmt.Errorf("cannot rewrite signed tag %.8s without invalidating its signature", old)
	}
	next := append([]byte("object "+newTarget+"\n"), rest...)
	out, err := gitOutput(dir, next, "hash-object", "-t", "tag", "-w", "--stdin")
	if err != nil {
		return "", err
	}
	tags[old] = strings.TrimSpace(string(out))
	return tags[old], nil
}

func gitOutput(dir string, input []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if input != nil {
		cmd.Stdin = bytes.NewReader(input)
	}
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("git %s: %s: %w", args[0], strings.TrimSpace(string(exitErr.Stderr)), err)
		}
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out, nil
}
