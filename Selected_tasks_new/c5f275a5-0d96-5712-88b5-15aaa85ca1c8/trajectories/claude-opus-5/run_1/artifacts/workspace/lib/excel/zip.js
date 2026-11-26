'use strict';
// Just enough of the ZIP format to read XLSX files.

const zlib = require('node:zlib');
const { PyError } = require('../py/errors.js');

class BadZipFile extends PyError {
    constructor(msg) {
        super(msg);
        this.pyName = 'BadZipFile';
    }
}

function readZip(buffer) {
    const eocdOffset = findEndOfCentralDirectory(buffer);
    if (eocdOffset === -1) {
        throw new BadZipFile('File is not a zip file');
    }

    const entryCount = buffer.readUInt16LE(eocdOffset + 10);
    let offset = buffer.readUInt32LE(eocdOffset + 16);

    const entries = new Map();

    for (let i = 0; i < entryCount; i++) {
        if (buffer.readUInt32LE(offset) !== 0x02014b50) throw new BadZipFile('Bad central directory signature');

        const compressionMethod = buffer.readUInt16LE(offset + 10);
        const compressedSize = buffer.readUInt32LE(offset + 20);
        const uncompressedSize = buffer.readUInt32LE(offset + 24);
        const nameLength = buffer.readUInt16LE(offset + 28);
        const extraLength = buffer.readUInt16LE(offset + 30);
        const commentLength = buffer.readUInt16LE(offset + 32);
        const localHeaderOffset = buffer.readUInt32LE(offset + 42);
        const name = buffer.slice(offset + 46, offset + 46 + nameLength).toString('utf8');

        entries.set(name, { compressionMethod, compressedSize, uncompressedSize, localHeaderOffset });

        offset += 46 + nameLength + extraLength + commentLength;
    }

    return {
        names: [...entries.keys()],
        has(name) {
            return entries.has(name);
        },
        read(name) {
            const entry = entries.get(name);
            if (entry === undefined) throw new PyError(`There is no item named '${name}' in the archive`, 'KeyError');

            const local = entry.localHeaderOffset;
            if (buffer.readUInt32LE(local) !== 0x04034b50) throw new BadZipFile('Bad local header signature');
            const nameLength = buffer.readUInt16LE(local + 26);
            const extraLength = buffer.readUInt16LE(local + 28);
            const dataStart = local + 30 + nameLength + extraLength;
            const data = buffer.slice(dataStart, dataStart + entry.compressedSize);

            if (entry.compressionMethod === 0) return data;
            if (entry.compressionMethod === 8) return zlib.inflateRawSync(data);
            throw new BadZipFile(`compression type ${entry.compressionMethod} is not supported`);
        },
    };
}

function findEndOfCentralDirectory(buffer) {
    const minimum = Math.max(0, buffer.length - 66000);
    for (let i = buffer.length - 22; i >= minimum; i--) {
        if (buffer.readUInt32LE(i) === 0x06054b50) return i;
    }
    return -1;
}

module.exports = { readZip, BadZipFile };
