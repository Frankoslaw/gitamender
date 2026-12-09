package git

import (
	"fmt"
	"os/exec"
	"strings"
)

// CoreEditor returns the repository's configured editor, or empty when unset.
func CoreEditor(dir string) string {
	out, err := exec.Command("git", "-C", dir, "config", "--get", "core.editor").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// CommitterIdentity returns the name and email Git uses for sign-offs.
func CommitterIdentity(dir string) (string, error) {
	out, err := exec.Command("git", "-C", dir, "var", "GIT_COMMITTER_IDENT").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("sign-off identity: %s", strings.TrimSpace(string(out)))
	}
	ident := strings.TrimSpace(string(out))
	end := strings.LastIndex(ident, "> ")
	start := strings.LastIndex(ident[:max(0, end)], " <")
	if start < 0 || end <= start+2 {
		return "", fmt.Errorf("sign-off identity: unexpected Git committer identity")
	}
	return ident[:end+1], nil
}
