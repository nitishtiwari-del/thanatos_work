'use strict';
// A small XML pull parser, enough for the OOXML parts that XLSX files use.

const ENTITIES = {
    amp: '&',
    lt: '<',
    gt: '>',
    quot: '"',
    apos: "'",
};

function decodeEntities(text) {
    if (!text.includes('&')) return text;
    return text.replace(/&(#x?[0-9a-fA-F]+|[a-zA-Z]+);/g, (match, entity) => {
        if (entity[0] === '#') {
            const code = entity[1] === 'x' || entity[1] === 'X'
                ? parseInt(entity.slice(2), 16)
                : parseInt(entity.slice(1), 10);
            return String.fromCodePoint(code);
        }
        const value = ENTITIES[entity];
        return value === undefined ? match : value;
    });
}

function localName(name) {
    const colon = name.indexOf(':');
    return colon === -1 ? name : name.slice(colon + 1);
}

// Yields { type: 'start'|'end'|'text', name, attrs, text }
function* tokenize(xml) {
    let i = 0;
    while (i < xml.length) {
        const lt = xml.indexOf('<', i);
        if (lt === -1) {
            const text = xml.slice(i);
            if (text) yield { type: 'text', text: decodeEntities(text) };
            return;
        }
        if (lt > i) {
            yield { type: 'text', text: decodeEntities(xml.slice(i, lt)) };
        }

        if (xml.startsWith('<!--', lt)) {
            i = xml.indexOf('-->', lt) + 3;
            continue;
        }
        if (xml.startsWith('<![CDATA[', lt)) {
            const end = xml.indexOf(']]>', lt);
            yield { type: 'text', text: xml.slice(lt + 9, end) };
            i = end + 3;
            continue;
        }
        if (xml.startsWith('<?', lt) || xml.startsWith('<!', lt)) {
            i = xml.indexOf('>', lt) + 1;
            continue;
        }

        const gt = findTagEnd(xml, lt);
        const inner = xml.slice(lt + 1, gt);
        i = gt + 1;

        if (inner.startsWith('/')) {
            yield { type: 'end', name: localName(inner.slice(1).trim()) };
            continue;
        }

        const selfClosing = inner.endsWith('/');
        const body = selfClosing ? inner.slice(0, -1) : inner;
        const match = /^([^\s/>]+)\s*/.exec(body);
        const name = localName(match[1]);
        const attrs = parseAttributes(body.slice(match[0].length));

        yield { type: 'start', name, attrs };
        if (selfClosing) yield { type: 'end', name };
    }
}

function findTagEnd(xml, start) {
    let quote = null;
    for (let i = start + 1; i < xml.length; i++) {
        const ch = xml[i];
        if (quote) {
            if (ch === quote) quote = null;
        } else if (ch === '"' || ch === "'") {
            quote = ch;
        } else if (ch === '>') {
            return i;
        }
    }
    return xml.length;
}

function parseAttributes(text) {
    const attrs = {};
    const re = /([^\s=]+)\s*=\s*("([^"]*)"|'([^']*)')/g;
    let m;
    while ((m = re.exec(text)) !== null) {
        const value = m[3] !== undefined ? m[3] : m[4];
        attrs[localName(m[1])] = decodeEntities(value);
    }
    return attrs;
}

// Parses a whole document into a tree of { name, attrs, children, text }.
function parse(xml) {
    const root = { name: '#document', attrs: {}, children: [], text: '' };
    const stack = [root];

    for (const token of tokenize(xml)) {
        const current = stack[stack.length - 1];
        if (token.type === 'start') {
            const element = { name: token.name, attrs: token.attrs, children: [], text: '' };
            current.children.push(element);
            stack.push(element);
        } else if (token.type === 'end') {
            if (stack.length > 1) stack.pop();
        } else {
            current.text += token.text;
        }
    }

    return root;
}

function findAll(element, name) {
    const result = [];
    for (const child of element.children) {
        if (child.name === name) result.push(child);
    }
    return result;
}

function find(element, name) {
    for (const child of element.children) {
        if (child.name === name) return child;
    }
    return null;
}

function allText(element) {
    let text = element.text;
    for (const child of element.children) text += allText(child);
    return text;
}

module.exports = { parse, tokenize, findAll, find, allText, decodeEntities };
