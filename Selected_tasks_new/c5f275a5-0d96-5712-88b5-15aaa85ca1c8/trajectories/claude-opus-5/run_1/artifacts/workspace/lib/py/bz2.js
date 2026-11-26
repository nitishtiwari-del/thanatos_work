'use strict';
// A bzip2 decompressor, since Node has no built-in one.

const { PyError } = require('./errors.js');

class BitReader {
    constructor(buffer) {
        this.buffer = buffer;
        this.bytePos = 0;
        this.bitPos = 0;
    }

    readBit() {
        if (this.bytePos >= this.buffer.length) throw new EOFError('unexpected end of data');
        const bit = (this.buffer[this.bytePos] >> (7 - this.bitPos)) & 1;
        this.bitPos += 1;
        if (this.bitPos === 8) {
            this.bitPos = 0;
            this.bytePos += 1;
        }
        return bit;
    }

    readBits(count) {
        let value = 0;
        for (let i = 0; i < count; i++) value = value * 2 + this.readBit();
        return value;
    }

    get atEnd() {
        return this.bytePos >= this.buffer.length;
    }

    alignToByte() {
        if (this.bitPos !== 0) {
            this.bitPos = 0;
            this.bytePos += 1;
        }
    }
}

class EOFError extends PyError {
    constructor(msg) {
        super(msg);
        this.pyName = 'EOFError';
    }
}

class InvalidData extends PyError {
    constructor(msg = 'Invalid data stream') {
        super(msg);
        this.pyName = 'OSError';
    }
}

function decompress(buffer) {
    const chunks = [];
    let offset = 0;

    while (offset < buffer.length) {
        if (
            buffer.length - offset < 4 ||
            buffer[offset] !== 0x42 ||
            buffer[offset + 1] !== 0x5a ||
            buffer[offset + 2] !== 0x68
        ) {
            if (chunks.length) break; // trailing garbage after a complete stream
            throw new InvalidData('Invalid data stream');
        }
        const [data, consumed] = decompressStream(buffer.slice(offset));
        chunks.push(data);
        offset += consumed;
    }

    return Buffer.concat(chunks);
}

function decompressStream(buffer) {
    const reader = new BitReader(buffer);
    reader.readBits(24); // 'BZh'
    const level = reader.readBits(8) - 0x30;
    if (level < 1 || level > 9) throw new InvalidData('Invalid data stream');
    const blockSize = level * 100000;

    const out = [];

    for (;;) {
        const magicHi = reader.readBits(24);
        const magicLo = reader.readBits(24);
        if (magicHi === 0x314159 && magicLo === 0x265359) {
            out.push(decodeBlock(reader, blockSize));
        } else if (magicHi === 0x177245 && magicLo === 0x385090) {
            reader.readBits(32); // stream CRC
            reader.alignToByte();
            break;
        } else {
            throw new InvalidData('Invalid data stream');
        }
    }

    return [Buffer.concat(out), reader.bytePos];
}

function decodeBlock(reader, blockSize) {
    reader.readBits(32); // block CRC
    if (reader.readBit()) throw new InvalidData('Randomised blocks are not supported');
    const origPtr = reader.readBits(24);

    // Mapping table
    const used16 = reader.readBits(16);
    const symbolsUsed = [];
    for (let i = 0; i < 16; i++) {
        if (used16 & (1 << (15 - i))) {
            const bits = reader.readBits(16);
            for (let j = 0; j < 16; j++) {
                if (bits & (1 << (15 - j))) symbolsUsed.push(i * 16 + j);
            }
        }
    }

    const symbolCount = symbolsUsed.length + 2;
    const groupCount = reader.readBits(3);
    const selectorCount = reader.readBits(15);

    const selectorsMtf = [];
    for (let i = 0; i < selectorCount; i++) {
        let j = 0;
        while (reader.readBit()) {
            j += 1;
            if (j >= groupCount) throw new InvalidData('Invalid data stream');
        }
        selectorsMtf.push(j);
    }

    const groupTable = [];
    for (let i = 0; i < groupCount; i++) groupTable.push(i);
    const selectors = selectorsMtf.map((mtf) => {
        const value = groupTable.splice(mtf, 1)[0];
        groupTable.unshift(value);
        return value;
    });

    // Huffman tables
    const tables = [];
    for (let g = 0; g < groupCount; g++) {
        let length = reader.readBits(5);
        const lengths = [];
        for (let s = 0; s < symbolCount; s++) {
            for (;;) {
                if (length < 1 || length > 20) throw new InvalidData('Invalid data stream');
                if (!reader.readBit()) break;
                if (reader.readBit()) length -= 1;
                else length += 1;
            }
            lengths.push(length);
        }
        tables.push(buildHuffman(lengths));
    }

    // Decode the MTF/RLE2 symbol stream
    const EOB = symbolCount - 1;
    const bwt = Buffer.alloc(blockSize);
    let bwtLength = 0;
    const mtf = symbolsUsed.slice();
    let groupIndex = -1;
    let groupPos = 0;
    let table = null;
    let runLength = 0;
    let runBit = 0;
    const counts = new Array(256).fill(0);

    const nextSymbol = () => {
        if (groupPos === 0) {
            groupIndex += 1;
            if (groupIndex >= selectors.length) throw new InvalidData('Invalid data stream');
            groupPos = 50;
            table = tables[selectors[groupIndex]];
        }
        groupPos -= 1;
        return decodeSymbol(reader, table);
    };

    for (;;) {
        const symbol = nextSymbol();

        if (symbol <= 1) {
            runLength += (symbol + 1) << runBit;
            runBit += 1;
            continue;
        }

        if (runLength > 0) {
            const value = mtf[0];
            counts[value] += runLength;
            bwt.fill(value, bwtLength, bwtLength + runLength);
            bwtLength += runLength;
            runLength = 0;
            runBit = 0;
        }

        if (symbol === EOB) break;

        const value = mtf.splice(symbol - 1, 1)[0];
        mtf.unshift(value);
        counts[value] += 1;
        bwt[bwtLength] = value;
        bwtLength += 1;
    }

    // Inverse Burrows-Wheeler transform
    const totals = new Array(256).fill(0);
    let sum = 0;
    for (let i = 0; i < 256; i++) {
        totals[i] = sum;
        sum += counts[i];
    }

    const next = new Int32Array(bwtLength);
    const positions = totals.slice();
    for (let i = 0; i < bwtLength; i++) {
        const value = bwt[i];
        next[positions[value]] = i;
        positions[value] += 1;
    }

    const decoded = Buffer.alloc(bwtLength);
    let pointer = next[origPtr];
    for (let i = 0; i < bwtLength; i++) {
        decoded[i] = bwt[pointer];
        pointer = next[pointer];
    }

    // Final run-length decoding
    const result = [];
    let i = 0;
    while (i < bwtLength) {
        const value = decoded[i];
        let run = 1;
        while (run < 4 && i + run < bwtLength && decoded[i + run] === value) run += 1;
        if (run === 4) {
            const extra = decoded[i + 4];
            const chunk = Buffer.alloc(4 + extra, value);
            result.push(chunk);
            i += 5;
        } else {
            result.push(Buffer.alloc(run, value));
            i += run;
        }
    }

    return Buffer.concat(result);
}

function buildHuffman(lengths) {
    const maxLength = Math.max(...lengths);
    const minLength = Math.min(...lengths);

    const limit = new Array(maxLength + 2).fill(0);
    const base = new Array(maxLength + 2).fill(0);
    const permute = [];

    for (let length = minLength; length <= maxLength; length++) {
        for (let symbol = 0; symbol < lengths.length; symbol++) {
            if (lengths[symbol] === length) permute.push(symbol);
        }
    }

    const count = new Array(maxLength + 2).fill(0);
    for (const length of lengths) count[length] += 1;

    let code = 0;
    let total = 0;
    for (let length = minLength; length <= maxLength; length++) {
        total += count[length];
        code += count[length];
        limit[length] = code - 1;
        code <<= 1;
        base[length + 1] = code - total;
    }

    return { limit, base, permute, minLength, maxLength };
}

function decodeSymbol(reader, table) {
    let length = table.minLength;
    let code = reader.readBits(length);
    while (length <= table.maxLength) {
        if (code <= table.limit[length]) {
            const index = code - table.base[length];
            if (index < 0 || index >= table.permute.length) throw new InvalidData('Invalid data stream');
            return table.permute[index];
        }
        code = (code << 1) | reader.readBit();
        length += 1;
    }
    throw new InvalidData('Invalid data stream');
}

module.exports = { decompress };
