'use strict';

const { PyError } = require('./py/errors.js');

class CustomException extends PyError {
    constructor(msg) {
        super(msg);
        this.pyName = this.constructor.pyName;
    }
}

class ColumnIdentifierError extends CustomException {}
ColumnIdentifierError.pyName = 'ColumnIdentifierError';

class InvalidValueForTypeException extends CustomException {
    constructor(index, value, normalType) {
        super(`Unable to convert "${value}" to type ${normalType} (at index ${index})`);
        this.index = index;
        this.value = value;
        this.normalType = normalType;
    }
}
InvalidValueForTypeException.pyName = 'InvalidValueForTypeException';

class RequiredHeaderError extends CustomException {}
RequiredHeaderError.pyName = 'RequiredHeaderError';

module.exports = { CustomException, ColumnIdentifierError, InvalidValueForTypeException, RequiredHeaderError };
