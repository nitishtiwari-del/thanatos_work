'use strict';
// Reading streams out of OLE2 compound documents (the container of XLS files).

const { PyError } = require('../py/errors.js');

const SIGNATURE = [0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1];

class OleError extends PyError {
    constructor(msg) {
        super(msg);
        this.pyName = 'CompDocError';
    }
}

class OleFile {
    constructor(buffer) {
        for (let i = 0; i < SIGNATURE.length; i++) {
            if (buffer[i] !== SIGNATURE[i]) throw new OleError('Not an OLE2 compound document');
        }

        this.buffer = buffer;
        this.sectorSize = 1 << buffer.readUInt16LE(30);
        this.miniSectorSize = 1 << buffer.readUInt16LE(32);
        this.miniStreamCutoff = buffer.readUInt32LE(56);

        const fatSectorCount = buffer.readUInt32LE(44);
        const directoryStart = buffer.readUInt32LE(48);
        const miniFatStart = buffer.readUInt32LE(60);
        const difatStart = buffer.readUInt32LE(68);
        const difatCount = buffer.readUInt32LE(72);

        this.fat = this._readFat(fatSectorCount, difatStart, difatCount);
        this.directory = this._readDirectory(directoryStart);
        this.miniFat = this._readChainValues(miniFatStart);
        const root = this.directory[0];
        this.miniStream = root ? this._readStream(root.startSector, root.size, false) : Buffer.alloc(0);
    }

    _sectorOffset(sector) {
        return (sector + 1) * this.sectorSize;
    }

    _readFat(fatSectorCount, difatStart, difatCount) {
        const sectors = [];
        for (let i = 0; i < 109 && i < fatSectorCount; i++) {
            sectors.push(this.buffer.readUInt32LE(76 + i * 4));
        }

        let difatSector = difatStart;
        let remaining = difatCount;
        while (remaining > 0 && difatSector !== 0xfffffffe && difatSector !== 0xffffffff) {
            const offset = this._sectorOffset(difatSector);
            const entries = this.sectorSize / 4 - 1;
            for (let i = 0; i < entries; i++) {
                const value = this.buffer.readUInt32LE(offset + i * 4);
                if (value !== 0xffffffff) sectors.push(value);
            }
            difatSector = this.buffer.readUInt32LE(offset + entries * 4);
            remaining -= 1;
        }

        const fat = [];
        for (const sector of sectors) {
            const offset = this._sectorOffset(sector);
            for (let i = 0; i < this.sectorSize / 4; i++) {
                fat.push(this.buffer.readUInt32LE(offset + i * 4));
            }
        }
        return fat;
    }

    _readChainValues(start) {
        const data = this._readStream(start, null, false);
        const values = [];
        for (let i = 0; i + 4 <= data.length; i += 4) values.push(data.readUInt32LE(i));
        return values;
    }

    _readStream(start, size, mini) {
        const chunks = [];
        let sector = start;
        const fat = mini ? this.miniFat : this.fat;
        const sectorSize = mini ? this.miniSectorSize : this.sectorSize;
        let guard = 0;

        while (sector !== 0xfffffffe && sector !== 0xffffffff && sector !== undefined) {
            if (guard++ > 1000000) throw new OleError('Corrupt OLE2 sector chain');
            const offset = mini ? sector * sectorSize : this._sectorOffset(sector);
            chunks.push(
                mini
                    ? this.miniStream.slice(offset, offset + sectorSize)
                    : this.buffer.slice(offset, offset + sectorSize)
            );
            sector = fat[sector];
        }

        const data = Buffer.concat(chunks);
        return size === null || size === undefined ? data : data.slice(0, size);
    }

    _readDirectory(start) {
        const data = this._readStream(start, null, false);
        const entries = [];
        for (let offset = 0; offset + 128 <= data.length; offset += 128) {
            const nameLength = data.readUInt16LE(offset + 64);
            let name = '';
            for (let i = 0; i + 1 < Math.max(0, nameLength - 2); i += 2) {
                name += String.fromCharCode(data.readUInt16LE(offset + i));
            }
            entries.push({
                name,
                type: data[offset + 66],
                startSector: data.readUInt32LE(offset + 116),
                size: data.readUInt32LE(offset + 120),
            });
        }
        return entries;
    }

    exists(name) {
        return this.directory.some((entry) => entry.name === name && entry.type === 2);
    }

    openStream(name) {
        const entry = this.directory.find((e) => e.name === name && e.type === 2);
        if (!entry) throw new OleError(`No stream named ${name}`);
        const mini = entry.size < this.miniStreamCutoff;
        return this._readStream(entry.startSector, entry.size, mini);
    }
}

module.exports = { OleFile, OleError };
