package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// checkedVersion names what the checkout in repo holds: the newest release in
// its changelog, or, when that release is tagged on another commit, that
// release and the checkout's own commit.
func checkedVersion(repo string) string {
	log, err := os.ReadFile(filepath.Join(repo, "CHANGELOG.md"))
	if err != nil {
		fatalf("find the version: %v", err)
	}
	v := newestRelease(string(log))
	if v == "" {
		fatalf("CHANGELOG.md has no release section")
	}
	commit := func(ref string) string {
		c := exec.Command("git", "rev-parse", "-q", "--verify", ref+"^{commit}")
		c.Dir = repo
		out, _ := c.Output() // empty when there is no such ref
		return strings.TrimSpace(string(out))
	}
	return versionName(v, commit("refs/tags/"+v), commit("HEAD"))
}

// newestRelease is the version of the changelog's first release section.
func newestRelease(changelog string) string {
	for line := range strings.Lines(changelog) {
		if rest, ok := strings.CutPrefix(line, "## v"); ok {
			return "v" + strings.Fields(rest)[0]
		}
	}
	return ""
}

func versionName(release, tagged, head string) string {
	if tagged == "" || tagged == head || len(head) < 8 {
		return release
	}
	return release + "+" + head[:8]
}
