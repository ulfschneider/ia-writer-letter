# Changelog

All notable changes to _Letter_ will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). For a template, the numbers mean:

- **Major:** existing letters need changes, for example because a keyword like `@from` gets another name
- **Minor:** something new, or a visible change of the design, like another place for the receiver
- **Patch:** only bug fixes

Until version 1.3.0, versions were named by their date.

## [Unreleased]

## [1.4.0] - 2026-12-30

### Changed

- show the en-dash of lists in bold

## [1.3.1] - 2026-12-30

### Changed

- update the website of the author in the Info.plist of the template
- update the images of the elements sample in the README, to show the current style of checkboxes and definition lists

## [1.3.0] - 2026-12-29

### Added

- print two fold marks on the first page of letters with a receiver
- load the fonts from iA Writer, so they do not have to be installed for printing

### Changed

- start the text at the same place for short and long receiver addresses, below the first fold
- keep long receiver lines inside the window of the envelope
- reduce the bottom margin to the size of the top margin, for more text on a page
- derive the indentation of lists and quotes from the line height, so that list numbers with two digits fit
- keep short tables on one page, together with their heading
- leave the title of the text out of the table of contents
- derive vertical spacing from the golden ratio, with more space around figures and below headings, and less around tables
- show captions and the source of a quote in the monospace font, in the smaller size of tables
- separate paragraphs in quotes by half a line instead of an indentation
- show separators as three small asterisks in the color of the text
- show keys in the system font, which has all key symbols, centered in their box
- show the numbers of footnotes in the size of their text

### Fixed

- fix a bug that split sender and receiver lines at an ampersand
- remove the empty definition lists that were left in the text after building the letter head
- start the numbers of a list in a quote at 1, also after another numbered list
- avoid page breaks between two headings in a row
- avoid that a wide table shrinks the whole letter in print, and moves the receiver out of the window
- print the background of highlighted text and code
- keep the distance between lines with footnote numbers

## [1.2.0] - 2026-12-28

### Changed

- align vertical spacing to the line height of the text, with headings closer to their text and less space around tables
- align the spacing of definition lists with other lists

### Fixed

- avoid an empty last page when printing
- fix a bug that made headings larger than the text

## [1.1.0] - 2026-12-27

### Changed

- improve table styling
- improve checklist-rendering
- updated definition-list syntax examples to comply with iA Writer's stricter rules

### Fixed

- avoid page breaks splitting headings from following text lines
- fix a bug in checklist-rendering
- fix a bug in ordered list rendering

## [1.0.0] - 2026-04-04

### Fixed

- correct the iA Quattro font reference for printing

[unreleased]: https://github.com/ulfschneider/ia-writer-letter/compare/v1.4.0...HEAD
[1.4.0]: https://github.com/ulfschneider/ia-writer-letter/compare/v1.3.1...v1.4.0
[1.3.1]: https://github.com/ulfschneider/ia-writer-letter/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/ulfschneider/ia-writer-letter/compare/323fcd1...v1.3.0
[1.2.0]: https://github.com/ulfschneider/ia-writer-letter/compare/2e7f014...323fcd1
[1.1.0]: https://github.com/ulfschneider/ia-writer-letter/compare/1914e32...2e7f014
[1.0.0]: https://github.com/ulfschneider/ia-writer-letter/tree/1914e32
