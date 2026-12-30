// Publishes a version of the template. Run it in the folder of the repository:
//
//	go run ./release minor   makes the unreleased changes a new version (or major, patch)
//	go run ./release         publishes the newest version of the changelog, if it has no tag yet
//
// It pushes your commits and a tag, and GitHub creates the release, see .github/workflows/release.yml.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	changelogFile = "CHANGELOG.md"
	infoFile      = "letter.iatemplate/Contents/Info.plist"
	actionsPage   = "https://github.com/ulfschneider/ia-writer-letter/actions"
)

var infoVersion = regexp.MustCompile(`(<key>CFBundleShortVersionString</key>\s*<string>)([^<]*)(</string>)`)

func main() {
	folder, err := os.Getwd()
	if err == nil {
		err = releaser{folder: folder, in: os.Stdin, out: os.Stdout, today: time.Now(), test: runTests}.run(os.Args[1:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Not released:", err)
		os.Exit(1)
	}
}

func runTests() error {
	command := exec.Command("go", "test", "-count=1", "./...")
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	return command.Run()
}

type releaser struct {
	folder string // the repository
	in     io.Reader
	out    io.Writer
	today  time.Time
	test   func() error
}

func (r releaser) run(arguments []string) error {
	if len(arguments) > 1 {
		return errors.New("use only one of major, minor and patch")
	}
	step := strings.Join(arguments, "")

	unpushed, err := r.checkRepository()
	if err != nil {
		return err
	}
	text, err := r.read(changelogFile)
	if err != nil {
		return err
	}
	log, err := parseChangelog(text)
	if err != nil {
		return err
	}
	next, err := r.choose(log, step)
	if err != nil {
		return err
	}
	info, err := r.read(infoFile)
	if err != nil {
		return err
	}
	current := infoVersion.FindStringSubmatch(info)
	if current == nil {
		return errors.New(infoFile + " has no version")
	}
	if step == "" && current[2] != next.number {
		return fmt.Errorf("%s has the version %s instead of %s", infoFile, current[2], next.number)
	}
	if step != "" {
		if text, err = log.release(next.number, r.today); err != nil {
			return err
		}
		info = infoVersion.ReplaceAllString(info, "${1}"+next.number+"${3}")
	}

	fmt.Fprintln(r.out, "Running the tests …")
	if err := r.test(); err != nil {
		return fmt.Errorf("the tests failed: %w", err)
	}

	fmt.Fprintf(r.out, "\nLetter %s\n\n%s\n\n", next.number, next.notes)
	if unpushed != "" {
		fmt.Fprintf(r.out, "These commits are not on GitHub yet and will be pushed, too:\n%s\n\n", unpushed)
	}
	fmt.Fprint(r.out, "Publish this version on GitHub? (yes/no) ")
	answer, _ := bufio.NewReader(r.in).ReadString('\n')
	if strings.TrimSpace(answer) != "yes" {
		return errors.New("you did not answer yes, nothing is changed")
	}

	// Again, because there can be changes while the tests run and the question waits
	now, err := r.checkRepository()
	if err != nil {
		return err
	}
	if now != unpushed {
		return errors.New("the commits have changed since the tests started, run the command again")
	}
	if step != "" {
		if err := r.commit(next.number, text, info); err != nil {
			return err
		}
	}
	return r.publish(next)
}

// checkRepository makes sure that everything is committed, and gives the commits
// that are not on GitHub yet, one per line
func (r releaser) checkRepository() (string, error) {
	branch, err := r.git("branch", "--show-current")
	if err != nil {
		return "", err
	}
	if branch != "master" {
		return "", fmt.Errorf("you are on the branch %q instead of master", branch)
	}
	changes, err := r.git("status", "--porcelain")
	if err != nil {
		return "", err
	}
	if changes != "" {
		return "", errors.New("there are uncommitted changes:\n" + changes)
	}
	if _, err := r.git("fetch", "--quiet", "--tags", "origin", "master"); err != nil {
		return "", err
	}
	missing, err := r.git("log", "--format=%h %s", "HEAD..FETCH_HEAD")
	if err != nil {
		return "", err
	}
	if missing != "" {
		return "", errors.New("GitHub has commits that are not here, pull first:\n" + missing)
	}
	return r.git("log", "--format=%h %s", "FETCH_HEAD..HEAD")
}

// choose gives the version to publish
func (r releaser) choose(log changelog, step string) (version, error) {
	tag, err := r.git("tag", "--list", "v"+log.newest.number)
	if err != nil {
		return version{}, err
	}
	tagged := tag != ""
	switch {
	case !tagged && log.unreleased != "":
		return version{}, fmt.Errorf("version %s has no tag yet, move the unreleased changes there", log.newest.number)
	case !tagged && step != "":
		return version{}, fmt.Errorf("version %s has no tag yet, publish it first, without %s", log.newest.number, step)
	case !tagged:
		return log.newest, nil
	case log.unreleased == "":
		return version{}, fmt.Errorf("version %s has a tag, and there are no unreleased changes", log.newest.number)
	case step == "":
		return version{}, errors.New("there are unreleased changes, add major, minor or patch to the command")
	}
	number, err := log.next(step)
	if err != nil {
		return version{}, err
	}
	if tag, err = r.git("tag", "--list", "v"+number); err != nil {
		return version{}, err
	}
	if tag != "" {
		return version{}, fmt.Errorf("the tag %s exists already, but the changelog does not have this version", tag)
	}
	return version{number: number, notes: log.unreleased}, nil
}

func (r releaser) commit(number, changelog, info string) error {
	if err := r.write(changelogFile, changelog); err != nil {
		return err
	}
	if err := r.write(infoFile, info); err != nil {
		return err
	}
	_, err := r.git("commit", "--quiet", "--message=Release "+number, "--", changelogFile, infoFile)
	return err
}

func (r releaser) publish(v version) error {
	tag := "v" + v.number
	// verbatim, because git removes lines starting with # otherwise
	if _, err := r.git("tag", "--annotate", "--cleanup=verbatim", "--message=Letter "+v.number+"\n\n"+v.notes+"\n", tag); err != nil {
		return err
	}
	push := []string{"push", "--quiet", "--atomic", "origin", "master", tag}
	if _, err := r.git(push...); err != nil {
		return fmt.Errorf("%w\nThe version is only on your computer. To publish it, run: git %s", err, strings.Join(push, " "))
	}
	fmt.Fprintf(r.out, "\n%s is on GitHub, which creates the release now. See %s\n", tag, actionsPage)
	return nil
}

func (r releaser) git(arguments ...string) (string, error) {
	command := exec.Command("git", arguments...)
	command.Dir = r.folder
	var problem strings.Builder
	command.Stderr = &problem
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w\n%s", arguments[0], err, strings.TrimSpace(problem.String()))
	}
	return strings.TrimSpace(string(output)), nil
}

func (r releaser) read(name string) (string, error) {
	text, err := os.ReadFile(filepath.Join(r.folder, name))
	return string(text), err
}

func (r releaser) write(name, text string) error {
	return os.WriteFile(filepath.Join(r.folder, name), []byte(text), 0o644)
}
