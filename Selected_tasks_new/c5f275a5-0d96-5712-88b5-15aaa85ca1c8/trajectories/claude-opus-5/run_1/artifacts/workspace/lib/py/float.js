'use strict';
// A marker for Python float values, so that JSON output keeps the ".0" that
// repr() of a float produces.

class PyFloat {
    constructor(value) {
        this.value = value;
    }

    valueOf() {
        return this.value;
    }

    toString() {
        return require('./decimal.js').floatRepr(this.value);
    }
}

function pyFloat(value) {
    return new PyFloat(value);
}

module.exports = { PyFloat, pyFloat };
