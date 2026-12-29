window.addEventListener('load', function () {

    const FROM_KEYS = ['@sender', '@from'];
    const DATE_KEYS = ['@date'];
    const TO_KEYS = ['@receiver', '@recipient', '@to'];

    //Future Idea: Have the addressMap to pre-configure addresses and make them available via a short access key.
    //A semicolon is treated as a new line
    //Example:
    //const addressMap = new Map([
    //    ['ll', 'Lucy Letter; 27 Writing Avenue; 12345 Garden Town'],
    //    ['ee', 'Ernie English; 78 Reading Lane; 34567 Read City']]);
    //
    //Use the the short access key in the markdown text, like:
    //
    //@sender
    //:ll
    //
    //@receiver
    //:ee
    //
    const addressMap = new Map();

    //Take the entries for the given keys out of the document.
    //Returns the HTML of each entry.
    const takeEntries = function (keys) {
        const entries = [];
        for (const list of document.querySelectorAll('dl')) {
            let take = false;
            for (const element of [...list.children]) {
                if (element.tagName == 'DT') {
                    take = keys.includes(element.innerHTML);
                } else if (take) {
                    entries.push(element.innerHTML);
                }
                if (take) {
                    element.remove();
                }
            }
            if (!list.firstElementChild) {
                list.remove();
            }
        }
        return entries;
    }

    //A semicolon is a line break, but not when it is part of a tag or of an entity like &amp;
    const splitLines = function (html) {
        return html
            .replace(/(<[^>]*>|&#?\w+;)|;/g, (match, keep) => keep || '\n')
            .split(/\n|<br>/)
            .map(line => line.trim())
            .filter(line => line);
    }

    const addressLines = function (entries) {
        return entries
            .flatMap(splitLines)
            .flatMap(line => addressMap.has(line) ? splitLines(addressMap.get(line)) : [line]);
    }

    const createElement = function (tagName, className, lines) {
        const element = document.createElement(tagName);
        if (className) {
            element.classList.add(className);
        }
        element.innerHTML = lines.map(line => '<div>' + line + '</div>').join('');
        return element;
    }

    const insertLetterHead = function () {
        const sender = addressLines(takeEntries(FROM_KEYS));
        const date = takeEntries(DATE_KEYS);
        const receiver = addressLines(takeEntries(TO_KEYS));

        const letterHead = createElement('header', 'letter-head', []);
        if (sender.length || date.length) {
            const senderAndDate = createElement('div', 'sender-and-date', []);
            if (sender.length) {
                senderAndDate.append(createElement('address', 'sender', sender));
            }
            if (date.length) {
                senderAndDate.append(createElement('time', '', date));
            }
            letterHead.append(senderAndDate);
        }
        if (receiver.length) {
            letterHead.append(createElement('address', 'receiver', receiver));
        }
        if (letterHead.firstChild) {
            document.body.prepend(letterHead);
        }
    }

    //A short table is kept on one page. Put it into a group with the headings
    //directly above, so that they move to the next page together.
    const groupTablesWithHeadings = function () {
        for (const table of document.querySelectorAll(':is(h1, h2, h3, h4, h5, h6) + table')) {
            if (table.parentElement.matches('.table-group')) {
                continue;
            }
            const group = document.createElement('div');
            group.classList.add('table-group');
            table.before(group);
            group.append(table);
            while (group.previousElementSibling?.matches('h1, h2, h3, h4, h5, h6')) {
                group.prepend(group.previousElementSibling);
            }
        }
    }

    //A table that does not fit the text column would shrink the whole letter in print,
    //and the receiver would leave the window of the envelope. Mark such tables, so that
    //their words can break. Compare with the maximum width of the text and not with
    //the current one, because the preview can be narrower than the paper.
    const markWideTables = function () {
        const body = document.body;
        const textWidth = parseFloat(getComputedStyle(body).maxWidth);
        for (const table of document.querySelectorAll('table:not(table table)')) {
            const parent = table.parentElement;
            const style = getComputedStyle(parent);
            const parentWidth = parent.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
            const indent = body.clientWidth - parentWidth;

            table.classList.remove('wide-table');
            table.style.width = 'min-content';
            const isWide = table.offsetWidth > textWidth - indent;
            table.style.width = '';
            table.classList.toggle('wide-table', isWide);
        }
    }

    document.body.addEventListener('ia-writer-change', function () {
        insertLetterHead();
        groupTablesWithHeadings();
        markWideTables();
        //Measure again with the final fonts
        document.fonts.ready.then(markWideTables);
    })
})