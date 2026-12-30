package test

// The tests of the template. They use the real files of the template, load the
// pages of this folder in WebKit, and print them to PDF.
// webkit_darwin_test.go has the functions for that.

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
)

// addressField is the one of DIN 5008 form B, visible in a DIN long window envelope
var addressField = box{left: 20, top: 45, right: 105, bottom: 90}

func hasPrefix(prefix string) func(string) bool {
	return func(line string) bool { return strings.HasPrefix(line, prefix) }
}

// endsWithHeading tells whether the last line is a heading, or the page is empty
func endsWithHeading(lines []string) bool {
	return len(lines) == 0 || strings.HasPrefix(lines[len(lines)-1], "Heading")
}

// foldMarks gives, for each page, where lines are in the outer 25 mm at the left,
// in mm from the top of the paper
func foldMarks(t *testing.T, d document) [][]float64 {
	t.Helper()
	const pixelsPerMM = 10
	var all [][]float64
	for _, page := range d.images(t, pixelsPerMM) {
		var marks []float64
		inMark := false
		for y := range page.Rect.Dy() {
			dark := false
			for x := range 25 * pixelsPerMM {
				if color.GrayModel.Convert(page.At(x, y)).(color.Gray).Y < 200 {
					dark = true
					break
				}
			}
			// a line can cover several rows, take the first one
			if dark && !inMark {
				marks = append(marks, float64(y)/pixelsPerMM)
			}
			inMark = dark
		}
		all = append(all, marks)
	}
	return all
}

// isHighlighted tells whether a strong yellow, the color of highlighted text, is on the page
func isHighlighted(page *image.RGBA) bool {
	for y := range page.Rect.Dy() {
		for x := range page.Rect.Dx() {
			if c := page.RGBAAt(x, y); c.R > 230 && c.G > 230 && c.B < 153 {
				return true
			}
		}
	}
	return false
}

func TestLetterHead(t *testing.T) {
	web.open(t, "letter-head.html")
	report := strings.TrimSpace(js[string](t, web, "return document.querySelector('#report').textContent"))
	if report == "" {
		t.Fatal("letter-head.html has no results")
	}
	for line := range strings.SplitSeq(report, "\n") {
		result, name, _ := strings.Cut(line, " - ") // "ok - name" or "FAILED - name: message"
		name, message, _ := strings.Cut(name, ": ")
		t.Run(name, func(t *testing.T) {
			if result != "ok" {
				t.Error(message)
			}
		})
	}
}

func TestTemplateLoadsItsFontsFromIAWriter(t *testing.T) {
	web.open(t, "../letter.iatemplate/Contents/Resources/document.html")
	web.fill(t, "<p>Text <em>italic</em> <strong>bold</strong> <code>code <em>italic</em></code></p>")
	fonts := js[[]string](t, web, `return [...document.fonts].filter(f => f.status == 'loaded').map(f => f.family.replaceAll('"', '') + ' ' + f.style)`)
	for _, font := range []string{"iA Writer Quattro normal", "iA Writer Quattro italic", "iA Writer Mono normal", "iA Writer Mono italic"} {
		if !slices.Contains(fonts, font) {
			t.Errorf("%s is not loaded. Is iA Writer in the Applications folder?", font)
		}
	}
}

func TestSampleLetterFitsOnOnePage(t *testing.T) {
	if count := web.pdf(t, "sample-letter.html").pageCount(); count != 1 {
		t.Errorf("got %d pages", count)
	}
}

func TestReceiverIsInsideTheWindowOfTheEnvelope(t *testing.T) {
	letter := web.pdf(t, "sample-letter.html")
	for _, line := range []string{"Ernie English", "78 Reading Lane", "34567 Read City"} {
		if place := letter.position(t, line); !addressField.contains(place) {
			t.Errorf("%s is at %v", line, place)
		}
	}
}

func TestLongReceiverLineStaysInsideTheWindow(t *testing.T) {
	for _, place := range web.pdf(t, "address.html?long").positions(t, "Long") {
		if !addressField.contains(place) {
			t.Errorf("a part of the line is at %v", place)
		}
	}
}

func TestLongSenderStaysOutOfTheWindowAndDoesNotNarrowTheReceiver(t *testing.T) {
	letter := web.pdf(t, "address.html?both")
	for _, place := range letter.positions(t, "Sender") {
		if place.left <= addressField.right {
			t.Errorf("a part of the sender is at %v", place)
		}
	}
	end := func(d document) float64 {
		right := 0.0
		for _, place := range d.positions(t, "Long") {
			right = max(right, place.right)
		}
		return right
	}
	receiver, alone := end(letter), end(web.pdf(t, "address.html?long"))
	if math.Abs(receiver-alone) >= 1 {
		t.Errorf("the receiver ends at %.1f instead of %.1f", receiver, alone)
	}
}

func TestTextStartsBelowTheFirstFoldForOneToNineReceiverLines(t *testing.T) {
	starts := map[float64]bool{} // in mm
	for count := 1; count <= 9; count++ {
		letter := web.pdf(t, fmt.Sprintf("address.html?%d", count))
		last, text := letter.position(t, fmt.Sprintf("Receiver %d", count)), letter.position(t, "Dear Ernie")
		if count <= 6 && !addressField.contains(last) {
			t.Errorf("line %d is at %v", count, last)
		}
		checkStart(t, text, fmt.Sprintf("the text after %d receiver lines", count))
		starts[math.Round(text.top)] = true
	}
	if len(starts) != 1 {
		t.Errorf("the text starts at different places: %v", starts)
	}
}

func TestHeadingAtTheStartOfTheLetterIsAtTheSamePlace(t *testing.T) {
	checkStart(t, web.pdf(t, "elements.html").position(t, "Plans for the garden party"), "the heading")
}

// The fold is at 105 mm, the first line starts at 109 mm, and its letters a little lower
func checkStart(t *testing.T, place box, what string) {
	t.Helper()
	if start := math.Round(place.top); start < 109 || start > 110 {
		t.Errorf("%s starts at %.1f instead of 109", what, place.top)
	}
}

func TestFoldMarksAreOnlyOnTheFirstPageOfLettersWithAReceiver(t *testing.T) {
	for _, page := range []string{"address.html?1", "address.html?12", "elements.html"} {
		marks := foldMarks(t, web.pdf(t, page))
		first := marks[0]
		if len(first) != 2 || math.Abs(first[0]-105) >= 0.3 || math.Abs(first[1]-210) >= 0.3 {
			t.Errorf("%s has marks at %v instead of 105 and 210", page, first)
		}
		for i, other := range marks[1:] {
			if len(other) > 0 {
				t.Errorf("%s has marks on page %d: %v", page, i+2, other)
			}
		}
	}
	for _, marks := range foldMarks(t, web.pdf(t, "address.html?0")) {
		if len(marks) > 0 {
			t.Errorf("a letter without a receiver has marks at %v", marks)
		}
	}
}

func TestVeryLongAddressPushesTheTextDown(t *testing.T) {
	letter := web.pdf(t, "address.html?12")
	last, text := letter.position(t, "Receiver 12"), letter.position(t, "Dear Ernie")
	if last.bottom >= text.top {
		t.Errorf("the address ends at %.1f, the text starts at %.1f", last.bottom, text.top)
	}
}

func TestWideTableDoesNotShrinkTheLetter(t *testing.T) {
	normal := web.pdf(t, "address.html?3").position(t, "Receiver 1")
	for _, letters := range []int{30, 45, 50, 52, 54, 56, 58, 60, 62, 64, 66, 70, 80, 200} {
		place := web.pdf(t, fmt.Sprintf("address.html?3,%d", letters)).position(t, "Receiver 1")
		if math.Abs(place.top-normal.top) >= 0.1 || math.Abs(place.height()-normal.height()) >= 0.01 {
			t.Errorf("with a word of %d letters, the receiver is at %v instead of %v", letters, place, normal)
		}
	}
}

func TestTableThatFitsDoesNotBreakWords(t *testing.T) {
	for _, width := range []float64{300, 595, 1200} {
		var text strings.Builder
		for _, lines := range web.pdfWithWidth(t, "address.html?3,text", width).pages() {
			text.WriteString(strings.Join(lines, " ") + " ")
		}
		if !strings.Contains(text.String(), "Lanterns") || !strings.Contains(text.String(), "14.70") {
			t.Errorf("a word is broken with a preview of %.0f px", width)
		}
	}
}

func TestSenderAndDateAreAtTheRightWithTheSenderAboveTheReceiver(t *testing.T) {
	letter := web.pdf(t, "sample-letter.html")
	sender, date, receiver := letter.position(t, "Lucy Letter"), letter.position(t, "April 15, 2021"), letter.position(t, "Ernie English")
	if sender.left <= 105 || date.left <= 105 {
		t.Errorf("sender is at %v, date at %v", sender, date)
	}
	if date.right >= 210 {
		t.Errorf("the date leaves the paper: %v", date)
	}
	if sender.bottom >= receiver.top {
		t.Errorf("sender is at %v, receiver at %v", sender, receiver)
	}
	if sender.bottom >= date.top {
		t.Errorf("sender is at %v, date at %v", sender, date)
	}
}

func TestNoHeadingIsTheLastLineOfAPage(t *testing.T) {
	pages := web.pdf(t, "long-text.html").pages()
	if len(pages) <= 5 {
		t.Fatal("the text is too short for this test")
	}
	for i, lines := range pages {
		if endsWithHeading(lines) {
			t.Errorf("page %d ends with a heading or is empty", i+1)
		}
	}
}

func TestTwoHeadingsInARowStayTogetherWithTheirText(t *testing.T) {
	for count := 24; count <= 44; count++ {
		for _, lines := range web.pdf(t, fmt.Sprintf("full-page.html?%d,headings", count)).pages() {
			if endsWithHeading(lines) {
				t.Errorf("a page ends with a heading or is empty after %d lines", count)
			}
		}
	}
}

func TestAllElementsHaveNoEmptyPageAndNoHeadingAtTheEndOfAPage(t *testing.T) {
	pages := web.pdf(t, "elements.html").pages()
	headings := js[[]string](t, web, "return [...document.querySelectorAll('h1, h2, h3, h4')].map(e => e.textContent)")
	if len(headings) == 0 {
		t.Fatal("elements.html has no headings")
	}
	for i, lines := range pages {
		if len(lines) == 0 {
			t.Errorf("page %d is empty", i+1)
			continue
		}
		last := lines[len(lines)-1]
		for _, heading := range headings {
			if strings.HasPrefix(last, heading) {
				t.Errorf("page %d ends with the heading %s", i+1, last)
			}
		}
	}
}

func TestHighlightedTextIsHighlightedInPrint(t *testing.T) {
	if !isHighlighted(web.pdf(t, "elements.html").images(t, 3)[0]) {
		t.Error("no yellow on the first page")
	}
}

func TestShortTableStaysOnOnePageWithItsHeading(t *testing.T) {
	for count := 20; count <= 42; count++ {
		used := 0
		for _, lines := range web.pdf(t, fmt.Sprintf("full-page.html?%d,table,5", count)).pages() {
			if slices.ContainsFunc(lines, func(line string) bool {
				return strings.HasPrefix(line, "Heading") || strings.HasPrefix(line, "Title") || strings.HasPrefix(line, "Row")
			}) {
				used++
			}
		}
		if used != 1 {
			t.Errorf("heading and table are on %d pages after %d lines", used, count)
		}
	}
}

func TestTableThatNearlyFillsAPageStartsOnThePageOfItsHeading(t *testing.T) {
	for _, extra := range []string{"table", "headings-table"} {
		for rows := 24; rows <= 36; rows += 2 {
			for count := 1; count <= 46; count += 3 {
				heading, table := -1, -1 // the last page with a heading, the first with the table
				for i, lines := range web.pdf(t, fmt.Sprintf("full-page.html?%d,%s,%d", count, extra, rows)).pages() {
					if slices.ContainsFunc(lines, hasPrefix("Heading")) {
						heading = i
					}
					if table < 0 && slices.Contains(lines, "Row 1") {
						table = i
					}
				}
				if heading < 0 || heading != table {
					t.Errorf("%s with %d rows is not with its heading after %d lines", extra, rows, count)
				}
			}
		}
	}
}

func TestTableLongerThanAPageIsComplete(t *testing.T) {
	pages := web.pdf(t, "full-page.html?10,table,90").pages()
	all := slices.Concat(pages...)
	for row := 1; row <= 90; row++ {
		if !slices.Contains(all, fmt.Sprintf("Row %d", row)) {
			t.Errorf("row %d is missing", row)
		}
	}
	start := slices.IndexFunc(pages, func(lines []string) bool { return slices.ContainsFunc(lines, hasPrefix("Heading")) })
	if start < 0 || !slices.Contains(pages[start], "Row 1") {
		t.Error("the heading is not on the page where the table starts")
	}
}

func TestFootnoteNumbersDoNotPushLinesApart(t *testing.T) {
	web.open(t, "elements.html")
	extra := js[float64](t, web, `
		const p = document.querySelector('.footnote').closest('p');
		const height = () => p.getBoundingClientRect().height;
		const before = height();
		p.querySelectorAll('sup').forEach(sup => sup.style.verticalAlign = 'baseline');
		return before - height();`)
	if extra != 0 {
		t.Errorf("the numbers make the paragraph %v px higher", extra)
	}
}

func TestNumbersOfTheFootnotesHaveTheSizeOfTheirText(t *testing.T) {
	web.open(t, "elements.html")
	ratio := js[float64](t, web, `
		const li = document.querySelector('.footnotes li');
		const size = pseudo => parseFloat(getComputedStyle(li, pseudo).fontSize);
		return size('::before') / size();`)
	if ratio != 1 {
		t.Errorf("the numbers have %v times the size", ratio)
	}
}

func TestNumberedListsStartAtOneAndNestedListsHaveTheNumberOfTheirItem(t *testing.T) {
	letter := web.pdf(t, "lists.html")
	for _, list := range []struct{ item, number string }{
		{"First", "1."}, {"Second", "2."}, {"Nested one", "2.1."}, {"Nested two", "2.2."}, {"Third", "3."},
		{"Quoted one", "1."}, {"Quoted two", "2."}, {"Again one", "1."}, {"Again two", "2."},
	} {
		if number := letter.textBefore(t, list.item); number != list.number {
			t.Errorf("%s has the number %q instead of %q", list.item, number, list.number)
		}
	}
}

func TestFullPageIsNotFollowedByAnEmptyOne(t *testing.T) {
	counts := map[int]bool{}
	for count := 36; count <= 46; count++ {
		pages := web.pdf(t, fmt.Sprintf("full-page.html?%d", count)).pages()
		counts[len(pages)] = true
		for _, lines := range pages {
			if len(lines) == 0 {
				t.Errorf("empty page after %d lines", count)
			}
		}
	}
	if len(counts) != 2 || !counts[1] || !counts[2] {
		t.Errorf("the line counts do not reach the end of the page: %v", counts)
	}
}
