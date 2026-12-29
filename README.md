<figure>
<img src="/img/ia-writer-letter-editor.webp" width="49%" alt="A letter in the iA Writer editor, with sender, receiver, and date above the text.">
<img src="/img/ia-writer-letter-print.webp" width="49%" alt="The same letter in print, with two fold marks at the left edge.">
<figcaption>Letter is an <a href="https://ia.net/downloads#templates">iA Writer template</a> for letters with properly positioned address fields. It also has styling for long text, making it suitable for general purpose writing.</figcaption>
</figure>

## Install

1. [Download the template](https://github.com/ulfschneider/ia-writer-letter/archive/refs/heads/master.zip).
2. Open the folder named <code>ia-writer-letter-master</code>.
3. Double-click on the _bundle_ named <code>letter.iatemplate</code>. The bundle will then be installed inside of iA Writer. Please refer to [iA-Writer-Templates](https://github.com/iainc/iA-Writer-Templates) for further information.

## A sample letter

See below a markdown-formatted letter, as you write it in the iA Writer editor, with indication for the _sender-address,_ the _receiver-address,_ and the _date_ of writing.

```markdown
@from
: Lucy Letter
: 27 Writing Avenue
: 12345 Garden Town

@to
: Ernie English
: 78 Reading Lane
: 34567 Read City

@date
: April 15, 2021

Dear Ernie,

thank you for your last letter. It arrived on a rainy morning, and I read it twice before the kettle had boiled. You asked how the garden is doing, and I am happy to report that the beans have finally reached the top of the fence.

I have started to write in the mornings again. One page a day, by the open window, before anyone else is awake. Some of these pages are for you, and I will send them once they are worth the postage.

Please bring your old dictionary when you visit in May. We have a word to settle.

Yours sincerely,

Lucy Letter
```

The _Letter_ template will render the text with the _iA Writer Quattro_ typeface. It´s assumed letters are printed on DIN A4 paper. The sender and the date of writing are placed at the top right, and the receiver at the left, where the window of an envelope shows it. See below how the above text is formatted by the _Letter_ template.

<figure>
<img src="/img/ia-writer-letter-print.webp" alt="The printed letter, with sender and date at the top right, the receiver at the left, the text below, and two fold marks at the left edge.">
</figure>

## Window envelopes

Print on DIN A4 paper without scaling, and fold the letter at the two small marks on the left edge of the first page. The receiver, with up to six lines, is then visible in the window of a DIN long envelope (220 × 110 mm).

The position of the receiver and the folding follow form B of [DIN 5008](https://en.wikipedia.org/wiki/DIN_5008), the German standard for business letters. The margins, the place of sender and date, and the start of the text are a choice of this template.

## The editor

Indicate the sender, recipient, and date of writing with the following syntax in the iA Writer editor. Please mind the _empty lines before and after each data entry._

```markdown
@from
: Lucy Letter
: 27 Writing Avenue
: 12345 Garden Town

@to
: Ernie English
: 78 Reading Lane
: 34567 Read City

@date
: April 15, 2021
```

- Instead of the `@from` keyword, `@sender` can be used as well.
- Instead of the `@to` keyword, `@receiver` and `@recipient` can be used alternatively.

## Use

- In iA Writer, click the **play** button at the top right of the editor to open the preview pane.
- At the bottom of the preview pane select the template to use. Select **Letter**.
- The selected template will be used for the printing of the text.

## All elements

_Letter_ is not only for letters. It works just as well for long text, like articles, reports, or notes. The following pages show how it formats headings, lists, checklists, tables, quotes, footnotes, and images:

<table>
<tr>
<td width="50%"><img src="/img/ia-writer-letter-elements-1.webp" alt="Page 1: the letter head with sender, date, and receiver, a heading, highlighted text, and nested lists."></td>
<td width="50%"><img src="/img/ia-writer-letter-elements-2.webp" alt="Page 2: a numbered list, a quote inside a list, and a checklist."></td>
</tr>
<tr>
<td width="50%"><img src="/img/ia-writer-letter-elements-3.webp" alt="Page 3: a table, footnote numbers, a quote with its source, and a definition list."></td>
<td width="50%"><img src="/img/ia-writer-letter-elements-4.webp" alt="Page 4: code, keys, a painting with a caption, and the footnotes."></td>
</tr>
</table>

## Changelog

### Version 2026-12-29

- load the fonts from iA Writer, so they do not have to be installed for printing
- fix a bug that split sender and receiver lines at an ampersand
- remove the empty definition lists that were left in the text after building the letter head
- start the text at the same place for short and long receiver addresses, below the first fold
- keep long receiver lines inside the window of the envelope
- print two fold marks on the first page of letters with a receiver
- derive the indentation of lists and quotes from the line height, so that list numbers with two digits fit
- avoid page breaks between two headings in a row
- avoid that a wide table shrinks the whole letter in print, and moves the receiver out of the window
- keep short tables on one page, together with their heading
- print the background of highlighted text and code
- keep the distance between lines with footnote numbers, and show the numbers of footnotes in the size of their text
- derive vertical spacing from the golden ratio, with more space around figures and below headings, and less around tables
- set terms in definition lists apart from the previous definition
- show captions and the source of a quote in the monospace font, in the smaller size of tables
- separate paragraphs in quotes by half a line instead of an indentation
- show separators as three small asterisks in the color of the text
- show keys in the system font, which has all key symbols, centered in their box
- reduce the bottom margin to the size of the top margin, for more text on a page

### Version 2026-12-28

- avoid an empty last page when printing
- fix a bug that made headings larger than the text
- align vertical spacing to the line height of the text, with headings closer to their text and less space around tables
- align the spacing of definition lists with other lists

### Version 2026-12-27

- avoid page breaks splitting headings from following text lines
- updated definition-list syntax examples to comply with iA Writer's stricter rules
- fix a bug and improve checklist-rendering
- improve table styling
- fix a bug in ordered list rendering

### Version 2026-04-04

- correct the iA Quattro font reference for printing

## Issues

Please file issues on the [GitHub page](https://github.com/ulfschneider/ia-writer-letter/issues) of _Letter._

## Made with the help of AI

I created _Letter_ in 2021. Since version 2026-12-28, I have worked with [Claude](https://claude.com), an AI assistant by Anthropic, on the code, the tests, the sample letters, and the text of this README. I made the design decisions, and checked the result in iA Writer and on paper.
