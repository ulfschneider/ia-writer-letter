// Stands in for iA Writer: tells the template that the text is there.
// Include it after document.js, so the template is listening by now.
window.addEventListener('load', () => {
    document.body.dispatchEvent(new Event('ia-writer-change'));
});
