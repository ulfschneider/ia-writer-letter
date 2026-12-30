<table>
<tr>
<td width="50%"><img src="/img/ia-writer-letter-editor.webp" alt="A letter in the iA Writer editor, with sender, receiver, and date above the text."></td>
<td width="50%"><img src="/img/ia-writer-letter-print.webp" alt="The same letter in print, with two fold marks at the left edge."></td>
</tr>
</table>

Letter is an [iA Writer template](https://ia.net/downloads#templates) for letters with properly positioned address fields. It also has styling for long text, making it suitable for general purpose writing.

## Install

1. [Download the template](https://github.com/ulfschneider/ia-writer-letter/archive/refs/heads/master.zip).
2. Open the folder named <code>ia-writer-letter-master</code>.
3. Double-click on the _bundle_ named <code>letter.iatemplate</code>. The bundle will then be installed inside of iA Writer. Please refer to [iA-Writer-Templates](https://github.com/iainc/iA-Writer-Templates) for further information.

## A sample letter

The images at the top show the same letter twice: as Markdown text in the iA Writer editor, and as it gets printed with the _Letter_ template.

In the editor, the letter starts with the _sender-address,_ the _receiver-address,_ and the _date_ of writing. The template takes them out of the text and places the sender and the date at the top right, and the receiver at the left, where the window of an envelope shows it. The text follows below, in the _iA Writer Quattro_ typeface. It's assumed letters are printed on DIN A4 paper.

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
</table>

<table>
<tr>
<td width="50%"><img src="/img/ia-writer-letter-elements-3.webp" alt="Page 3: a table, footnote numbers, a quote with its source, and a definition list."></td>
<td width="50%"><img src="/img/ia-writer-letter-elements-4.webp" alt="Page 4: code, keys, a painting with a caption, and the footnotes."></td>
</tr>
</table>

## Issues

Please file issues on the [GitHub page](https://github.com/ulfschneider/ia-writer-letter/issues) of _Letter._

## Made with the help of AI

I created _Letter_ in 2021. Since version 1.1.0, I have worked with [Claude](https://claude.com), an AI assistant by Anthropic, on the code, the tests, the sample letters, and the text of this README. I made the design decisions, and checked the result in iA Writer and on paper.

## Changelog

The changes of each version are listed in the [changelog](CHANGELOG.md).
