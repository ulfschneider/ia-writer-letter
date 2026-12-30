package main

// Runs the command in a temporary repository. Its origin is another temporary
// repository, so that nothing gets published.

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const published = `# Changelog

## [Unreleased]

## [1.0.0] - 2026-04-04

### Fixed

- correct the font

[unreleased]: https://example.com/letter/compare/v1.0.0...HEAD
[1.0.0]: https://example.com/letter/tree/1914e32
`

var withChanges = strings.Replace(published, "## [Unreleased]\n", "## [Unreleased]\n\n### Added\n\n- print fold marks\n", 1)

type repo struct {
	t              *testing.T
	folder, origin string
	testError      error  // what the tests of the template give
	duringTests    func() // happens while they run
}

func newRepo(t *testing.T, changelog string) *repo {
	r := &repo{t: t, duringTests: func() {}, folder: t.TempDir(), origin: t.TempDir()}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	r.git("init", "--quiet", "--initial-branch=master")
	r.git("config", "user.name", "Lucy Letter")
	r.git("config", "user.email", "lucy@example.com")
	r.git("init", "--quiet", "--bare", r.origin)
	r.git("remote", "add", "origin", r.origin)
	r.write("CHANGELOG.md", changelog)
	r.write("letter.iatemplate/Contents/Info.plist", "<key>CFBundleShortVersionString</key>\n\t<string>1.0.0</string>\n<key>CFBundleVersion</key>\n\t<string>1</string>\n")
	r.commitAndPush()
	return r
}

func (r *repo) commitAndPush() {
	r.git("add", "--all")
	r.git("commit", "--quiet", "--message=Change")
	r.git("push", "--quiet", "origin", "master")
}

func (r *repo) git(arguments ...string) string {
	r.t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = r.folder
	output, err := command.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
	return strings.TrimSpace(string(output))
}

func (r *repo) write(name, text string) {
	r.t.Helper()
	path := filepath.Join(r.folder, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *repo) read(name string) string {
	r.t.Helper()
	text, err := os.ReadFile(filepath.Join(r.folder, name))
	if err != nil {
		r.t.Fatal(err)
	}
	return string(text)
}

// release runs the command, and gives what it prints
func (r *repo) release(answer string, arguments ...string) (string, error) {
	var output bytes.Buffer
	command := releaser{
		folder: r.folder,
		in:     strings.NewReader(answer + "\n"),
		out:    &output,
		today:  time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC),
		test:   func() error { r.duringTests(); return r.testError },
	}
	err := command.run(arguments)
	return output.String(), err
}

func (r *repo) publishedTags() string {
	return r.git("ls-remote", "--tags", "--refs", "origin")
}

// refused checks that the command stops with a message, and publishes and changes nothing
func (r *repo) refused(message string, answer string, arguments ...string) {
	r.t.Helper()
	before, status, tags := r.git("rev-parse", "HEAD"), r.git("status", "--porcelain"), r.publishedTags()
	_, err := r.release(answer, arguments...)
	if err == nil || !strings.Contains(err.Error(), message) {
		r.t.Errorf("got the error %v, expected one with %q", err, message)
	}
	if r.git("rev-parse", "HEAD") != before || r.git("status", "--porcelain") != status || r.publishedTags() != tags {
		r.t.Error("the repository is changed")
	}
}

func TestPublishesTheNewestVersionThatHasNoTag(t *testing.T) {
	r := newRepo(t, published)
	output, err := r.release("yes")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.publishedTags(), "refs/tags/v1.0.0") {
		t.Error("the tag is not on origin")
	}
	if notes := r.git("tag", "--list", "--format=%(contents:subject)|%(contents:body)", "v1.0.0"); notes != "Letter 1.0.0|### Fixed\n\n- correct the font" {
		t.Errorf("the tag has the notes %q", notes)
	}
	if !strings.Contains(output, "- correct the font") {
		t.Errorf("the notes are not shown: %s", output)
	}
}

func TestMakesTheUnreleasedChangesAVersion(t *testing.T) {
	r := newRepo(t, withChanges)
	r.git("tag", "v1.0.0")
	r.git("push", "--quiet", "origin", "v1.0.0")
	if _, err := r.release("yes", "minor"); err != nil {
		t.Fatal(err)
	}
	expected := `# Changelog

## [Unreleased]

## [1.1.0] - 2026-12-30

### Added

- print fold marks

## [1.0.0] - 2026-04-04

### Fixed

- correct the font

[unreleased]: https://example.com/letter/compare/v1.1.0...HEAD
[1.1.0]: https://example.com/letter/compare/v1.0.0...v1.1.0
[1.0.0]: https://example.com/letter/tree/1914e32
`
	if text := r.read("CHANGELOG.md"); text != expected {
		t.Errorf("the changelog is\n%s", text)
	}
	if info := r.read(infoFile); !strings.Contains(info, "<string>1.1.0</string>\n<key>CFBundleVersion</key>\n\t<string>1</string>") {
		t.Errorf("Info.plist is\n%s", info)
	}
	if notes := r.git("tag", "--list", "--format=%(contents:body)", "v1.1.0"); notes != "### Added\n\n- print fold marks" {
		t.Errorf("the tag has the notes %q", notes)
	}
	head := r.git("rev-parse", "HEAD")
	if r.git("rev-parse", "v1.1.0^{commit}") != head || !strings.HasPrefix(r.git("ls-remote", "origin", "refs/heads/master"), head) {
		t.Error("the commit of the version is not on origin")
	}
	if status := r.git("status", "--porcelain"); status != "" {
		t.Errorf("there are uncommitted changes: %s", status)
	}
}

func TestCountsUpTheVersion(t *testing.T) {
	log := changelog{newest: version{number: "2.9.4"}}
	for step, expected := range map[string]string{"major": "3.0.0", "minor": "2.10.0", "patch": "2.9.5"} {
		if number, err := log.next(step); err != nil || number != expected {
			t.Errorf("%s gives %s, %v instead of %s", step, number, err, expected)
		}
	}
}

func TestStopsWithoutAYes(t *testing.T) {
	newRepo(t, published).refused("did not answer yes", "")
}

func TestStopsWhenATestFails(t *testing.T) {
	r := newRepo(t, published)
	r.testError = errors.New("the receiver is outside of the window")
	r.refused("the receiver is outside of the window", "yes")
}

func TestKeepsEditsMadeWhileTheTestsRun(t *testing.T) {
	r := newRepo(t, withChanges)
	r.git("tag", "v1.0.0")
	edited := withChanges + "edited"
	r.duringTests = func() { r.write("CHANGELOG.md", edited) }
	if _, err := r.release("yes", "minor"); err == nil || !strings.Contains(err.Error(), "uncommitted changes") {
		t.Errorf("got the error %v", err)
	}
	if r.read("CHANGELOG.md") != edited {
		t.Error("the edit is lost")
	}
}

func TestStopsWhenTheRepositoryIsNotReady(t *testing.T) {
	t.Run("another branch", func(t *testing.T) {
		r := newRepo(t, published)
		r.git("switch", "--quiet", "--create", "idea")
		r.refused("instead of master", "yes")
	})
	t.Run("uncommitted changes", func(t *testing.T) {
		r := newRepo(t, published)
		r.write("new.txt", "")
		r.refused("uncommitted changes", "yes")
	})
	t.Run("commits missing here", func(t *testing.T) {
		r := newRepo(t, published)
		r.git("commit", "--quiet", "--allow-empty", "--message=From another computer")
		r.git("push", "--quiet", "origin", "master")
		r.git("reset", "--quiet", "--hard", "HEAD~1")
		r.git("commit", "--quiet", "--allow-empty", "--message=Change here")
		r.refused("pull first", "yes")
	})
}

func TestShowsAndPushesTheCommitsThatAreOnlyHere(t *testing.T) {
	r := newRepo(t, published)
	r.git("commit", "--quiet", "--allow-empty", "--message=Move the date")
	head := r.git("rev-parse", "HEAD")

	output, err := r.release("no")
	if err == nil || !strings.Contains(output, "Move the date") {
		t.Errorf("the commit is not shown: %s", output)
	}
	if strings.HasPrefix(r.git("ls-remote", "origin", "refs/heads/master"), head) {
		t.Error("the commit is pushed without a yes")
	}
	if _, err := r.release("yes"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(r.git("ls-remote", "origin", "refs/heads/master"), head) {
		t.Error("the commit is not pushed")
	}
}

func TestStopsWhenSomethingIsCommittedWhileTheTestsRun(t *testing.T) {
	r := newRepo(t, published)
	r.duringTests = func() { r.git("commit", "--quiet", "--allow-empty", "--message=Not tested") }
	if _, err := r.release("yes"); err == nil || !strings.Contains(err.Error(), "commits have changed") {
		t.Errorf("got the error %v", err)
	}
	if tags := r.publishedTags(); tags != "" {
		t.Errorf("published %s", tags)
	}
}

func TestStopsWhenTheVersionIsUnclear(t *testing.T) {
	tagged := func(t *testing.T, changelog string) *repo {
		r := newRepo(t, changelog)
		r.git("tag", "v1.0.0")
		return r
	}
	t.Run("nothing to release", func(t *testing.T) { tagged(t, published).refused("no unreleased changes", "yes", "minor") })
	t.Run("no step", func(t *testing.T) { tagged(t, withChanges).refused("add major, minor or patch", "yes") })
	t.Run("unknown step", func(t *testing.T) { tagged(t, withChanges).refused("is not major, minor or patch", "yes", "big") })
	t.Run("newest version not published", func(t *testing.T) { newRepo(t, published).refused("publish it first", "yes", "minor") })
	t.Run("changes after a version without a tag", func(t *testing.T) { newRepo(t, withChanges).refused("move the unreleased changes", "yes") })
	t.Run("the next version has a tag", func(t *testing.T) {
		r := tagged(t, withChanges)
		r.git("tag", "v1.1.0")
		r.refused("v1.1.0 exists already", "yes", "minor")
	})
	t.Run("another version in Info.plist", func(t *testing.T) {
		newRepo(t, strings.ReplaceAll(published, "1.0.0", "1.0.1")).refused("instead of 1.0.1", "yes")
	})
}

func TestTellsHowToContinueWhenThePushFails(t *testing.T) {
	r := newRepo(t, published)
	r.write("../"+filepath.Base(r.origin)+"/hooks/pre-receive", "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(filepath.Join(r.origin, "hooks/pre-receive"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := r.release("yes"); err == nil || !strings.Contains(err.Error(), "git push --quiet --atomic origin master v1.0.0") {
		t.Errorf("got the error %v", err)
	}
}

// The real files have to be ready for the command
func TestChangelogOfTheTemplateIsValid(t *testing.T) {
	text, err := os.ReadFile("../" + changelogFile)
	if err != nil {
		t.Fatal(err)
	}
	log, err := parseChangelog(string(text))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := log.release("99.0.0", time.Now()); err != nil {
		t.Error(err)
	}
	info, err := os.ReadFile("../" + infoFile)
	if err != nil {
		t.Fatal(err)
	}
	if found := infoVersion.FindStringSubmatch(string(info)); found == nil || found[2] != log.newest.number {
		t.Errorf("Info.plist has %v instead of the version %s", found, log.newest.number)
	}
}
