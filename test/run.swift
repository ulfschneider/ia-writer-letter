// Runs the tests in WebKit, the engine iA Writer uses. Start it with run.sh.
// Chrome is no replacement: it hides the page break problems tested here.
import AppKit
import PDFKit
import WebKit

/// Answers addresses like ia-writer-font://iAWriterMono.ttf from the installed app, as iA Writer does
final class FontHandler: NSObject, WKURLSchemeHandler {
    private let folder = URL(fileURLWithPath: "/Applications/iA Writer.app/Contents/Resources/Fonts/Core-Variable")

    func webView(_ web: WKWebView, start task: WKURLSchemeTask) {
        let url = task.request.url!, name = url.absoluteString.components(separatedBy: "://")[1]
        let files = FileManager.default.enumerator(at: folder, includingPropertiesForKeys: nil)?.compactMap { $0 as? URL } ?? []
        guard let file = files.first(where: { $0.lastPathComponent == name }), let data = try? Data(contentsOf: file) else {
            return task.didFailWithError(URLError(.fileDoesNotExist))
        }
        let headers = ["Content-Type": "font/ttf", "Access-Control-Allow-Origin": "*"]
        task.didReceive(HTTPURLResponse(url: url, statusCode: 200, httpVersion: nil, headerFields: headers)!)
        task.didReceive(data)
        task.didFinish()
    }
    func webView(_ web: WKWebView, stop task: WKURLSchemeTask) {}
}

@MainActor
final class Browser: NSObject, WKNavigationDelegate {
    private let web: WKWebView
    private let window: NSWindow
    private let folder: URL // the repository
    private var loaded: CheckedContinuation<Void, Error>?
    private var printed: CheckedContinuation<Bool, Never>?

    init(folder: URL) {
        self.folder = folder
        let configuration = WKWebViewConfiguration()
        configuration.setURLSchemeHandler(FontHandler(), forURLScheme: "ia-writer-font")
        web = WKWebView(frame: NSRect(x: 0, y: 0, width: 595, height: 842), configuration: configuration)
        window = NSWindow(contentRect: web.frame, styleMask: .borderless, backing: .buffered, defer: false)
        super.init()
        window.contentView = web
        web.navigationDelegate = self
    }

    /// The width of the preview while the page is loaded
    var width = 595.0

    func open(_ page: String) async throws {
        let url = URL(string: "test/" + page, relativeTo: folder)!.absoluteURL
        // Access to everything, because the fonts are in the iA Writer app
        let all = URL(fileURLWithPath: "/")
        web.setFrameSize(NSSize(width: width, height: 842))
        try await withCheckedThrowingContinuation { loaded = $0; web.loadFileURL(url, allowingReadAccessTo: all) }
        try await waitForFonts()
    }

    private func waitForFonts() async throws {
        _ = try await web.callAsyncJavaScript("document.body.offsetHeight; await document.fonts.ready; return true", contentWorld: .page)
    }

    /// Fill the body and fire the event, as iA Writer does
    func fill(_ html: String) async throws {
        let script = "document.body.innerHTML = html; document.body.dispatchEvent(new Event('ia-writer-change')); return true"
        _ = try await web.callAsyncJavaScript(script, arguments: ["html": html], contentWorld: .page)
        try await waitForFonts()
    }

    /// The declared fonts the page has loaded, like "iA Writer Mono normal"
    func fonts() async throws -> [String] {
        let script = "[...document.fonts].filter(f => f.status == 'loaded').map(f => f.family.replaceAll('\"', '') + ' ' + f.style)"
        return try await web.evaluateJavaScript(script) as? [String] ?? []
    }

    func number(_ script: String) async throws -> Double {
        (try await web.evaluateJavaScript(script) as? NSNumber)?.doubleValue ?? .nan
    }

    func texts(_ selector: String) async throws -> [String] {
        try await web.evaluateJavaScript("[...document.querySelectorAll('\(selector)')].map(e => e.textContent)") as? [String] ?? []
    }

    func text(_ selector: String) async throws -> String {
        try await web.evaluateJavaScript("document.querySelector('\(selector)').textContent") as? String ?? ""
    }

    /// Print on A4, with the header and footer heights of the template as page margins
    func pdf(_ page: String) async throws -> PDFDocument {
        try await open(page)
        let plist = NSDictionary(contentsOf: folder.appendingPathComponent("letter.iatemplate/Contents/Info.plist"))!
        let file = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString + ".pdf")
        defer { try? FileManager.default.removeItem(at: file) }

        let info = NSPrintInfo()
        info.paperSize = NSSize(width: 595.28, height: 841.89)
        info.topMargin = plist["IATemplateHeaderHeight"] as! CGFloat
        info.bottomMargin = plist["IATemplateFooterHeight"] as! CGFloat
        info.leftMargin = 0
        info.rightMargin = 0
        info.isHorizontallyCentered = false
        info.isVerticallyCentered = false
        info.jobDisposition = .save
        info.dictionary()[NSPrintInfo.AttributeKey.jobSavingURL] = file

        web.setFrameSize(NSSize(width: 595, height: 842))
        let operation = web.printOperation(with: info)
        operation.showsPrintPanel = false
        operation.showsProgressPanel = false
        operation.view?.frame = web.bounds
        _ = await withCheckedContinuation {
            printed = $0
            operation.runModal(for: window, delegate: self, didRun: #selector(didPrint(_:ok:context:)), contextInfo: nil)
        }
        guard let data = try? Data(contentsOf: file), let document = PDFDocument(data: data) else {
            throw Failure("could not print \(page)")
        }
        return document
    }

    @objc private func didPrint(_ operation: NSPrintOperation, ok: Bool, context: UnsafeMutableRawPointer?) {
        printed?.resume(returning: ok)
    }
    func webView(_ web: WKWebView, didFinish navigation: WKNavigation!) { loaded?.resume(); loaded = nil }
    func webView(_ web: WKWebView, didFail navigation: WKNavigation!, withError error: Error) {
        loaded?.resume(throwing: error); loaded = nil
    }
    func webView(_ web: WKWebView, didFailProvisionalNavigation navigation: WKNavigation!, withError error: Error) {
        loaded?.resume(throwing: error); loaded = nil
    }
}

struct Failure: Error, CustomStringConvertible {
    let description: String
    init(_ description: String) { self.description = description }
}
func check(_ condition: Bool, _ message: String) throws { if !condition { throw Failure(message) } }

func lines(_ page: PDFPage) -> [String] {
    (page.string ?? "").split(separator: "\n").map { $0.trimmingCharacters(in: .whitespaces) }.filter { !$0.isEmpty }
}
/// Whether a strong yellow, the color of highlighted text, is on the page
func isHighlighted(_ page: PDFPage) -> Bool {
    let image = page.thumbnail(of: NSSize(width: 600, height: 850), for: .mediaBox)
    guard let data = image.tiffRepresentation, let bitmap = NSBitmapImageRep(data: data) else { return false }
    for x in stride(from: 0, to: bitmap.pixelsWide, by: 2) {
        for y in stride(from: 0, to: bitmap.pixelsHigh, by: 2) {
            if let color = bitmap.colorAt(x: x, y: y)?.usingColorSpace(.sRGB),
               color.redComponent > 0.9, color.greenComponent > 0.9, color.blueComponent < 0.6 { return true }
        }
    }
    return false
}

/// For each page, where lines are in the outer 25 mm at the left, in mm from the top of the paper.
/// Takes the document, because a page can't be drawn without it.
func foldMarks(_ document: PDFDocument) -> [[Double]] { pages(document).map { foldMarks($0) } }
private func foldMarks(_ page: PDFPage) -> [Double] {
    let width = 2100, height = 2970 // 10 pixels are 1 mm
    let context = CGContext(data: nil, width: width, height: height, bitsPerComponent: 8, bytesPerRow: width,
                            space: CGColorSpaceCreateDeviceGray(), bitmapInfo: CGImageAlphaInfo.none.rawValue)!
    let paper = page.bounds(for: .mediaBox)
    context.setFillColor(.white)
    context.fill(CGRect(x: 0, y: 0, width: width, height: height))
    context.scaleBy(x: CGFloat(width) / paper.width, y: CGFloat(height) / paper.height)
    page.draw(with: .mediaBox, to: context)
    let pixels = context.data!.assumingMemoryBound(to: UInt8.self)
    let rows = (0..<height).filter { y in (0..<250).contains { x in pixels[y * width + x] < 200 } }
    // a line can cover several rows, take the first one
    return rows.filter { !rows.contains($0 - 1) }.map { Double($0) / 10 }
}

func pages(_ document: PDFDocument) -> [PDFPage] { (0..<document.pageCount).compactMap(document.page) }

/// The address field of DIN 5008 form B, visible in a DIN long window envelope.
/// In mm from the top left corner of the paper.
let addressField = CGRect(x: 20, y: 45, width: 85, height: 45)

/// Where a text is on its page, for each time it occurs, in mm from the top left corner of the paper
func positions(_ text: String, in document: PDFDocument) throws -> [CGRect] {
    let found = document.findString(text)
    if found.isEmpty { throw Failure("\(text) is missing") }
    return found.compactMap { selection in
        guard let page = selection.pages.first else { return nil }
        let mm = 25.4 / 72, box = selection.bounds(for: page), paper = page.bounds(for: .mediaBox)
        return CGRect(x: box.minX * mm, y: (paper.height - box.maxY) * mm, width: box.width * mm, height: box.height * mm)
    }
}
func position(_ text: String, in document: PDFDocument) throws -> CGRect { try positions(text, in: document)[0] }

@MainActor
func run(_ browser: Browser) async -> Bool {
    var passed = true
    func test(_ name: String, _ body: () async throws -> Void) async {
        do { try await body(); print("ok - \(name)") }
        catch { print("FAILED - \(name): \(error)"); passed = false }
    }

    do {
        try await browser.open("letter-head.html")
        let report = try await browser.text("#report").trimmingCharacters(in: .newlines)
        print(report)
        if report.isEmpty || report.contains("FAILED - ") { passed = false }
    } catch { print("FAILED - letter-head.html: \(error)"); passed = false }

    await test("the template loads its fonts from iA Writer") {
        try await browser.open("../letter.iatemplate/Contents/Resources/document.html")
        try await browser.fill("<p>Text <em>italic</em> <strong>bold</strong> <code>code <em>italic</em></code></p>")
        let fonts = try await browser.fonts()
        for font in ["iA Writer Quattro normal", "iA Writer Quattro italic", "iA Writer Mono normal", "iA Writer Mono italic"] {
            try check(fonts.contains(font), "\(font) is not loaded. Is iA Writer in the Applications folder?")
        }
    }
    await test("the sample letter fits on one page") {
        let count = try await browser.pdf("sample-letter.html").pageCount
        try check(count == 1, "got \(count) pages")
    }
    await test("the receiver is inside the window of a DIN 5008 envelope (form B)") {
        let letter = try await browser.pdf("sample-letter.html")
        for line in ["Ernie English", "78 Reading Lane", "34567 Read City"] {
            let place = try position(line, in: letter)
            try check(addressField.contains(place), "\(line) is at \(place)")
        }
    }
    await test("a long receiver line stays inside the window") {
        let letter = try await browser.pdf("address.html?long")
        for place in try positions("Long", in: letter) {
            try check(addressField.contains(place), "a part of the line is at \(place)")
        }
    }
    await test("a long sender stays out of the window and does not narrow the receiver") {
        let letter = try await browser.pdf("address.html?both")
        for place in try positions("Sender", in: letter) {
            try check(place.minX > addressField.maxX, "a part of the sender is at \(place)")
        }
        let receiver = try positions("Long", in: letter).map(\.maxX).max()!
        let alone = try positions("Long", in: try await browser.pdf("address.html?long")).map(\.maxX).max()!
        try check(abs(receiver - alone) < 1, "the receiver ends at \(receiver) instead of \(alone)")
    }
    await test("the text starts below the first fold, at the same place for 1 to 9 receiver lines") {
        var starts = Set<Int>() // in mm
        for count in 1...9 {
            let letter = try await browser.pdf("address.html?\(count)")
            let last = try position("Receiver \(count)", in: letter), text = try position("Dear Ernie", in: letter)
            if count <= 6 { try check(addressField.contains(last), "line \(count) is at \(last)") }
            try check(text.minY > addressField.maxY, "the text starts at \(text.minY) after \(count) lines")
            starts.insert(Int(text.minY.rounded()))
        }
        try check(starts.count == 1, "the text starts at \(starts.sorted())")
        // the fold is at 105 mm, the first line starts at 109 mm, and its letters a little lower
        try check(starts.allSatisfy { (109...110).contains($0) }, "the text starts at \(starts.sorted()) instead of 109")
    }
    await test("a heading at the start of the letter is at the same place") {
        let heading = try position("Plans for the garden party", in: try await browser.pdf("elements.html"))
        try check((109...110).contains(heading.minY.rounded()), "the heading starts at \(heading.minY) instead of 109")
    }
    await test("a letter with a receiver has fold marks for form B, only on the first page") {
        for name in ["address.html?1", "address.html?12", "elements.html"] {
            let marks = foldMarks(try await browser.pdf(name))
            try check(marks[0].count == 2 && abs(marks[0][0] - 105) < 0.3 && abs(marks[0][1] - 210) < 0.3,
                      "\(name) has marks at \(marks[0])")
            try check(marks.dropFirst().allSatisfy(\.isEmpty), "\(name) has marks on other pages: \(marks)")
        }
        let marks = foldMarks(try await browser.pdf("address.html?0"))
        try check(marks.allSatisfy(\.isEmpty), "a letter without a receiver has marks at \(marks)")
    }
    await test("a very long address pushes the text down") {
        let letter = try await browser.pdf("address.html?12")
        let last = try position("Receiver 12", in: letter), text = try position("Dear Ernie", in: letter)
        try check(last.maxY < text.minY, "the address ends at \(last.maxY), the text starts at \(text.minY)")
    }
    await test("a wide table does not shrink the letter") {
        let normal = try position("Receiver 1", in: try await browser.pdf("address.html?3"))
        for count in [30, 45, 50, 52, 54, 56, 58, 60, 62, 64, 66, 70, 80, 200] {
            let place = try position("Receiver 1", in: try await browser.pdf("address.html?3,\(count)"))
            try check(abs(place.minY - normal.minY) < 0.1 && abs(place.height - normal.height) < 0.01,
                      "with a word of \(count) letters, the receiver is at \(place) instead of \(normal)")
        }
    }
    await test("a table that fits does not break words, whatever the width of the preview") {
        for width in [300.0, 595, 1200] {
            browser.width = width
            defer { browser.width = 595 }
            let text = pages(try await browser.pdf("address.html?3,text")).flatMap(lines).joined(separator: " ")
            try check(text.contains("Lanterns") && text.contains("14.70"), "a word is broken with a preview of \(width) px")
        }
    }
    await test("sender and date are at the right, with the sender above the receiver") {
        let letter = try await browser.pdf("sample-letter.html")
        let sender = try position("Lucy Letter", in: letter)
        let date = try position("April 15, 2021", in: letter)
        let receiver = try position("Ernie English", in: letter)
        try check(sender.minX > 105 && date.minX > 105, "sender is at \(sender), date at \(date)")
        try check(date.maxX < 210, "the date leaves the paper")
        try check(sender.maxY < receiver.minY, "sender is at \(sender), receiver at \(receiver)")
        try check(sender.maxY < date.minY, "sender is at \(sender), date at \(date)")
    }
    await test("no heading is the last line of a page") {
        let document = try await browser.pdf("long-text.html")
        try check(document.pageCount > 5, "the text is too short for this test")
        for (index, page) in pages(document).enumerated() {
            try check(lines(page).last?.hasPrefix("Heading") == false, "page \(index + 1) ends with a heading or is empty")
        }
    }
    await test("two headings in a row stay together with their text") {
        for count in 24...44 {
            let document = try await browser.pdf("full-page.html?\(count),headings")
            for page in pages(document) {
                try check(lines(page).last?.hasPrefix("Heading") == false, "a page ends with a heading after \(count) lines")
            }
        }
    }
    await test("a letter with all elements has no empty page and no heading at the end of a page") {
        let document = try await browser.pdf("elements.html")
        let headings = try await browser.texts("h1, h2, h3, h4")
        for (index, page) in pages(document).enumerated() {
            guard let last = lines(page).last else { throw Failure("page \(index + 1) is empty") }
            try check(!headings.contains { last.hasPrefix($0) }, "page \(index + 1) ends with the heading \(last)")
        }
    }
    await test("highlighted text is highlighted in print") {
        let document = try await browser.pdf("elements.html")
        try check(isHighlighted(document.page(at: 0)!), "no yellow on the first page")
    }
    await test("a short table stays on one page, together with its heading") {
        for count in 20...42 {
            let document = try await browser.pdf("full-page.html?\(count),table,5")
            let used = pages(document).filter { page in lines(page).contains { $0.hasPrefix("Heading") || $0.hasPrefix("Title") || $0.hasPrefix("Row") } }
            try check(used.count == 1, "heading and table are on \(used.count) pages after \(count) lines")
        }
    }
    await test("a table that nearly fills a page starts on the page of its heading") {
        for extra in ["table", "headings-table"] {
            for rows in stride(from: 24, through: 36, by: 2) {
                for count in stride(from: 1, through: 46, by: 3) {
                    let all = pages(try await browser.pdf("full-page.html?\(count),\(extra),\(rows)")).map(lines)
                    let heading = all.lastIndex { page in page.contains { $0.hasPrefix("Heading") } }
                    try check(heading != nil && heading == all.firstIndex { $0.contains("Row 1") },
                              "\(extra) with \(rows) rows is not with its heading after \(count) lines")
                }
            }
        }
    }
    await test("a table longer than a page is complete") {
        let document = try await browser.pdf("full-page.html?10,table,90")
        let all = pages(document).map(lines)
        for row in 1...90 { try check(all.joined().contains("Row \(row)"), "row \(row) is missing") }
        let start = all.first { page in page.contains { $0.hasPrefix("Heading") } }
        try check(start?.contains("Row 1") == true, "the heading is not on the page where the table starts")
    }
    await test("footnote numbers do not push lines apart") {
        try await browser.open("elements.html")
        let extra = try await browser.number("(() => { const p = document.querySelector('.footnote').closest('p'), height = () => p.getBoundingClientRect().height, before = height(); p.querySelectorAll('sup').forEach(sup => sup.style.verticalAlign = 'baseline'); return before - height() })()")
        try check(extra == 0, "the numbers make the paragraph \(extra) px higher")
    }
    await test("the numbers of the footnotes have the size of their text") {
        let ratio = try await browser.number("(() => { const li = document.querySelector('.footnotes li'), size = pseudo => parseFloat(getComputedStyle(li, pseudo).fontSize); return size('::before') / size() })()")
        try check(ratio == 1, "the numbers have \(ratio) times the size")
    }
    await test("each numbered list starts at 1, and a list in a list has the number of its item") {
        let document = try await browser.pdf("lists.html")
        let page = document.page(at: 0)!
        for (item, number) in [("First", "1."), ("Second", "2."), ("Nested one", "2.1."), ("Nested two", "2.2."), ("Third", "3."),
                               ("Quoted one", "1."), ("Quoted two", "2."), ("Again one", "1."), ("Again two", "2.")] {
            let box = document.findString(item).first!.bounds(for: page)
            let found = page.selection(for: CGRect(x: 0, y: box.minY + 2, width: box.minX - 1, height: box.height - 4))?.string ?? ""
            try check(found.trimmingCharacters(in: .whitespacesAndNewlines) == number, "\(item) has the number \(found)")
        }
    }
    await test("a full page is not followed by an empty one") {
        var counts = Set<Int>()
        for count in 36...46 {
            let document = try await browser.pdf("full-page.html?\(count)")
            counts.insert(document.pageCount)
            try check(!pages(document).contains { lines($0).isEmpty }, "empty page after \(count) lines")
        }
        try check(counts == [1, 2], "the line counts do not reach the end of the page")
    }
    return passed
}

setvbuf(stdout, nil, _IOLBF, 0)
let app = NSApplication.shared
app.setActivationPolicy(.prohibited)
Task { @MainActor in
    let folder = URL(fileURLWithPath: CommandLine.arguments[1], isDirectory: true)
    exit(await run(Browser(folder: folder)) ? 0 : 1)
}
app.run()
