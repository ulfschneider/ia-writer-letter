# Tests

Nothing in this folder is part of the template.

## Pages to look at

Open them in a browser, preferably Safari, because iA Writer uses the same engine. They use the real files of the template, so reload the page to see a change.

- `sample-letter.html`: a letter with sender, receiver, and date
- `elements.html`: a letter with all content elements, like lists, tables, quotes, code, figures, and footnotes
- `long-text.html`: many short sections, to check page breaks
- `lists.html`: numbered lists, in the text, in another list, and in quotes
- `address.html?6`: a letter with six receiver lines. Use another number, `0` for no receiver, `long` for one long line, or `both` for a long line in receiver and sender. Add `,80` for a table with a word of 80 letters
- `letter-head.html`: shows no letter, only the results of the letter head checks

The pages load the _iA Writer Quattro_ and _iA Writer Mono_ typefaces from the iA Writer app in your Applications folder. Without the app, other fonts are used.

The painting in `elements.html` is [The Monet Family in Their Garden at Argenteuil](https://www.metmuseum.org/art/collection/search/436965) by Édouard Manet, 1874. The Metropolitan Museum of Art offers the photo as public domain (CC0). `garden.webp` is a cropped, smaller copy.

## Run all tests

```sh
go test ./test
```

Add `-v` to see each test, or `-run Table` to run only the tests with _Table_ in their name.

This needs [Go](https://go.dev), and a Mac with iA Writer in the Applications folder. The tests print the pages to PDF with WebKit, the engine of iA Writer, and check address positions, fold marks, and page breaks. The page margins are the header and footer heights from `Info.plist`, as in iA Writer.

- `letter_darwin_test.go`: the tests
- `webkit_darwin_test.go`: the functions to load a page in WebKit, print it, and read the PDF
