'use strict';

const { CSVKitUtility, launch, defaultStrDecimal, matchColumnIdentifier } = require('../cli.js');
const { Table } = require('../agate/table.js');
const agateCsv = require('../agate/csv.js');
const argparse = require('../py/argparse.js');
const json = require('../py/json.js');
const { Decimal } = require('../py/decimal.js');
const { pyFloat, PyFloat } = require('../py/float.js');
const { TypeError_, ValueError, StopIteration_, pyRepr } = require('../py/errors.js');

class CSVJSON extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument(['-i', '--indent'], {
            dest: 'indent',
            type: argparse.pyInt,
            help: 'Indent the output JSON this many spaces. Disabled by default.',
        });
        this.argparser.addArgument(['-k', '--key'], {
            dest: 'key',
            help:
                'Output JSON as an object keyed by a given column, KEY, rather than as an array. All column values ' +
                'must be unique. If --lat and --lon are specified, this column is used as the GeoJSON Feature ID.',
        });
        this.argparser.addArgument(['--lat'], {
            dest: 'lat',
            help:
                'A column index or name containing a latitude. Output will be GeoJSON instead of JSON. ' +
                'Requires --lon.',
        });
        this.argparser.addArgument(['--lon'], {
            dest: 'lon',
            help:
                'A column index or name containing a longitude. Output will be GeoJSON instead of JSON. ' +
                'Requires --lat.',
        });
        this.argparser.addArgument(['--type'], {
            dest: 'type',
            help:
                'A column index or name containing a GeoJSON type. Output will be GeoJSON instead of JSON. ' +
                'Requires --lat and --lon.',
        });
        this.argparser.addArgument(['--geometry'], {
            dest: 'geometry',
            help:
                'A column index or name containing a GeoJSON geometry. Output will be GeoJSON instead of JSON. ' +
                'Requires --lat and --lon.',
        });
        this.argparser.addArgument(['--crs'], {
            dest: 'crs',
            help: 'A coordinate reference system string to be included with GeoJSON output. Requires --lat and --lon.',
        });
        this.argparser.addArgument(['--no-bbox'], {
            dest: 'no_bbox',
            action: 'store_true',
            help: 'Disable the calculation of a bounding box.',
        });
        this.argparser.addArgument(['--stream'], {
            dest: 'streamOutput',
            action: 'store_true',
            help: 'Output JSON as a stream of newline-separated objects, rather than an as an array.',
        });
        this.argparser.addArgument(['-y', '--snifflimit'], {
            dest: 'sniff_limit',
            type: argparse.pyInt,
            default: 1024,
            help:
                'Limit CSV dialect sniffing to the specified number of bytes. ' +
                'Specify "0" to disable sniffing entirely, or "-1" to sniff the entire file.',
        });
        this.argparser.addArgument(['-I', '--no-inference'], {
            dest: 'no_inference',
            action: 'store_true',
            help:
                'Disable type inference (and --locale, --date-format, --datetime-format, --no-leading-zeroes) ' +
                'when parsing the input.',
        });
    }

    main() {
        if (this.args.lat && !this.args.lon) this.argparser.error('--lon is required whenever --lat is specified.');
        if (this.args.lon && !this.args.lat) this.argparser.error('--lat is required whenever --lon is specified.');

        if (this.args.crs && !this.args.lat) {
            this.argparser.error('--crs is only allowed when --lat and --lon are also specified.');
        }
        if (this.args.type && !this.args.lat) {
            this.argparser.error('--type is only allowed when --lat and --lon are also specified.');
        }
        if (this.args.geometry && !this.args.lat) {
            this.argparser.error('--geometry is only allowed when --lat and --lon are also specified.');
        }

        if (this.args.key && this.args.streamOutput && !(this.args.lat && this.args.lon)) {
            this.argparser.error('--key is only allowed with --stream when --lat and --lon are also specified.');
        }

        this.jsonKwargs = { indent: this.args.indent };

        if (this.canStream()) {
            if (this.additionalInputExpected()) {
                this.errorFile.write('No input file or piped data provided. Waiting for standard input:\n');
            }

            if (this.isGeo()) this.streamingOutputNdgeojson();
            else this.streamingOutputNdjson();
        } else {
            if (this.additionalInputExpected()) {
                this.argparser.error('You must provide an input file or piped data.');
            }

            if (this.isGeo()) this.outputGeojson();
            else this.outputJson();
        }
    }

    dumpJson(data, newline = false) {
        this.outputFile.write(
            json.dumps(data, { ensureAscii: false, defaultFn: defaultStrDecimal, indent: this.jsonKwargs.indent })
        );
        if (newline) this.outputFile.write('\n');
    }

    canStream() {
        return (
            this.args.streamOutput &&
            this.args.no_inference &&
            this.args.sniff_limit === 0 &&
            !this.args.skip_lines
        );
    }

    isGeo() {
        return Boolean(this.args.lat && this.args.lon);
    }

    readCsvToTable() {
        const sniffLimit = this.args.sniff_limit === -1 ? null : this.args.sniff_limit;
        return Table.fromCSV(this.inputFile, {
            skipLines: this.args.skip_lines,
            sniffLimit,
            columnTypes: this.getColumnTypes(),
            ...this.readerKwargs,
        });
    }

    outputJson() {
        this.readCsvToTable().toJSON(this.outputFile, {
            key: this.args.key,
            newline: this.args.streamOutput,
            indent: this.args.indent,
        });
    }

    outputGeojson() {
        const table = this.readCsvToTable();
        const generator = new GeoJsonGenerator(this.args, table.columnNames);

        if (this.args.streamOutput) {
            for (const row of table.rows) {
                this.dumpJson(generator.featureForRow(row), true);
            }
        } else {
            this.dumpJson(generator.generateFeatureCollection(table));
        }
    }

    streamingOutputNdjson() {
        const rows = new agateCsv.Reader(this.inputFile, this.readerKwargs);
        const columnNames = rows.nextRow();
        if (columnNames === null) throw new StopIteration_('');

        let row;
        while ((row = rows.nextRow()) !== null) {
            const data = new Map();
            columnNames.forEach((column, i) => {
                data.set(column, i < row.length ? row[i] : null);
            });
            this.dumpJson(data, true);
        }
    }

    streamingOutputNdgeojson() {
        const rows = new agateCsv.Reader(this.inputFile, this.readerKwargs);
        const columnNames = rows.nextRow();
        if (columnNames === null) throw new StopIteration_('');
        const generator = new GeoJsonGenerator(this.args, columnNames);

        let row;
        while ((row = rows.nextRow()) !== null) {
            this.dumpJson(generator.featureForRow(row), true);
        }
    }
}

class GeoJsonGenerator {
    constructor(args, columnNames) {
        this.args = args;
        this.columnNames = columnNames;

        this.latColumn = matchColumnIdentifier(columnNames, args.lat, args.zero_based ? 1 : 0);
        this.lonColumn = matchColumnIdentifier(columnNames, args.lon, args.zero_based ? 1 : 0);

        this.typeColumn = args.type ? matchColumnIdentifier(columnNames, args.type, args.zero_based ? 1 : 0) : null;
        this.geometryColumn = args.geometry
            ? matchColumnIdentifier(columnNames, args.geometry, args.zero_based ? 1 : 0)
            : null;
        this.idColumn = args.key ? matchColumnIdentifier(columnNames, args.key, args.zero_based ? 1 : 0) : null;
    }

    generateFeatureCollection(table) {
        const features = [];
        const bounds = new GeoJsonBounds();

        for (const row of table.rows) {
            const feature = this.featureForRow(row);
            if (!this.args.no_bbox) bounds.addFeature(feature);
            features.push(feature);
        }

        const items = new Map();
        items.set('type', 'FeatureCollection');
        if (!this.args.no_bbox) items.set('bbox', bounds.bbox());
        items.set('features', features);

        if (this.args.crs) {
            const crs = new Map();
            crs.set('type', 'name');
            crs.set('properties', new Map([['name', this.args.crs]]));
            items.set('crs', crs);
        }

        return items;
    }

    featureForRow(row) {
        const feature = new Map();
        feature.set('type', 'Feature');
        const properties = new Map();
        feature.set('properties', properties);

        row.forEach((c, i) => {
            if (c === null || c === undefined) return;
            if (i === this.typeColumn || i === this.latColumn || i === this.lonColumn || i === this.geometryColumn) {
                return;
            }
            if (i === this.idColumn) {
                feature.set('id', c);
            } else if (truthy(c)) {
                properties.set(this.columnNames[i], c);
            }
        });

        feature.set('geometry', this.geometryForRow(row));

        return feature;
    }

    geometryForRow(row) {
        let lat = null;
        let lon = null;

        if (this.geometryColumn !== null) {
            return json.loads(row[this.geometryColumn], { parseFloatAsDecimal: false });
        }

        if (this.latColumn !== null && this.lonColumn !== null) {
            try {
                lon = toFloat(row[this.lonColumn]);
                lat = toFloat(row[this.latColumn]);
            } catch (err) {
                if (err.pyName !== 'ValueError') throw err;
                lon = null;
                lat = null;
            }
        }

        if (Number(lon) && Number(lat)) {
            const geometry = new Map();
            geometry.set('type', 'Point');
            geometry.set('coordinates', [lon, lat]);
            return geometry;
        }

        return null;
    }
}

class GeoJsonBounds {
    constructor() {
        this.minLon = null;
        this.minLat = null;
        this.maxLon = null;
        this.maxLat = null;
    }

    bbox() {
        return [this.minLon, this.minLat, this.maxLon, this.maxLat];
    }

    addFeature(feature) {
        const geometry = feature.get('geometry');
        if (geometry && geometry instanceof Map && geometry.has('coordinates')) {
            this.updateCoordinates(geometry.get('coordinates'));
        }
    }

    updateLat(lat) {
        if (this.minLat === null || Number(lat) < Number(this.minLat)) this.minLat = lat;
        if (this.maxLat === null || Number(lat) > Number(this.maxLat)) this.maxLat = lat;
    }

    updateLon(lon) {
        if (this.minLon === null || Number(lon) < Number(this.minLon)) this.minLon = lon;
        if (this.maxLon === null || Number(lon) > Number(this.maxLon)) this.maxLon = lon;
    }

    updateCoordinates(coordinates) {
        if (coordinates.length <= 3 && (typeof coordinates[0] === 'number' || coordinates[0] instanceof PyFloat)) {
            this.updateLon(coordinates[0]);
            this.updateLat(coordinates[1]);
        } else {
            for (const coordinate of coordinates) this.updateCoordinates(coordinate);
        }
    }
}

function truthy(value) {
    if (value === null || value === undefined) return false;
    if (typeof value === 'string') return value !== '';
    if (typeof value === 'boolean') return value;
    if (value instanceof Decimal) return !value.isZero();
    return true;
}

// Python's float()
function toFloat(value) {
    if (value === null || value === undefined) {
        throw new TypeError_("float() argument must be a string or a real number, not 'NoneType'");
    }
    if (value instanceof Decimal) return pyFloat(value.toNumber());
    if (typeof value === 'number') return pyFloat(value);
    if (typeof value === 'boolean') return pyFloat(value ? 1 : 0);
    if (typeof value === 'string') {
        const trimmed = value.trim();
        if (trimmed === '' || !/^[-+]?(\d+\.?\d*|\.\d+)([eE][-+]?\d+)?$|^[-+]?(inf(inity)?|nan)$/i.test(trimmed)) {
            throw new ValueError(`could not convert string to float: ${pyRepr(value)}`);
        }
        return pyFloat(Number(trimmed));
    }
    throw new TypeError_(
        `float() argument must be a string or a real number, not '${value.constructor ? value.constructor.name : typeof value}'`
    );
}

CSVJSON.description = 'Convert a CSV file into JSON (or GeoJSON).';
CSVJSON.progName = 'csvjson';

module.exports = { CSVJSON, launchNewInstance: () => launch(CSVJSON) };
