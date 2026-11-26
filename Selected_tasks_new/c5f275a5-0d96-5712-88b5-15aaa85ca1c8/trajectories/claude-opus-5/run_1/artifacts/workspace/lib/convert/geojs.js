'use strict';
// GeoJSON to CSV conversion.

const agateCsv = require('../agate/csv.js');
const json = require('../py/json.js');
const { PyError } = require('../py/errors.js');
const { StringFile } = require('../py/textio.js');

class StringOutput {
    constructor() {
        this.parts = [];
    }

    write(text) {
        this.parts.push(text);
    }

    getValue() {
        return this.parts.join('');
    }
}

function geojson2csv(f) {
    const js = json.loads(f.read(), { parseFloatAsDecimal: false });

    if (!(js instanceof Map)) {
        throw new PyError('JSON document is not valid GeoJSON: Root element is not an object.', 'TypeError');
    }

    if (!js.has('type')) {
        throw new PyError('JSON document is not valid GeoJSON: No top-level "type" key.', 'TypeError');
    }

    if (js.get('type') !== 'FeatureCollection') {
        throw new PyError(
            `Only GeoJSON with root FeatureCollection type is supported. Not ${js.get('type')}`,
            'TypeError'
        );
    }

    if (!js.has('features')) {
        throw new PyError('JSON document is not a valid FeatureCollection: No top-level "features" key.', 'TypeError');
    }

    const features = js.get('features');

    const featuresParsed = [];
    const propertyFields = [];

    for (const feature of features) {
        const properties = feature.has('properties') ? feature.get('properties') : new Map();

        for (const prop of properties.keys()) {
            if (!propertyFields.includes(prop)) propertyFields.push(prop);
        }

        const geometry = feature.get('geometry');
        const geometryType = geometry ? geometry.get('type') : null;

        let longitude = null;
        let latitude = null;
        if (geometryType === 'Point' && geometry.has('coordinates')) {
            const coordinates = geometry.get('coordinates');
            longitude = coordinates[0];
            latitude = coordinates[1];
        }

        featuresParsed.push([
            feature.has('id') ? feature.get('id') : null,
            properties,
            json.dumps(geometry, { ensureAscii: true }),
            geometryType,
            longitude,
            latitude,
        ]);
    }

    const header = ['id'].concat(propertyFields, ['geojson', 'type', 'longitude', 'latitude']);

    const output = new StringOutput();
    const writer = new agateCsv.Writer(output, {});

    writer.writerow(header);

    for (const [geoid, properties, geometry, geometryType, longitude, latitude] of featuresParsed) {
        const row = [geoid];

        for (const field of propertyFields) {
            let value = properties.has(field) ? properties.get(field) : null;
            if (value instanceof Map) value = json.dumps(value, { ensureAscii: true });
            row.push(value);
        }

        row.push(geometry, geometryType, longitude, latitude);

        writer.writerow(row);
    }

    return output.getValue();
}

module.exports = { geojson2csv };
