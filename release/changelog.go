package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// version is a released version in the changelog
type version struct{ number, notes string }

// changelog is a text in the format of https://keepachangelog.com/en/1.1.0/
type changelog struct {
	text       string
	unreleased string // the notes of the next version
	newest     version
}

var (
	headings       = regexp.MustCompile(`(?m)^## .*$`)
	versionHeading = regexp.MustCompile(`^## \[(\d+\.\d+\.\d+)\] - \d{4}-\d{2}-\d{2}$`)
	links          = regexp.MustCompile(`(?m)^\[[^\]]+\]: `)
	unreleasedLink = regexp.MustCompile(`(?m)^\[unreleased\]: (.*/compare/)(.*)\.\.\.HEAD$`)
)

const unreleasedHeading = "## [Unreleased]"

func parseChangelog(text string) (changelog, error) {
	c := changelog{text: text}
	end := len(text)
	if link := links.FindStringIndex(text); link != nil {
		end = link[0]
	}
	found := headings.FindAllStringIndex(text[:end], -1)
	if len(found) < 2 {
		return c, errors.New("the changelog needs the heading " + unreleasedHeading + " and at least one version")
	}
	if heading := text[found[0][0]:found[0][1]]; heading != unreleasedHeading {
		return c, fmt.Errorf("the first heading of the changelog is %q instead of %q", heading, unreleasedHeading)
	}
	heading := text[found[1][0]:found[1][1]]
	number := versionHeading.FindStringSubmatch(heading)
	if number == nil {
		return c, fmt.Errorf("%q is not a heading like %q", heading, "## [1.2.0] - 2026-12-30")
	}
	if len(found) > 2 {
		end = found[2][0]
	}
	c.unreleased = strings.TrimSpace(text[found[0][1]:found[1][0]])
	c.newest = version{number: number[1], notes: strings.TrimSpace(text[found[1][1]:end])}
	return c, nil
}

// next gives the number after the newest version. The step is major, minor or patch.
func (c changelog) next(step string) (string, error) {
	var major, minor, patch int
	if _, err := fmt.Sscanf(c.newest.number, "%d.%d.%d", &major, &minor, &patch); err != nil {
		return "", err
	}
	switch step {
	case "major":
		major, minor, patch = major+1, 0, 0
	case "minor":
		minor, patch = minor+1, 0
	case "patch":
		patch++
	default:
		return "", fmt.Errorf("%q is not major, minor or patch", step)
	}
	return fmt.Sprintf("%d.%d.%d", major, minor, patch), nil
}

// release gives the text with the unreleased changes as a version
func (c changelog) release(number string, date time.Time) (string, error) {
	link := unreleasedLink.FindStringSubmatch(c.text)
	if link == nil {
		return "", errors.New("the changelog has no link like [unreleased]: https://github.com/…/compare/v1.2.0...HEAD")
	}
	compare, previous := link[1], link[2]
	text := strings.Replace(c.text, unreleasedHeading, fmt.Sprintf("%s\n\n## [%s] - %s", unreleasedHeading, number, date.Format(time.DateOnly)), 1)
	return strings.Replace(text, link[0], fmt.Sprintf("[unreleased]: %sv%s...HEAD\n[%s]: %s%s...v%s", compare, number, number, compare, previous, number), 1), nil
}
