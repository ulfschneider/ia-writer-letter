package test

// The bridge to macOS: loads pages in WebKit, the engine iA Writer uses, prints
// them to PDF, and reads the PDF. The tests are in letter_darwin_test.go.
//
// There is no Go API for WebKit. purego calls the Objective-C methods of macOS:
// send(object, "method:", argument) is [object method:argument].
//
// Chrome is no replacement: it hides the page break problems tested here.

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const (
	fontFolder = "/Applications/iA Writer.app/Contents/Resources/Fonts/Core-Variable"
	timeout    = 30 * time.Second
	mm         = 25.4 / 72 // PDF units are 1/72 inch

	previewWidth, previewHeight = 595, 842
)

// rect has the memory layout of CGRect
type rect struct{ X, Y, Width, Height float64 }

// size has the memory layout of CGSize
type size struct{ Width, Height float64 }

// --- Start ---

// macOS allows windows and web pages only on the main thread, so keep the main
// goroutine there. The tests run in another goroutine, and use onMain.
func init() { runtime.LockOSThread() }

var web *browser

func TestMain(m *testing.M) {
	if err := readFiles(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	loadFrameworks()
	app := send(class("NSApplication"), "sharedApplication")
	send(app, "setActivationPolicy:", 2) // no icon in the Dock
	web = newBrowser()
	go func() { os.Exit(m.Run()) }()
	send(app, "run")
}

// readFiles reads the template and the test pages. Go repeats a passed test only
// if a file it has read is changed, and it can't see what WebKit reads.
func readFiles() error {
	for _, folder := range []string{".", "../letter.iatemplate"} {
		err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			_, err = os.ReadFile(path)
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// --- Browser ---

type browser struct {
	view, window, delegate objc.ID
	loaded                 chan error
	printed                chan bool
}

func newBrowser() *browser {
	b := &browser{loaded: make(chan error, 1), printed: make(chan bool, 1)}

	b.delegate = newObject("LetterTestDelegate", []objc.MethodDef{
		{Cmd: objc.RegisterName("webView:didFinishNavigation:"), Fn: func(_ objc.ID, _ objc.SEL, _, _ objc.ID) {
			b.loaded <- nil
		}},
		{Cmd: objc.RegisterName("webView:didFailNavigation:withError:"), Fn: func(_ objc.ID, _ objc.SEL, _, _, err objc.ID) {
			b.loaded <- toError(err)
		}},
		{Cmd: objc.RegisterName("webView:didFailProvisionalNavigation:withError:"), Fn: func(_ objc.ID, _ objc.SEL, _, _, err objc.ID) {
			b.loaded <- toError(err)
		}},
		{Cmd: objc.RegisterName("didPrint:ok:context:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID, ok bool, _ uintptr) {
			b.printed <- ok
		}},
	})
	fonts := newObject("LetterTestFonts", []objc.MethodDef{
		{Cmd: objc.RegisterName("webView:startURLSchemeTask:"), Fn: func(_ objc.ID, _ objc.SEL, _, task objc.ID) {
			sendFont(task)
		}},
		{Cmd: objc.RegisterName("webView:stopURLSchemeTask:"), Fn: func(_ objc.ID, _ objc.SEL, _, _ objc.ID) {}},
	})

	frame := rect{Width: previewWidth, Height: previewHeight}
	configuration := send(class("WKWebViewConfiguration"), "new")
	send(configuration, "setURLSchemeHandler:forURLScheme:", fonts, toString("ia-writer-font"))
	b.view = send(send(class("WKWebView"), "alloc"), "initWithFrame:configuration:", frame, configuration)
	b.window = send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:", frame, 0, 2, false)
	send(b.window, "setContentView:", b.view)
	send(b.view, "setNavigationDelegate:", b.delegate)
	return b
}

// sendFont answers addresses like ia-writer-font://iAWriterMono.ttf from the
// installed app, as iA Writer does
func sendFont(task objc.ID) {
	address := send(send(task, "request"), "URL")
	_, name, _ := strings.Cut(fromString(send(address, "absoluteString")), "://")

	var data []byte
	filepath.WalkDir(fontFolder, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Name() == name {
			data, _ = os.ReadFile(path)
			return filepath.SkipAll
		}
		return nil
	})
	if len(data) == 0 {
		send(task, "didFailWithError:", send(class("NSError"), "errorWithDomain:code:userInfo:", toString("LetterTest"), 404, objc.ID(0)))
		return
	}

	headers := send(class("NSMutableDictionary"), "dictionary")
	send(headers, "setObject:forKey:", toString("font/ttf"), toString("Content-Type"))
	send(headers, "setObject:forKey:", toString("*"), toString("Access-Control-Allow-Origin"))
	response := send(send(class("NSHTTPURLResponse"), "alloc"), "initWithURL:statusCode:HTTPVersion:headerFields:", address, 200, objc.ID(0), headers)
	send(task, "didReceiveResponse:", response)
	send(task, "didReceiveData:", send(class("NSData"), "dataWithBytes:length:", unsafe.Pointer(&data[0]), len(data)))
	send(task, "didFinish")
	send(response, "release")
}

// open loads a page of the test folder, like "address.html?6"
func (b *browser) open(t *testing.T, page string) {
	t.Helper()
	b.openWithWidth(t, page, previewWidth)
}

// openWithWidth loads a page while the preview has the given width
func (b *browser) openWithWidth(t *testing.T, page string, width float64) {
	t.Helper()
	folder, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	onMain(func() {
		base := send(class("NSURL"), "fileURLWithPath:isDirectory:", toString(folder), true)
		address := send(send(class("NSURL"), "URLWithString:relativeToURL:", toString(page), base), "absoluteURL")
		// Access to everything, because the fonts are in the iA Writer app
		all := send(class("NSURL"), "fileURLWithPath:isDirectory:", toString("/"), true)
		send(b.view, "setFrameSize:", size{width, previewHeight})
		send(b.view, "loadFileURL:allowingReadAccessToURL:", address, all)
	})
	if err := wait(t, b.loaded, "loading "+page); err != nil {
		t.Fatalf("could not load %s: %v", page, err)
	}
	b.waitForFonts(t)
}

func (b *browser) waitForFonts(t *testing.T) {
	t.Helper()
	js[bool](t, b, "document.body.offsetHeight; await document.fonts.ready; return true")
}

// fill sets the body and fires the event, as iA Writer does
func (b *browser) fill(t *testing.T, html string) {
	t.Helper()
	text, err := json.Marshal(html)
	if err != nil {
		t.Fatal(err)
	}
	js[bool](t, b, fmt.Sprintf("document.body.innerHTML = %s; document.body.dispatchEvent(new Event('ia-writer-change')); return true", text))
	b.waitForFonts(t)
}

// js runs the body of an async JavaScript function in the page, and gives what it returns
func js[T any](t *testing.T, b *browser, body string) T {
	t.Helper()
	type answer struct {
		text string
		err  error
	}
	answers := make(chan answer, 1)
	// As JSON, so that only a string has to be passed from WebKit to Go
	script := "return JSON.stringify(await (async () => {" + body + "\n})())"
	onMain(func() {
		done := objc.NewBlock(func(_ objc.Block, result, err objc.ID) {
			if err != 0 {
				answers <- answer{err: toError(err)}
			} else {
				answers <- answer{text: fromString(result)}
			}
		})
		defer done.Release() // WebKit keeps its own copy
		world := send(class("WKContentWorld"), "pageWorld")
		send(b.view, "callAsyncJavaScript:arguments:inFrame:inContentWorld:completionHandler:", toString(script), objc.ID(0), objc.ID(0), world, done)
	})
	got := wait(t, answers, "JavaScript")
	var value T
	if got.err != nil {
		t.Fatalf("JavaScript failed: %v", got.err)
	}
	if err := json.Unmarshal([]byte(got.text), &value); err != nil {
		t.Fatalf("JavaScript returned %q: %v", got.text, err)
	}
	return value
}

// pdf prints a page of the test folder
func (b *browser) pdf(t *testing.T, page string) document {
	t.Helper()
	return b.pdfWithWidth(t, page, previewWidth)
}

// pdfWithWidth prints on A4, with the header and footer heights of the template
// as page margins. The width is that of the preview while the page is loaded.
func (b *browser) pdfWithWidth(t *testing.T, page string, width float64) document {
	t.Helper()
	b.openWithWidth(t, page, width)
	file := filepath.Join(t.TempDir(), "letter.pdf")
	onMain(func() {
		plist := send(class("NSDictionary"), "dictionaryWithContentsOfFile:", toString("../letter.iatemplate/Contents/Info.plist"))
		height := func(key string) float64 {
			return get[float64](send(plist, "objectForKey:", toString(key)), "doubleValue")
		}
		info := send(send(class("NSPrintInfo"), "new"), "autorelease")
		send(info, "setPaperSize:", size{595.28, 841.89})
		send(info, "setTopMargin:", height("IATemplateHeaderHeight"))
		send(info, "setBottomMargin:", height("IATemplateFooterHeight"))
		send(info, "setLeftMargin:", 0.0)
		send(info, "setRightMargin:", 0.0)
		send(info, "setHorizontallyCentered:", false)
		send(info, "setVerticallyCentered:", false)
		send(info, "setJobDisposition:", constant("NSPrintSaveJob"))
		send(send(info, "dictionary"), "setObject:forKey:", send(class("NSURL"), "fileURLWithPath:", toString(file)), constant("NSPrintJobSavingURL"))

		send(b.view, "setFrameSize:", size{previewWidth, previewHeight})
		operation := send(b.view, "printOperationWithPrintInfo:", info)
		send(operation, "setShowsPrintPanel:", false)
		send(operation, "setShowsProgressPanel:", false)
		send(send(operation, "view"), "setFrame:", rect{Width: previewWidth, Height: previewHeight})
		send(operation, "runOperationModalForWindow:delegate:didRunSelector:contextInfo:", b.window, b.delegate, objc.RegisterName("didPrint:ok:context:"), uintptr(0))
	})
	if !wait(t, b.printed, "printing "+page) {
		t.Fatalf("could not print %s", page)
	}

	var d document
	onMain(func() {
		d.id = send(send(class("PDFDocument"), "alloc"), "initWithURL:", send(class("NSURL"), "fileURLWithPath:", toString(file)))
	})
	if d.id == 0 {
		t.Fatalf("could not read the PDF of %s", page)
	}
	t.Cleanup(func() { onMain(func() { send(d.id, "release") }) })
	return d
}

// --- PDF ---

type document struct{ id objc.ID }

func (d document) pageCount() int {
	var count int
	onMain(func() { count = get[int](d.id, "pageCount") })
	return count
}

// pages gives the lines of text for each page, without empty lines
func (d document) pages() [][]string {
	var pages [][]string
	onMain(func() {
		for i := range get[int](d.id, "pageCount") {
			var lines []string
			for line := range strings.SplitSeq(fromString(send(d.page(i), "string")), "\n") {
				if line = strings.TrimSpace(line); line != "" {
					lines = append(lines, line)
				}
			}
			pages = append(pages, lines)
		}
	})
	return pages
}

func (d document) page(index int) objc.ID { return send(d.id, "pageAtIndex:", index) }

// box is a place on a page, in mm from the top left corner of the paper
type box struct{ left, top, right, bottom float64 }

func (b box) contains(other box) bool {
	return other.left >= b.left && other.right <= b.right && other.top >= b.top && other.bottom <= b.bottom
}

func (b box) height() float64 { return b.bottom - b.top }

func (b box) String() string {
	return fmt.Sprintf("%.1f to %.1f mm from the left, %.1f to %.1f mm from the top", b.left, b.right, b.top, b.bottom)
}

// positions gives the place of a text on its page, for each time it occurs
func (d document) positions(t *testing.T, text string) []box {
	t.Helper()
	var boxes []box
	onMain(func() {
		for _, selection := range d.find(text) {
			page := send(send(selection, "pages"), "firstObject")
			if page == 0 {
				continue
			}
			place, paper := get[rect](selection, "boundsForPage:", page), get[rect](page, "boundsForBox:", 0)
			boxes = append(boxes, box{
				left:   place.X * mm,
				right:  (place.X + place.Width) * mm,
				top:    (paper.Height - place.Y - place.Height) * mm,
				bottom: (paper.Height - place.Y) * mm,
			})
		}
	})
	if len(boxes) == 0 {
		t.Fatalf("%s is missing", text)
	}
	return boxes
}

// position gives the place where a text occurs first
func (d document) position(t *testing.T, text string) box {
	t.Helper()
	return d.positions(t, text)[0]
}

// textBefore gives what is at the left of a text, in the same line of the first page
func (d document) textBefore(t *testing.T, text string) string {
	t.Helper()
	found, before := false, ""
	onMain(func() {
		selections, page := d.find(text), d.page(0)
		if len(selections) == 0 {
			return
		}
		found = true
		place := get[rect](selections[0], "boundsForPage:", page)
		left := rect{X: 0, Y: place.Y + 2, Width: place.X - 1, Height: place.Height - 4}
		before = strings.TrimSpace(fromString(send(send(page, "selectionForRect:", left), "string")))
	})
	if !found {
		t.Fatalf("%s is missing", text)
	}
	return before
}

func (d document) find(text string) []objc.ID {
	found := send(d.id, "findString:withOptions:", toString(text), 0)
	var selections []objc.ID
	for i := range get[int](found, "count") {
		selections = append(selections, send(found, "objectAtIndex:", i))
	}
	return selections
}

// images draws each page on white, with the given number of pixels per mm
func (d document) images(t *testing.T, pixelsPerMM float64) []*image.RGBA {
	t.Helper()
	var images []*image.RGBA
	onMain(func() {
		for i := range get[int](d.id, "pageCount") {
			page := d.page(i)
			paper := get[rect](page, "boundsForBox:", 0)
			width := int(math.Round(paper.Width * mm * pixelsPerMM))
			height := int(math.Round(paper.Height * mm * pixelsPerMM))

			colors := cgColorSpaceCreateDeviceRGB()
			context := cgBitmapContextCreate(nil, uintptr(width), uintptr(height), 8, uintptr(width*4), colors, 1) // RGBA
			cgColorSpaceRelease(colors)
			if context == 0 {
				return
			}
			cgContextSetRGBFillColor(context, 1, 1, 1, 1)
			cgContextFillRect(context, rect{Width: float64(width), Height: float64(height)})
			cgContextScaleCTM(context, float64(width)/paper.Width, float64(height)/paper.Height)
			send(page, "drawWithBox:toContext:", 0, context)

			picture := image.NewRGBA(image.Rect(0, 0, width, height))
			copy(picture.Pix, unsafe.Slice((*byte)(cgBitmapContextGetData(context)), len(picture.Pix)))
			cgContextRelease(context)
			images = append(images, picture)
		}
	})
	if len(images) != d.pageCount() {
		t.Fatal("could not draw the pages")
	}
	return images
}

// --- Objective-C ---

var (
	appKit        uintptr
	mainQueue     uintptr
	mainCallback  uintptr
	mainWork      = make(chan func(), 1)
	dispatchAsync func(queue, context, function uintptr)

	cgColorSpaceCreateDeviceRGB func() uintptr
	cgColorSpaceRelease         func(colors uintptr)
	cgBitmapContextCreate       func(data unsafe.Pointer, width, height, bits, bytesPerRow, colors uintptr, info uint32) uintptr
	cgBitmapContextGetData      func(context uintptr) unsafe.Pointer
	cgContextSetRGBFillColor    func(context uintptr, red, green, blue, alpha float64)
	cgContextFillRect           func(context uintptr, area rect)
	cgContextScaleCTM           func(context uintptr, x, y float64)
	cgContextRelease            func(context uintptr)
)

func loadFrameworks() {
	open := func(path string) uintptr {
		library, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			panic(err)
		}
		return library
	}
	appKit = open("/System/Library/Frameworks/AppKit.framework/AppKit")
	open("/System/Library/Frameworks/WebKit.framework/WebKit")
	open("/System/Library/Frameworks/PDFKit.framework/PDFKit")

	graphics := open("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics")
	purego.RegisterLibFunc(&cgColorSpaceCreateDeviceRGB, graphics, "CGColorSpaceCreateDeviceRGB")
	purego.RegisterLibFunc(&cgColorSpaceRelease, graphics, "CGColorSpaceRelease")
	purego.RegisterLibFunc(&cgBitmapContextCreate, graphics, "CGBitmapContextCreate")
	purego.RegisterLibFunc(&cgBitmapContextGetData, graphics, "CGBitmapContextGetData")
	purego.RegisterLibFunc(&cgContextSetRGBFillColor, graphics, "CGContextSetRGBFillColor")
	purego.RegisterLibFunc(&cgContextFillRect, graphics, "CGContextFillRect")
	purego.RegisterLibFunc(&cgContextScaleCTM, graphics, "CGContextScaleCTM")
	purego.RegisterLibFunc(&cgContextRelease, graphics, "CGContextRelease")

	system := open("/usr/lib/libSystem.B.dylib")
	purego.RegisterLibFunc(&dispatchAsync, system, "dispatch_async_f")
	mainQueue = symbol(system, "_dispatch_main_q")
	mainCallback = purego.NewCallback(func(uintptr) { (<-mainWork)() })
}

// onMain runs a function on the main thread and waits for it. Don't end a test in
// there: t.Fatal only works in the goroutine of the test.
func onMain(work func()) {
	done := make(chan struct{})
	mainWork <- func() {
		defer close(done)
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")
		work()
	}
	dispatchAsync(mainQueue, 0, mainCallback)
	<-done
}

func wait[T any](t *testing.T, results <-chan T, what string) T {
	t.Helper()
	select {
	case result := <-results:
		return result
	case <-time.After(timeout):
		// Ends all tests, because a late result would be taken for the one of the next page
		panic(fmt.Sprintf("%s: %s takes longer than %v", t.Name(), what, timeout))
	}
}

// send calls a method that returns an object or nothing
func send(object objc.ID, method string, arguments ...any) objc.ID {
	return object.Send(objc.RegisterName(method), arguments...)
}

// get calls a method that returns a number or a struct
func get[T any](object objc.ID, method string, arguments ...any) T {
	return objc.Send[T](object, objc.RegisterName(method), arguments...)
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

// newObject creates an object of a new class with the given methods
func newObject(name string, methods []objc.MethodDef) objc.ID {
	created, err := objc.RegisterClass(name, objc.GetClass("NSObject"), nil, nil, methods)
	if err != nil {
		panic(err)
	}
	return send(objc.ID(created), "new")
}

func toString(text string) objc.ID { return send(class("NSString"), "stringWithUTF8String:", text) }

func fromString(text objc.ID) string {
	if text == 0 {
		return ""
	}
	return get[string](text, "UTF8String")
}

func toError(err objc.ID) error { return errors.New(fromString(send(err, "description"))) }

func symbol(library uintptr, name string) uintptr {
	address, err := purego.Dlsym(library, name)
	if err != nil {
		panic(err)
	}
	return address
}

// constant gives the value of a global string constant of AppKit
func constant(name string) objc.ID {
	address := symbol(appKit, name)
	return **(**objc.ID)(unsafe.Pointer(&address))
}
