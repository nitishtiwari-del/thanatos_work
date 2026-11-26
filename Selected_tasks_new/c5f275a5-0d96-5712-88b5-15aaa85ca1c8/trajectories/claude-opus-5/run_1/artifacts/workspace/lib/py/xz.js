'use strict';
// An xz (LZMA2) decompressor, since Node has no built-in one.

const { PyError } = require('./errors.js');

class LZMAError extends PyError {
    constructor(msg) {
        super(msg);
        this.pyName = 'LZMAError';
    }
}

const XZ_MAGIC = [0xfd, 0x37, 0x7a, 0x58, 0x5a, 0x00];
const CHECK_SIZES = { 0: 0, 1: 4, 2: 4, 3: 4, 4: 8, 5: 8, 6: 8, 10: 32, 11: 32, 12: 32 };

function decompress(buffer) {
    const chunks = [];
    let offset = 0;

    while (offset < buffer.length) {
        // Streams may be padded with zero bytes to a multiple of four.
        while (offset < buffer.length && buffer[offset] === 0) offset += 1;
        if (offset >= buffer.length) break;

        const [data, consumed] = decompressStream(buffer, offset);
        chunks.push(data);
        offset += consumed;
    }

    if (!chunks.length) throw new LZMAError('Input format not supported by decoder');

    return Buffer.concat(chunks);
}

function decompressStream(buffer, start) {
    for (let i = 0; i < XZ_MAGIC.length; i++) {
        if (buffer[start + i] !== XZ_MAGIC[i]) {
            throw new LZMAError('Input format not supported by decoder');
        }
    }

    const flags = buffer.readUInt16BE(start + 6);
    const checkType = flags & 0x0f;
    const checkSize = CHECK_SIZES[checkType];
    if (checkSize === undefined) throw new LZMAError('Input format not supported by decoder');

    let offset = start + 12;
    const out = [];

    for (;;) {
        const headerSizeByte = buffer[offset];
        if (headerSizeByte === undefined) throw new LZMAError('Compressed data ended before the end-of-stream marker');
        if (headerSizeByte === 0) {
            // Index
            offset += 1;
            const index = readIndex(buffer, offset);
            offset = index.offset;
            // Pad to a multiple of four, then the CRC32 of the index.
            while ((offset - start) % 4 !== 0) offset += 1;
            offset += 4;
            // Stream footer
            offset += 12;
            break;
        }

        const headerSize = (headerSizeByte + 1) * 4;
        const header = buffer.slice(offset, offset + headerSize);
        const block = parseBlockHeader(header);
        offset += headerSize;

        const dataStart = offset;
        const result = lzma2Decode(buffer, dataStart, block.dictSize);
        out.push(result.data);
        let compressedSize = result.offset - dataStart;
        offset = result.offset;

        // Block padding to a multiple of four, then the check.
        while ((offset - start) % 4 !== 0) offset += 1;
        offset += checkSize;
    }

    return [Buffer.concat(out), offset - start];
}

function parseBlockHeader(header) {
    let pos = 1;
    const flags = header[pos];
    pos += 1;
    const filterCount = (flags & 0x03) + 1;
    const hasCompressedSize = Boolean(flags & 0x40);
    const hasUncompressedSize = Boolean(flags & 0x80);

    if (hasCompressedSize) {
        const v = readVarint(header, pos);
        pos = v.offset;
    }
    if (hasUncompressedSize) {
        const v = readVarint(header, pos);
        pos = v.offset;
    }

    let dictSize = 1 << 23;
    for (let i = 0; i < filterCount; i++) {
        const id = readVarint(header, pos);
        pos = id.offset;
        const size = readVarint(header, pos);
        pos = size.offset;
        const props = header.slice(pos, pos + Number(size.value));
        pos += Number(size.value);

        if (id.value === 0x21n) {
            const bits = props[0] & 0x3f;
            if (bits > 40) throw new LZMAError('Corrupt input data');
            dictSize = bits === 40 ? 0xffffffff : (2 | (bits & 1)) << (bits / 2 + 11);
        } else {
            throw new LZMAError('Input format not supported by decoder');
        }
    }

    return { dictSize };
}

function readVarint(buffer, offset) {
    let value = 0n;
    let shift = 0n;
    for (;;) {
        const byte = buffer[offset];
        offset += 1;
        value |= BigInt(byte & 0x7f) << shift;
        if ((byte & 0x80) === 0) break;
        shift += 7n;
    }
    return { value, offset };
}

function readIndex(buffer, offset) {
    const count = readVarint(buffer, offset);
    offset = count.offset;
    for (let i = 0; i < Number(count.value); i++) {
        const unpadded = readVarint(buffer, offset);
        offset = unpadded.offset;
        const uncompressed = readVarint(buffer, offset);
        offset = uncompressed.offset;
    }
    return { offset };
}

// --- LZMA2 -----------------------------------------------------------------

class OutWindow {
    constructor() {
        this.chunks = [];
        this.buffer = Buffer.alloc(1 << 16);
        this.length = 0;
        this.total = 0;
    }

    _ensure(extra) {
        if (this.length + extra <= this.buffer.length) return;
        let size = this.buffer.length * 2;
        while (this.length + extra > size) size *= 2;
        const next = Buffer.alloc(size);
        this.buffer.copy(next, 0, 0, this.length);
        this.buffer = next;
    }

    putByte(byte) {
        this._ensure(1);
        this.buffer[this.length] = byte;
        this.length += 1;
    }

    copyMatch(distance, length) {
        if (distance > this.length) throw new LZMAError('Corrupt input data');
        this._ensure(length);
        let src = this.length - distance;
        for (let i = 0; i < length; i++) {
            this.buffer[this.length] = this.buffer[src];
            this.length += 1;
            src += 1;
        }
    }

    getByte(distance) {
        return this.buffer[this.length - distance];
    }

    toBuffer() {
        return this.buffer.slice(0, this.length);
    }
}

class RangeDecoder {
    constructor(buffer, offset, end) {
        this.buffer = buffer;
        this.offset = offset;
        this.end = end;
        this.code = 0;
        this.range = 0xffffffff;
        this.offset += 1; // the first byte is ignored
        for (let i = 0; i < 4; i++) {
            this.code = ((this.code << 8) | this.nextByte()) >>> 0;
        }
    }

    nextByte() {
        if (this.offset >= this.end) return 0;
        const byte = this.buffer[this.offset];
        this.offset += 1;
        return byte;
    }

    normalize() {
        if (this.range < 0x1000000) {
            this.range = (this.range << 8) >>> 0;
            this.code = ((this.code << 8) | this.nextByte()) >>> 0;
        }
    }

    decodeBit(probs, index) {
        const prob = probs[index];
        const bound = (this.range >>> 11) * prob;
        let symbol;
        if ((this.code >>> 0) < bound) {
            probs[index] = prob + ((2048 - prob) >>> 5);
            this.range = bound;
            symbol = 0;
        } else {
            probs[index] = prob - (prob >>> 5);
            this.code = (this.code - bound) >>> 0;
            this.range = (this.range - bound) >>> 0;
            symbol = 1;
        }
        this.normalize();
        return symbol;
    }

    decodeBitTree(probs, numBits) {
        let m = 1;
        for (let i = 0; i < numBits; i++) m = (m << 1) | this.decodeBit(probs, m);
        return m - (1 << numBits);
    }

    decodeBitTreeReverse(probs, offset, numBits) {
        let m = 1;
        let symbol = 0;
        for (let i = 0; i < numBits; i++) {
            const bit = this.decodeBit(probs, offset + m);
            m = (m << 1) | bit;
            symbol |= bit << i;
        }
        return symbol;
    }

    decodeDirectBits(numBits) {
        let result = 0;
        for (let i = 0; i < numBits; i++) {
            this.range = this.range >>> 1;
            this.code = (this.code - this.range) >>> 0;
            const t = 0 - (this.code >>> 31);
            this.code = (this.code + (this.range & t)) >>> 0;
            this.normalize();
            result = ((result << 1) + t + 1) >>> 0;
        }
        return result;
    }
}

function createProbs(size) {
    return new Uint16Array(size).fill(1024);
}

class LZMADecoder {
    constructor(window) {
        this.window = window;
        this.reset(0, 0, 0);
    }

    setProps(lc, lp, pb) {
        this.lc = lc;
        this.lp = lp;
        this.pb = pb;
    }

    reset(lc, lp, pb) {
        this.lc = lc;
        this.lp = lp;
        this.pb = pb;
        this.resetState();
    }

    resetState() {
        this.state = 0;
        this.rep0 = 0;
        this.rep1 = 0;
        this.rep2 = 0;
        this.rep3 = 0;
        this.literalProbs = createProbs(0x300 << (this.lc + this.lp));
        this.isMatch = createProbs(12 << 4);
        this.isRep = createProbs(12);
        this.isRepG0 = createProbs(12);
        this.isRepG1 = createProbs(12);
        this.isRepG2 = createProbs(12);
        this.isRep0Long = createProbs(12 << 4);
        this.posSlotDecoder = [createProbs(64), createProbs(64), createProbs(64), createProbs(64)];
        this.posDecoders = createProbs(115);
        this.alignDecoder = createProbs(16);
        this.lenChoice = createProbs(2);
        this.lenLow = createProbs(16 << 3);
        this.lenMid = createProbs(16 << 3);
        this.lenHigh = createProbs(256);
        this.repLenChoice = createProbs(2);
        this.repLenLow = createProbs(16 << 3);
        this.repLenMid = createProbs(16 << 3);
        this.repLenHigh = createProbs(256);
    }

    decodeLength(rc, choice, low, mid, high, posState) {
        if (rc.decodeBit(choice, 0) === 0) {
            return rc.decodeBitTree(low.subarray(posState << 3, (posState << 3) + 8), 3);
        }
        if (rc.decodeBit(choice, 1) === 0) {
            return 8 + rc.decodeBitTree(mid.subarray(posState << 3, (posState << 3) + 8), 3);
        }
        return 16 + rc.decodeBitTree(high, 8);
    }

    decodeDistance(rc, length) {
        let lenState = length;
        if (lenState > 3) lenState = 3;

        const posSlot = rc.decodeBitTree(this.posSlotDecoder[lenState], 6);
        if (posSlot < 4) return posSlot;

        const numDirectBits = (posSlot >> 1) - 1;
        let dist = (2 | (posSlot & 1)) << numDirectBits;

        if (posSlot < 14) {
            dist += reverseDecode(this.posDecoders, dist - posSlot, rc, numDirectBits);
        } else {
            dist += rc.decodeDirectBits(numDirectBits - 4) * 16;
            dist += rc.decodeBitTreeReverse(this.alignDecoder, 0, 4);
        }
        return dist >>> 0;
    }

    decodeChunk(rc, uncompressedSize) {
        const window = this.window;
        const target = window.length + uncompressedSize;

        while (window.length < target) {
            const posState = window.length & ((1 << this.pb) - 1);

            if (rc.decodeBit(this.isMatch, (this.state << 4) + posState) === 0) {
                const prevByte = window.length === 0 ? 0 : window.getByte(1);
                const litState =
                    ((window.length & ((1 << this.lp) - 1)) << this.lc) + (prevByte >> (8 - this.lc));
                const probs = this.literalProbs.subarray(0x300 * litState, 0x300 * (litState + 1));

                let symbol = 1;
                if (this.state >= 7) {
                    let matchByte = window.getByte(this.rep0 + 1);
                    do {
                        const matchBit = (matchByte >> 7) & 1;
                        matchByte = (matchByte << 1) & 0xff;
                        const bit = rc.decodeBit(probs, ((1 + matchBit) << 8) + symbol);
                        symbol = (symbol << 1) | bit;
                        if (matchBit !== bit) break;
                    } while (symbol < 0x100);
                }
                while (symbol < 0x100) {
                    symbol = (symbol << 1) | rc.decodeBit(probs, symbol);
                }

                window.putByte(symbol & 0xff);
                this.state = this.state < 4 ? 0 : this.state < 10 ? this.state - 3 : this.state - 6;
                continue;
            }

            let length;
            if (rc.decodeBit(this.isRep, this.state) !== 0) {
                if (window.length === 0) throw new LZMAError('Corrupt input data');
                if (rc.decodeBit(this.isRepG0, this.state) === 0) {
                    if (rc.decodeBit(this.isRep0Long, (this.state << 4) + posState) === 0) {
                        this.state = this.state < 7 ? 9 : 11;
                        window.copyMatch(this.rep0 + 1, 1);
                        continue;
                    }
                } else {
                    let dist;
                    if (rc.decodeBit(this.isRepG1, this.state) === 0) {
                        dist = this.rep1;
                    } else {
                        if (rc.decodeBit(this.isRepG2, this.state) === 0) {
                            dist = this.rep2;
                        } else {
                            dist = this.rep3;
                            this.rep3 = this.rep2;
                        }
                        this.rep2 = this.rep1;
                    }
                    this.rep1 = this.rep0;
                    this.rep0 = dist;
                }
                length = this.decodeLength(rc, this.repLenChoice, this.repLenLow, this.repLenMid, this.repLenHigh, posState) + 2;
                this.state = this.state < 7 ? 8 : 11;
            } else {
                this.rep3 = this.rep2;
                this.rep2 = this.rep1;
                this.rep1 = this.rep0;
                const len = this.decodeLength(rc, this.lenChoice, this.lenLow, this.lenMid, this.lenHigh, posState);
                this.state = this.state < 7 ? 7 : 10;
                this.rep0 = this.decodeDistance(rc, len);
                if (this.rep0 === 0xffffffff) throw new LZMAError('Corrupt input data');
                length = len + 2;
            }

            window.copyMatch(this.rep0 + 1, length);
        }
    }
}

function reverseDecode(probs, offset, rc, numBits) {
    let m = 1;
    let symbol = 0;
    for (let i = 0; i < numBits; i++) {
        const bit = rc.decodeBit(probs, offset + m);
        m = (m << 1) | bit;
        symbol |= bit << i;
    }
    return symbol;
}

// Decodes an LZMA2 stream, returning the data and the offset after it.
function lzma2Decode(buffer, offset, dictSize) {
    const window = new OutWindow();
    const decoder = new LZMADecoder(window);
    let needInitProp = true;
    let needInitState = true;

    for (;;) {
        const control = buffer[offset];
        offset += 1;

        if (control === 0) break;

        if (control < 3) {
            // Uncompressed chunk: 1 = dictionary reset, 2 = no reset
            const size = buffer.readUInt16BE(offset) + 1;
            offset += 2;
            for (let i = 0; i < size; i++) window.putByte(buffer[offset + i]);
            offset += size;
            needInitState = true;
            continue;
        }

        if (control < 0x80) throw new LZMAError('Corrupt input data');

        const unpackSize = (((control & 0x1f) << 16) | buffer.readUInt16BE(offset)) + 1;
        offset += 2;
        const packSize = buffer.readUInt16BE(offset) + 1;
        offset += 2;

        const mode = (control >> 5) & 0x3;
        if (mode >= 2) {
            const props = buffer[offset];
            offset += 1;
            if (props >= 9 * 5 * 5) throw new LZMAError('Corrupt input data');
            const lc = props % 9;
            const remainder = Math.floor(props / 9);
            const lp = remainder % 5;
            const pb = Math.floor(remainder / 5);
            decoder.reset(lc, lp, pb);
            needInitProp = false;
            needInitState = false;
        } else if (mode === 1 || needInitState) {
            decoder.resetState();
            needInitState = false;
        }

        const rc = new RangeDecoder(buffer, offset, offset + packSize);
        decoder.decodeChunk(rc, unpackSize);
        offset += packSize;
    }

    return { data: window.toBuffer(), offset };
}

module.exports = { decompress };
