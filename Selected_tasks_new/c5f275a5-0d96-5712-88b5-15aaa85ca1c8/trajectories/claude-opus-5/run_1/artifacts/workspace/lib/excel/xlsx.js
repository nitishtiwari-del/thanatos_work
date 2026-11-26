'use strict';
// Reading XLSX workbooks the way openpyxl 3.1.5 does, and converting them to
// agate tables the way agate-excel does.

const { readZip } = require('./zip.js');
const xml = require('./xml.js');
const { Table } = require('../agate/table.js');
const types = require('../agate/types.js');
const { PyDate, PyDateTime, PyTime, PyTimeDelta } = require('../py/datetime.js');
const { pyFloat, PyFloat } = require('../py/float.js');
const { KeyError, IndexError, ValueError } = require('../py/errors.js');
const warnings = require('../py/warnings.js');

const EXT_TYPES = {
    '{78C0D931-6437-407D-A8EE-F0AAD7539E65}': 'Conditional Formatting',
    '{CCE6A557-97BC-4B89-ADB6-D9C93CAAB3DF}': 'Data Validation',
    '{05C60535-1F16-4FD2-B633-F4F36F0B64E0}': 'Sparkline Group',
    '{A8765BA9-456A-4DAB-B4F3-ACF838C121DE}': 'Slicer List',
    '{FC87AEE6-9EDD-4A0A-B7FB-166176984837}': 'Protected Range',
    '{01252117-D84E-4E92-8308-4BE1C098FCBB}': 'Ignored Error',
    '{F7C9EE02-42E1-4005-9D12-6889AFFD525C}': 'Web Extension',
    '{3A4CF648-6AED-40F4-86FF-DC5316D8AED3}': 'Slicer List',
    '{7E03D99C-DC04-49D9-9315-930204A7B6E9}': 'Timeline Ref',
};

const OPENPYXL_EXT_WARNING = {
    file: '/opt/csvkit-venv/lib/python3.11/site-packages/openpyxl/worksheet/_reader.py',
    line: 329,
    source: 'warn(msg)',
};

const BUILTIN_FORMATS = {
    0: 'General', 1: '0', 2: '0.00', 3: '#,##0', 4: '#,##0.00',
    5: '"$"#,##0_);("$"#,##0)', 6: '"$"#,##0_);[Red]("$"#,##0)',
    7: '"$"#,##0.00_);("$"#,##0.00)', 8: '"$"#,##0.00_);[Red]("$"#,##0.00)',
    9: '0%', 10: '0.00%', 11: '0.00E+00', 12: '# ?/?', 13: '# ??/??',
    14: 'mm-dd-yy', 15: 'd-mmm-yy', 16: 'd-mmm', 17: 'mmm-yy', 18: 'h:mm AM/PM',
    19: 'h:mm:ss AM/PM', 20: 'h:mm', 21: 'h:mm:ss', 22: 'm/d/yy h:mm',
    37: '#,##0_);(#,##0)', 38: '#,##0_);[Red](#,##0)', 39: '#,##0.00_);(#,##0.00)',
    40: '#,##0.00_);[Red](#,##0.00)',
    41: '_(* #,##0_);_(* \\(#,##0\\);_(* "-"_);_(@_)',
    42: '_("$"* #,##0_);_("$"* \\(#,##0\\);_("$"* "-"_);_(@_)',
    43: '_(* #,##0.00_);_(* \\(#,##0.00\\);_(* "-"??_);_(@_)',
    44: '_("$"* #,##0.00_)_("$"* \\(#,##0.00\\)_("$"* "-"??_)_(@_)',
    45: 'mm:ss', 46: '[h]:mm:ss', 47: 'mmss.0', 48: '##0.0E+0', 49: '@',
};

const STRIP_RE = /".*?"|\[(?!hh?\]|mm?\]|ss?\])[^\]]*\]/g;
const TIMEDELTA_RE = /\[hh?\](:mm(:ss(\.0*)?)?)?|\[mm?\](:ss(\.0*)?)?|\[ss?\](\.0*)?/i;
const DATE_RE = /(?<![_\\])[dmhysDMHYS]/;

function isDateFormat(fmt) {
    if (fmt === null || fmt === undefined) return false;
    let text = fmt.split(';')[0];
    text = text.replace(STRIP_RE, '');
    return DATE_RE.test(text);
}

function isTimedeltaFormat(fmt) {
    if (fmt === null || fmt === undefined) return false;
    const text = fmt.split(';')[0];
    return TIMEDELTA_RE.test(text);
}

const WINDOWS_EPOCH = new PyDateTime(1899, 12, 30);
const MAC_EPOCH = new PyDateTime(1904, 1, 1);
const SECS_PER_DAY = 86400;

// openpyxl.utils.datetime.from_excel()
function fromExcel(value, epoch, timedelta = false) {
    if (value === null || value === undefined) return null;
    const numeric = value instanceof PyFloat ? value.value : value;

    if (timedelta) {
        let td = new PyTimeDelta({ days: numeric });
        if (td.microseconds) {
            const totalSeconds = Math.floor(td.totalSeconds());
            const micro = Math.round(td.microseconds / 1000) * 1000;
            td = new PyTimeDelta({ seconds: totalSeconds, microseconds: micro });
        }
        return td;
    }

    let day = Math.floor(numeric);
    const fraction = numeric - day;
    const diffMillis = Math.round(fraction * SECS_PER_DAY * 1000);

    if (numeric >= 0 && numeric < 1 && Math.floor(diffMillis / 86400000) === 0) {
        // days_to_time()
        const micros = diffMillis * 1000;
        const totalSeconds = Math.floor(micros / 1e6);
        return new PyTime(
            Math.floor(totalSeconds / 3600),
            Math.floor((totalSeconds % 3600) / 60),
            totalSeconds % 60,
            micros % 1000000
        );
    }

    if (numeric > 0 && numeric < 60 && epoch === WINDOWS_EPOCH) day += 1;

    const result = epoch.addMicroseconds(BigInt(day) * 86400000000n + BigInt(diffMillis) * 1000n);
    if (result.year > 9999 || result.year < 1) throw new ValueError('date value out of range');
    return result;
}

function castNumber(text) {
    if (/[.Ee]/.test(text)) return pyFloat(parseFloat(text));
    return parseInt(text, 10);
}

function coordinateToTuple(coordinate) {
    const m = /^([A-Za-z]+)(\d+)$/.exec(coordinate);
    if (!m) return null;
    let column = 0;
    for (const ch of m[1].toUpperCase()) column = column * 26 + (ch.charCodeAt(0) - 64);
    return [parseInt(m[2], 10), column];
}

class Workbook {
    constructor(buffer) {
        this.archive = readZip(buffer);
        this._readWorkbook();
        this._readSharedStrings();
        this._readStyles();
    }

    _readWorkbook() {
        const rels = this._readRelationships('xl/_rels/workbook.xml.rels');
        const doc = xml.parse(this.archive.read("xl/workbook.xml").toString("utf8"));
        const workbook = xml.find(doc, 'workbook');

        const pr = xml.find(workbook, 'workbookPr');
        this.epoch = pr && (pr.attrs.date1904 === '1' || pr.attrs.date1904 === 'true') ? MAC_EPOCH : WINDOWS_EPOCH;

        const bookViews = xml.find(workbook, 'bookViews');
        const workbookView = bookViews ? xml.find(bookViews, 'workbookView') : null;
        this.activeTab = workbookView && workbookView.attrs.activeTab
            ? parseInt(workbookView.attrs.activeTab, 10)
            : 0;

        const sheetsElement = xml.find(workbook, 'sheets');
        this.sheets = [];
        if (sheetsElement) {
            for (const sheet of xml.findAll(sheetsElement, 'sheet')) {
                const id = sheet.attrs.id;
                let target = rels.get(id);
                if (target === undefined) target = `worksheets/${sheet.attrs.name}.xml`;
                if (!target.startsWith('xl/')) target = `xl/${target.replace(/^\/?/, '')}`;
                this.sheets.push({ name: sheet.attrs.name, path: target, state: sheet.attrs.state || 'visible' });
            }
        }
        this.sheetnames = this.sheets.map((sheet) => sheet.name);
    }

    _readRelationships(path) {
        const rels = new Map();
        if (!this.archive.has(path)) return rels;
        const doc = xml.parse(this.archive.read(path).toString("utf8"));
        const relationships = xml.find(doc, 'Relationships');
        if (!relationships) return rels;
        for (const rel of xml.findAll(relationships, 'Relationship')) {
            rels.set(rel.attrs.Id, rel.attrs.Target);
        }
        return rels;
    }

    _readSharedStrings() {
        this.sharedStrings = [];
        if (!this.archive.has('xl/sharedStrings.xml')) return;
        const doc = xml.parse(this.archive.read("xl/sharedStrings.xml").toString("utf8"));
        const sst = xml.find(doc, 'sst');
        if (!sst) return;
        for (const si of xml.findAll(sst, 'si')) {
            this.sharedStrings.push(stringValue(si));
        }
    }

    _readStyles() {
        this.dateFormats = new Set();
        this.timedeltaFormats = new Set();
        if (!this.archive.has('xl/styles.xml')) return;

        const doc = xml.parse(this.archive.read("xl/styles.xml").toString("utf8"));
        const styleSheet = xml.find(doc, 'styleSheet');
        if (!styleSheet) return;

        const customFormats = new Map();
        const numFmts = xml.find(styleSheet, 'numFmts');
        if (numFmts) {
            for (const numFmt of xml.findAll(numFmts, 'numFmt')) {
                customFormats.set(parseInt(numFmt.attrs.numFmtId, 10), numFmt.attrs.formatCode);
            }
        }

        const cellXfs = xml.find(styleSheet, 'cellXfs');
        if (!cellXfs) return;
        xml.findAll(cellXfs, 'xf').forEach((xf, index) => {
            const numFmtId = parseInt(xf.attrs.numFmtId || '0', 10);
            const fmt = customFormats.has(numFmtId) ? customFormats.get(numFmtId) : BUILTIN_FORMATS[numFmtId];
            if (isDateFormat(fmt)) {
                this.dateFormats.add(index);
                if (isTimedeltaFormat(fmt)) this.timedeltaFormats.add(index);
            }
        });
    }

    get active() {
        return this.worksheet(this.activeTab);
    }

    worksheet(index) {
        if (index < 0 || index >= this.sheets.length) throw new IndexError('list index out of range');
        return new Worksheet(this, this.sheets[index]);
    }

    byName(name) {
        const index = this.sheetnames.indexOf(name);
        if (index === -1) throw new KeyError(`Worksheet ${name} does not exist.`);
        return this.worksheet(index);
    }
}

function stringValue(element) {
    // <si> may contain <t> or rich text runs.
    let text = '';
    const t = xml.find(element, 't');
    if (t) return xml.allText(t);
    for (const r of xml.findAll(element, 'r')) {
        const rt = xml.find(r, 't');
        if (rt) text += xml.allText(rt);
    }
    return text;
}

class Worksheet {
    constructor(workbook, sheet) {
        this.workbook = workbook;
        this.title = sheet.name;
        this.path = sheet.path;
        this._rows = null;
        this._dimensions = null;
        this._readDimensions();
    }

    _readDimensions() {
        const source = this.workbook.archive.read(this.path).toString('utf8');
        this.source = source;
        const m = /<dimension[^>]*ref="([^"]+)"/.exec(source);
        this.minColumn = 1;
        this.minRow = 1;
        this.maxColumn = null;
        this.maxRow = null;
        if (m) {
            const parts = m[1].split(':');
            const first = coordinateToTuple(parts[0]);
            const last = coordinateToTuple(parts[parts.length - 1]);
            if (first && last) {
                this.minRow = first[0];
                this.minColumn = first[1];
                this.maxRow = last[0];
                this.maxColumn = last[1];
            }
        }
    }

    resetDimensions() {
        this.maxRow = null;
        this.maxColumn = null;
    }

    calculateDimension(force = false) {
        if (this.maxColumn === null || this.maxRow === null) {
            if (!force) throw new ValueError('Worksheet is unsized, use calculate_dimension(force=True)');
            let maxCol = 0;
            let maxRow = 0;
            for (const row of this.parseRows()) {
                if (!row.cells.length) continue;
                maxCol = Math.max(maxCol, row.cells[row.cells.length - 1].column);
                maxRow = row.index;
            }
            this.maxRow = maxRow;
            this.maxColumn = maxCol;
        }
    }

    // openpyxl warns about the worksheet extensions it discards.
    _warnExtensions() {
        if (this._warnedExtensions) return;
        this._warnedExtensions = true;
        const re = /<(?:[a-zA-Z0-9]+:)?ext\b[^>]*\buri="([^"]*)"/g;
        let m;
        while ((m = re.exec(this.source)) !== null) {
            const extType = EXT_TYPES[m[1].toUpperCase()] || 'Unknown';
            warnings.warn(
                `${extType} extension is not supported and will be removed`,
                'UserWarning',
                OPENPYXL_EXT_WARNING
            );
        }
    }

    // Parses the sheet into rows of { index, cells: [{row, column, value}] }
    parseRows() {
        if (this._rows !== null) return this._rows;
        this._warnExtensions();

        const rows = [];
        let currentRow = null;
        let rowCounter = 0;
        let colCounter = 0;
        let cell = null;
        let inValue = false;
        let inFormula = false;
        let inInlineString = false;
        let valueText = '';
        let inlineText = '';
        let hasFormula = false;

        for (const token of xml.tokenize(this.source)) {
            if (token.type === 'start') {
                if (token.name === 'row') {
                    rowCounter = token.attrs.r ? parseInt(token.attrs.r, 10) : rowCounter + 1;
                    currentRow = { index: rowCounter, cells: [] };
                    colCounter = 0;
                } else if (token.name === 'c') {
                    cell = { attrs: token.attrs };
                    valueText = '';
                    inlineText = '';
                    hasFormula = false;
                } else if (token.name === 'v') {
                    inValue = true;
                } else if (token.name === 'f') {
                    inFormula = true;
                    hasFormula = true;
                } else if (token.name === 'is') {
                    inInlineString = true;
                }
            } else if (token.type === 'text') {
                if (inValue) valueText += token.text;
                else if (inInlineString) inlineText += token.text;
            } else if (token.type === 'end') {
                if (token.name === 'v') inValue = false;
                else if (token.name === 'f') inFormula = false;
                else if (token.name === 'is') inInlineString = false;
                else if (token.name === 'c') {
                    const parsed = this._parseCell(cell.attrs, valueText, inlineText, rowCounter, colCounter);
                    colCounter = parsed.column;
                    if (currentRow) currentRow.cells.push(parsed);
                    cell = null;
                } else if (token.name === 'row') {
                    if (currentRow) rows.push(currentRow);
                    currentRow = null;
                }
            }
        }

        this._rows = rows;
        return rows;
    }

    _parseCell(attrs, valueText, inlineText, rowCounter, colCounter) {
        let dataType = attrs.t || 'n';
        const coordinate = attrs.r;
        let styleId = attrs.s ? parseInt(attrs.s, 10) : 0;

        let value = dataType === 'inlineStr' ? null : valueText || null;

        let row;
        let column;
        if (coordinate) {
            const tuple = coordinateToTuple(coordinate);
            row = tuple[0];
            column = tuple[1];
        } else {
            column = colCounter + 1;
            row = rowCounter;
        }

        if (value !== null) {
            if (dataType === 'n') {
                value = castNumber(value);
                if (this.workbook.dateFormats.has(styleId)) {
                    dataType = 'd';
                    try {
                        value = fromExcel(value, this.workbook.epoch, this.workbook.timedeltaFormats.has(styleId));
                    } catch {
                        dataType = 'e';
                        value = '#VALUE!';
                    }
                }
            } else if (dataType === 's') {
                value = this.workbook.sharedStrings[parseInt(value, 10)];
            } else if (dataType === 'b') {
                value = Boolean(parseInt(value, 10));
            } else if (dataType === 'str') {
                dataType = 's';
            }
        } else if (dataType === 'inlineStr' && inlineText !== '') {
            dataType = 's';
            value = inlineText;
        }

        return { row, column, value, dataType, styleId };
    }

    // Mirrors ReadOnlyWorksheet._cells_by_row()
    *iterRows(minRow = 1, maxRow = null) {
        const maxCol = this.maxColumn;
        const limit = maxRow === null ? this.maxRow : maxRow;
        const emptyRow = maxCol === null ? [] : new Array(maxCol).fill(null);

        let counter = minRow;
        let idx = 1;

        for (const row of this.parseRows()) {
            idx = row.index;
            if (limit !== null && idx > limit) break;
            for (let i = counter; i < idx; i++) {
                counter += 1;
                yield emptyRow;
            }
            if (counter <= idx) {
                yield this._getRow(row, maxCol);
                counter += 1;
            }
        }

        if (limit !== null && limit < idx) {
            for (let i = counter; i < limit + 1; i++) yield emptyRow;
        }
    }

    _getRow(row, maxCol) {
        if (!row.cells.length && !maxCol) return [];
        const max = maxCol || row.cells[row.cells.length - 1].column;
        const newRow = new Array(max).fill(null);
        for (const cell of row.cells) {
            if (cell.column >= 1 && cell.column <= max) newRow[cell.column - 1] = cell.value;
        }
        return newRow;
    }
}

const NULL_TIME = new PyTime(0, 0, 0);

function normalizeDatetime(dt) {
    if (dt.microsecond === 0) return dt;
    const ms = dt.microsecond;
    if (ms < 1000) return new PyDateTime(dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second, 0);
    if (ms > 999000) {
        return new PyDateTime(dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second, 0).addMicroseconds(1000000n);
    }
    return dt;
}

function sheetNames(buffer) {
    return new Workbook(buffer).sheetnames;
}

// agate-excel's Table.from_xlsx()
function fromXLSX(buffer, {
    sheet = null,
    skipLines = 0,
    header = true,
    resetDimensions = null,
    rowLimit = null,
    columnTypes = null,
} = {}) {
    const book = new Workbook(buffer);

    const multiple = Array.isArray(sheet);
    const sheets = multiple ? sheet : [sheet];

    const tables = new Map();

    for (let s of sheets) {
        let worksheet;
        if (typeof s === 'string') worksheet = book.byName(s);
        else if (typeof s === 'number') worksheet = book.worksheet(s);
        else worksheet = book.active;

        let columnNames = null;
        let offset = 0;
        const rows = [];

        if (resetDimensions || (resetDimensions === null && worksheet.maxColumn === 1 && worksheet.maxRow === 1)) {
            worksheet.resetDimensions();
            worksheet.calculateDimension(true);
        }

        const allRows = [...worksheet.iterRows(1)];

        if (header) {
            const headerRow = allRows[skipLines] || [];
            columnNames = headerRow.map((value) => (value === null || value === undefined ? null : pyStr(value)));
            offset = 1;
        }

        let dataRows = allRows.slice(skipLines + offset);
        if (rowLimit !== null) dataRows = dataRows.slice(0, rowLimit + 1);

        for (const row of dataRows) {
            const values = row.map((value) => {
                if (value instanceof PyDateTime) {
                    if (
                        value.year === 1904 && value.month === 1 && value.day === 1
                    ) {
                        return normalizeTime(value.time());
                    }
                    if (value.hour === 0 && value.minute === 0 && value.second === 0 && value.microsecond === 0) {
                        return value.date();
                    }
                    return normalizeDatetime(value);
                }
                return value;
            });
            rows.push(values);
        }

        tables.set(worksheet.title, new Table(rows, columnNames, columnTypes));
    }

    if (multiple) return tables;
    return [...tables.values()][tables.size - 1];
}

function normalizeTime(time) {
    return time;
}

function pyStr(value) {
    if (typeof value === 'boolean') return value ? 'True' : 'False';
    if (value instanceof PyFloat) return value.toString();
    return String(value);
}

module.exports = { fromXLSX, sheetNames, Workbook, isDateFormat, fromExcel };
