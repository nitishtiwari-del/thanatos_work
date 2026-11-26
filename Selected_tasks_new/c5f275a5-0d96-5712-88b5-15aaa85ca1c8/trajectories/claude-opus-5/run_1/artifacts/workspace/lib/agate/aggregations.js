'use strict';
// The agate aggregations csvstat uses.

const { Decimal, dec } = require('../py/decimal.js');
const { PyTimeDelta } = require('../py/datetime.js');
const types = require('./types.js');
const utils = require('./utils.js');
const { PyError } = require('../py/errors.js');

class DataTypeError extends PyError {
    constructor(msg) {
        super(msg);
        this.pyName = 'DataTypeError';
    }
}

function valuesWithoutNulls(table, columnId) {
    return table.columnValuesWithoutNulls(columnId);
}

function hasNulls(table, columnId) {
    return table.columnValues(columnId).some((v) => v === null || v === undefined);
}

// Count returns a Python int, not a Decimal.
function count(table, columnId) {
    return valuesWithoutNulls(table, columnId).length;
}

function min(table, columnId) {
    const columnType = table.columnTypes[columnId];
    if (
        !(columnType instanceof types.Date || columnType instanceof types.DateTime ||
            columnType instanceof types.Number || columnType instanceof types.TimeDelta)
    ) {
        throw new DataTypeError('Min can only be applied to columns containing DateTime, Date or Number data.');
    }
    const data = valuesWithoutNulls(table, columnId);
    if (!data.length) return null;
    return data.reduce((a, b) => (utils.compareValues(b, a) < 0 ? b : a));
}

function max(table, columnId) {
    const columnType = table.columnTypes[columnId];
    if (
        !(columnType instanceof types.Date || columnType instanceof types.DateTime ||
            columnType instanceof types.Number || columnType instanceof types.TimeDelta)
    ) {
        throw new DataTypeError('Min can only be applied to columns containing DateTime, Date or Number data.');
    }
    const data = valuesWithoutNulls(table, columnId);
    if (!data.length) return null;
    return data.reduce((a, b) => (utils.compareValues(b, a) > 0 ? b : a));
}

function sum(table, columnId) {
    const columnType = table.columnTypes[columnId];
    if (!(columnType instanceof types.Number || columnType instanceof types.TimeDelta)) {
        throw new DataTypeError('Sum can only be applied to columns containing Number or TimeDelta data.');
    }
    const data = valuesWithoutNulls(table, columnId);
    if (columnType instanceof types.TimeDelta) {
        let total = new PyTimeDelta();
        for (const value of data) total = total.add(value);
        return total;
    }
    let total = dec(0);
    for (const value of data) total = total.add(value);
    return total;
}

function mean(table, columnId) {
    const columnType = table.columnTypes[columnId];
    if (!(columnType instanceof types.Number || columnType instanceof types.TimeDelta)) {
        throw new DataTypeError('Mean can only be applied to columns containing Number or TimeDelta data.');
    }
    const data = valuesWithoutNulls(table, columnId);
    if (!data.length) return null;
    const total = sum(table, columnId);
    if (total instanceof PyTimeDelta) return total.divideByInt(data.length);
    return total.div(dec(data.length));
}

function percentiles(table, columnId) {
    const columnType = table.columnTypes[columnId];
    if (!(columnType instanceof types.Number)) {
        throw new DataTypeError('Percentiles can only be applied to columns containing Number data.');
    }
    const data = valuesWithoutNulls(table, columnId).slice().sort((a, b) => utils.compareValues(a, b));
    if (!data.length) return new Array(101).fill(null);

    const quantiles = [data[0]];
    for (let percentile = 1; percentile < 100; percentile++) {
        const k = data.length * (percentile / 100);
        const low = Math.max(1, Math.ceil(k));
        const high = Math.min(data.length, Math.floor(k + 1));
        if (low === high) {
            quantiles.push(data[low - 1]);
        } else {
            quantiles.push(data[low - 1].add(data[high - 1]).div(dec(2)));
        }
    }
    quantiles.push(data[data.length - 1]);
    return quantiles;
}

function median(table, columnId) {
    const columnType = table.columnTypes[columnId];
    if (!(columnType instanceof types.Number)) {
        throw new DataTypeError('Median can only be applied to columns containing Number data.');
    }
    return percentiles(table, columnId)[50];
}

function variance(table, columnId) {
    const columnType = table.columnTypes[columnId];
    if (!(columnType instanceof types.Number)) {
        throw new DataTypeError('Variance can only be applied to columns containing Number data.');
    }
    const data = valuesWithoutNulls(table, columnId);
    if (!data.length) return null;
    const m = mean(table, columnId);
    let total = dec(0);
    for (const n of data) total = total.add(n.sub(m).pow(2));
    return total.div(dec(data.length - 1));
}

function stdev(table, columnId) {
    const columnType = table.columnTypes[columnId];
    if (!(columnType instanceof types.Number)) {
        throw new DataTypeError('StDev can only be applied to columns containing Number data.');
    }
    const v = variance(table, columnId);
    if (v === null) return null;
    return v.sqrt();
}

function maxLength(table, columnId) {
    const columnType = table.columnTypes[columnId];
    if (!(columnType instanceof types.Text)) {
        throw new DataTypeError('MaxLength can only be applied to columns containing Text data.');
    }
    const lens = valuesWithoutNulls(table, columnId).map((d) => [...d].length);
    if (!lens.length) return dec(0);
    return dec(Math.max(...lens));
}

function maxPrecision(table, columnId) {
    const columnType = table.columnTypes[columnId];
    if (!(columnType instanceof types.Number)) {
        throw new DataTypeError('MaxPrecision can only be applied to columns containing Number data.');
    }
    return utils.maxPrecision(valuesWithoutNulls(table, columnId));
}

module.exports = {
    hasNulls,
    count,
    min,
    max,
    sum,
    mean,
    median,
    stdev,
    variance,
    maxLength,
    maxPrecision,
    percentiles,
    DataTypeError,
};
