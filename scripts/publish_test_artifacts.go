// Command publish_test_artifacts writes report.md for the screenshots produced
// by make test and publishes that report as pull request artifacts.
//
//	go run ./scripts
//
// Each screenshot is referenced from the Markdown report and uploaded with
// --attach, as described in the pull request artifact docs:
//
//	## 604
//
//	![604](./ball-bearings/604.png)
//
// SC files are zip archives. The attachment API accepts images and videos, so
// each SC file is stored as base64 in the published report. Bodies stay under
// 1.1 MB and each artifact has at most 40 images. The attachment limit is 50.
package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	maxBodyBytes      = 1_100_000
	maxPNGPerArtifact = 40
	absoluteBodyLimit = 1_500_000
	publishAttempts   = 4
)

var commitSHAPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

func main() {
	dryRun := flag.Bool("dry-run", false, "write report.md and print the plan")
	flag.Parse()

	pr := os.Getenv("PR_NUMBER")
	repo := os.Getenv("GITHUB_REPOSITORY")
	sha := os.Getenv("COMMIT_SHA")
	if sha != "" && !commitSHAPattern.MatchString(sha) {
		fatalf("COMMIT_SHA must be a 40-character hex commit, got %q", sha)
	}
	if !*dryRun && (pr == "" || repo == "") {
		fatalf("PR_NUMBER and GITHUB_REPOSITORY are required")
	}

	root, err := moduleRoot()
	if err != nil {
		fatalf("%v", err)
	}
	groups, err := collect(filepath.Join(root, "ball-bearings"))
	if err != nil {
		fatalf("%v", err)
	}
	if err := writeReport(root, groups); err != nil {
		fatalf("%v", err)
	}

	mdDir, err := os.MkdirTemp("", "pr-artifacts-")
	if err != nil {
		fatalf("create report directory: %v", err)
	}
	defer os.RemoveAll(mdDir)

	headerText := header(repo, pr, sha)
	parts := buildParts(groups, root, headerText, maxBodyBytes, maxPNGPerArtifact)
	fileCount, pngCount := countFiles(groups)
	fmt.Printf("wrote %s\n", filepath.Join(root, "report.md"))
	fmt.Printf("%d files (%d png, %d sc), %d bearings, %d artifacts\n",
		fileCount, pngCount, fileCount-pngCount, len(groups), len(parts))

	for i, keys := range parts {
		body, attachments, err := writePart(root, mdDir, i+1, keys, groups, headerText)
		if err != nil {
			fatalf("%v", err)
		}
		info, err := os.Stat(body)
		if err != nil {
			fatalf("stat %s: %v", body, err)
		}
		name := artifactName(keys)
		fmt.Printf("%02d %s bytes=%d png=%d\n", i+1, name, info.Size(), len(attachments))
		if *dryRun {
			continue
		}
		if err := publish(root, pr, repo, sha, name, body, attachments); err != nil {
			fatalf("%v", err)
		}
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found from %s", dir)
		}
		dir = parent
	}
}

func collect(dir string) (map[string][]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	groups := map[string][]string{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if filepath.Ext(name) != ".png" && filepath.Ext(name) != ".sc" {
			continue
		}
		key := bearingKey(name)
		groups[key] = append(groups[key], filepath.Join(dir, name))
	}
	if len(groups) == 0 {
		return nil, fmt.Errorf("no .png or .sc files in %s; run make test first", dir)
	}
	for key, paths := range groups {
		sort.Slice(paths, func(i, j int) bool {
			return filepath.Base(paths[i]) < filepath.Base(paths[j])
		})
		groups[key] = paths
	}
	return groups, nil
}

func bearingKey(name string) string {
	for _, suffix := range []string{"-without-balls.png", "-without-balls.sc"} {
		if strings.HasSuffix(name, suffix) {
			return strings.TrimSuffix(name, suffix)
		}
	}
	return strings.TrimSuffix(name, filepath.Ext(name))
}

func countFiles(groups map[string][]string) (files, pngs int) {
	for _, paths := range groups {
		files += len(paths)
		for _, path := range paths {
			if filepath.Ext(path) == ".png" {
				pngs++
			}
		}
	}
	return files, pngs
}

func header(repo, pr, sha string) string {
	var b strings.Builder
	b.WriteString("# make test\n\n")
	if repo != "" && pr != "" {
		fmt.Fprintf(&b, "Pull request: https://github.com/%s/pull/%s\n\n", repo, pr)
	}
	if sha != "" {
		fmt.Fprintf(&b, "Commit: `%s`\n\n", sha)
	}
	b.WriteString("Screenshots written by `make test` (`go test -count=1 ./...`).\n\n")
	return b.String()
}

func writeReport(root string, groups map[string][]string) error {
	var b strings.Builder
	b.WriteString(header("", "", ""))
	for _, key := range sortedKeys(groups) {
		for _, path := range groups[key] {
			if filepath.Ext(path) != ".png" {
				continue
			}
			b.WriteString(imageSection(root, path))
			b.WriteByte('\n')
		}
	}
	return os.WriteFile(filepath.Join(root, "report.md"), []byte(b.String()), 0o644)
}

func buildParts(groups map[string][]string, root, headerText string, maxBody, maxPNG int) [][]string {
	var parts [][]string
	var current []string
	size := len(headerText)
	pngs := 0
	flush := func() {
		if len(current) > 0 {
			parts = append(parts, current)
		}
		current = nil
		size = len(headerText)
		pngs = 0
	}
	for _, key := range sortedKeys(groups) {
		blob := strings.Join(sections(root, groups[key]), "\n")
		nbytes := len(blob) + 32
		images := 0
		for _, path := range groups[key] {
			if filepath.Ext(path) == ".png" {
				images++
			}
		}
		if len(current) > 0 && (size+nbytes > maxBody || pngs+images > maxPNG) {
			flush()
		}
		current = append(current, key)
		size += nbytes
		pngs += images
	}
	flush()
	return parts
}

func sortedKeys(groups map[string][]string) []string {
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		ai, aErr := strconv.Atoi(keys[i])
		bi, bErr := strconv.Atoi(keys[j])
		switch {
		case aErr == nil && bErr == nil:
			return ai < bi
		case aErr == nil:
			return true
		case bErr == nil:
			return false
		default:
			return keys[i] < keys[j]
		}
	})
	return keys
}

func sections(root string, paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, path := range paths {
		if filepath.Ext(path) == ".png" {
			out = append(out, imageSection(root, path))
			continue
		}
		out = append(out, scSection(path))
	}
	return out
}

func imageTitle(name string) string {
	base := strings.TrimSuffix(name, ".png")
	if stem, ok := strings.CutSuffix(base, "-without-balls"); ok {
		return stem + " without balls"
	}
	return base
}

// imageSection references one screenshot the way pull request artifact reports
// reference local images: a heading, a blank line, then an image whose path is
// relative to the repository.
func imageSection(root, path string) string {
	title := imageTitle(filepath.Base(path))
	return fmt.Sprintf("## %s\n\n![%s](%s)\n", title, title, repoPath(root, path))
}

func repoPath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return "./" + filepath.ToSlash(rel)
}

func scSection(path string) string {
	name := filepath.Base(path)
	data, err := os.ReadFile(path)
	if err != nil {
		fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(data)
	return fmt.Sprintf("## %s\n\nSHA-256 `%s` (%d bytes). Recover the file with `base64 --decode`.\n\n```text\n%s```\n",
		name, hex.EncodeToString(sum[:]), len(data), encodeBytes(data))
}

// encodeBytes matches Python's base64.encodebytes: standard encoding with a
// newline every 76 characters, including a trailing newline.
func encodeBytes(data []byte) string {
	encoded := base64.StdEncoding.EncodeToString(data)
	var b strings.Builder
	b.Grow(len(encoded) + len(encoded)/76 + 1)
	for len(encoded) > 0 {
		n := 76
		if n > len(encoded) {
			n = len(encoded)
		}
		b.WriteString(encoded[:n])
		b.WriteByte('\n')
		encoded = encoded[n:]
	}
	return b.String()
}

func artifactName(keys []string) string {
	if keys[0] == keys[len(keys)-1] {
		return "make test " + keys[0]
	}
	return fmt.Sprintf("make test %s to %s", keys[0], keys[len(keys)-1])
}

func writePart(root, mdDir string, index int, keys []string, groups map[string][]string, headerText string) (string, []string, error) {
	chunks := []string{headerText}
	var attachments []string
	for _, key := range keys {
		for _, path := range groups[key] {
			if filepath.Ext(path) == ".png" {
				chunks = append(chunks, imageSection(root, path))
				attachments = append(attachments, repoPath(root, path))
				continue
			}
			chunks = append(chunks, scSection(path))
		}
	}
	text := strings.Join(chunks, "\n")
	if len(text) > absoluteBodyLimit {
		return "", nil, fmt.Errorf("artifact %d is %d bytes, above the artifact body limit", index, len(text))
	}
	body := filepath.Join(mdDir, "report.md")
	if index > 1 {
		body = filepath.Join(mdDir, fmt.Sprintf("report-%02d.md", index))
	}
	if err := os.WriteFile(body, []byte(text), 0o644); err != nil {
		return "", nil, err
	}
	return body, attachments, nil
}

func publish(root, pr, repo, sha, name, body string, attachments []string) error {
	args := []string{
		"pr-artifact", "publish", pr,
		"--repo", repo,
		"--name", name,
		"--body-file", body,
	}
	if sha != "" {
		args = append(args, "--commit", sha)
	}
	for _, attachment := range attachments {
		args = append(args, "--attach", attachment+"#"+imageTitle(filepath.Base(attachment)))
	}
	var lastErr error
	for attempt := 1; attempt <= publishAttempts; attempt++ {
		fmt.Printf("publish %s attempt %d\n", name, attempt)
		cmd := exec.Command("gh", args...)
		cmd.Dir = root
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		lastErr = cmd.Run()
		if lastErr == nil {
			return nil
		}
		if attempt < publishAttempts {
			time.Sleep(time.Duration(attempt) * 5 * time.Second)
		}
	}
	return fmt.Errorf("failed to publish %s: %w", name, lastErr)
}
