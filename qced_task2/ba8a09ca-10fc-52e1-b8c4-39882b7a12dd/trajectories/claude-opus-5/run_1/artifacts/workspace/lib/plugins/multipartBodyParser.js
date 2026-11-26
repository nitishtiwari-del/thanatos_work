// Copyright 2012 Mark Cavage, Inc.  All rights reserved.

'use strict';

var fs = require('fs');

var assert = require('assert-plus');
var formidable = require('formidable');
var once = require('once');
var errors = require('restify-errors');
var vasync = require('vasync');

///--- Globals

// formidable words its size limit errors differently, so they are recognized
// by code and reported with the messages restify has always used for the
// limits it exposes as plugin options.
var MAX_FILE_SIZE_CODES = [
    formidable.errors.biggerThanMaxFileSize,
    formidable.errors.biggerThanTotalMaxFileSize
];

///--- Helpers

/**
 * formidable collects every value it parses into an array per field name.
 * restify exposes a single value per field name, the last one seen.
 *
 * @private
 * @function lastValues
 * @param    {Object} parsed - map of field name to array of parsed values
 * @returns  {Object} map of field name to the last value parsed for it
 */
function lastValues(parsed) {
    return Object.keys(parsed).reduce(function reduce(acc, name) {
        var values = parsed[name];
        acc[name] = values[values.length - 1];
        return acc;
    }, {});
}

/**
 * Collapses formidable's per field name file arrays. A field name holds a
 * single file, unless several files were uploaded under it and the caller
 * asked for `multiples`.
 *
 * @private
 * @function collectFiles
 * @param    {Object}  parsed - map of field name to array of files
 * @param    {Boolean} multiples - whether several files per name are kept
 * @returns  {Object} map of field name to a file or an array of files
 */
function collectFiles(parsed, multiples) {
    return Object.keys(parsed).reduce(function reduce(acc, name) {
        var files = parsed[name];
        acc[name] =
            multiples && files.length > 1 ? files : files[files.length - 1];
        return acc;
    }, {});
}

///--- API

/**
 * Returns a plugin that will parse the HTTP request body IFF the
 * contentType is multipart/form-data
 *
 * If req.params already contains a given key, that key is skipped and an
 * error is logged.
 *
 * Parsed fields end up on `req.body` as a single value per field name, the
 * last one received. Uploaded files end up on `req.files`, keyed by field
 * name, as a file exposing `originalFilename`, `mimetype`, `size`,
 * `filepath` and, when `options.hash` is set, `hash`. A field name holds an
 * array of files only when `options.multiples` is enabled and more than one
 * file was uploaded under it.
 *
 * @public
 * @function multipartBodyParser
 * @param    {Object}          options - an options object
 * @throws   {BadRequestError}
 * @returns  {Function} Handler
 */
function multipartBodyParser(options) {
    var opts = options || {};
    assert.object(opts, 'opts');
    assert.optionalBool(opts.overrideParams, 'opts.overrideParams');
    assert.optionalBool(opts.multiples, 'opts.multiples');
    assert.optionalBool(opts.keepExtensions, 'opts.keepExtensions');
    assert.optionalString(opts.uploadDir, 'opts.uploadDir');
    assert.optionalNumber(opts.maxFieldsSize, 'opts.maxFieldsSize');
    assert.optionalString(opts.hash, 'opts.hash');
    assert.optionalFunc(opts.multipartFileHandler, 'opts.multipartFileHandler');
    assert.optionalFunc(opts.multipartHandler, 'opts.multipartHandler');
    assert.optionalBool(opts.mapParams, 'opts.mapParams');
    assert.optionalBool(opts.mapFiles, 'opts.mapFiles');
    assert.optionalNumber(opts.maxFileSize, 'opts.maxFileSize');

    var override = opts.overrideParams;

    // restify has always accepted parts without any content, so opt out of
    // formidable's empty file rejection.
    var formOptions = {
        allowEmptyFiles: true,
        minFileSize: 0,
        keepExtensions: opts.keepExtensions ? true : false
    };

    if (opts.uploadDir) {
        formOptions.uploadDir = opts.uploadDir;
    }

    if (opts.maxFieldsSize) {
        formOptions.maxFieldsSize = opts.maxFieldsSize;
    }

    if (opts.maxFileSize) {
        formOptions.maxFileSize = opts.maxFileSize;
    }

    if (opts.hash) {
        formOptions.hashAlgorithm = opts.hash;
    }

    function parseMultipartBody(req, res, originalNext) {
        // save original body on req.rawBody and req._body
        req.rawBody = req._body = undefined;

        var next = once(originalNext);

        if (
            req.getContentType() !== 'multipart/form-data' ||
            (req.getContentLength() === 0 && !req.isChunked())
        ) {
            return next();
        }

        var form = new formidable.IncomingForm(formOptions);

        // formidable checks its size limits against the running totals of the
        // data it has received. Keep the same tallies so restify can report
        // how much data it took in alongside its own messages.
        var fieldDataSize = 0;
        var fileDataSize = 0;

        form.onPart = function onPart(part) {
            // formidable calls the original file name of a part
            // `originalFilename` and reports null when a part does not carry
            // one. restify exposes it as `filename`, left undefined for parts
            // that are not files.
            part.filename =
                part.originalFilename === null
                    ? undefined
                    : part.originalFilename;

            if (part.filename && opts.multipartFileHandler) {
                return opts.multipartFileHandler(part, req);
            }

            if (!part.filename && opts.multipartHandler) {
                return opts.multipartHandler(part, req);
            }

            // formidable stores a part carrying a content type as a file and
            // collects every other part as a field.
            if (part.mimetype) {
                part.on('data', function onFileData(chunk) {
                    fileDataSize += chunk.length;
                });
            } else {
                part.on('data', function onFieldData(chunk) {
                    fieldDataSize += chunk.length;
                });
            }

            return form._handlePart(part);
        };

        function toRequestError(err) {
            if (MAX_FILE_SIZE_CODES.indexOf(err.code) !== -1) {
                return new errors.BadRequestError(
                    'maxFileSize exceeded, received %d bytes of file data',
                    fileDataSize
                );
            }

            if (err.code === formidable.errors.maxFieldsSizeExceeded) {
                return new errors.BadRequestError(
                    'maxFieldsSize exceeded, received %d bytes of field data',
                    fieldDataSize
                );
            }

            return new errors.BadRequestError(err.message);
        }

        function mapFilesToParams() {
            var barrier = vasync.barrier();
            barrier.on('drain', function onDrain() {
                return next();
            });

            barrier.start('fs');
            Object.keys(req.files).forEach(function forEach(f) {
                if (req.params[f] && !override) {
                    return;
                }
                barrier.start('fs' + f);
                fs.readFile(req.files[f].filepath, function readFile(ex, data) {
                    barrier.done('fs' + f);
                    /*
                     * We want to stop the request here, if there's
                     * an error trying to read the file from disk.
                     * Ideally we'd like to stop the other oustanding
                     * file reads too, but there's no way to cancel
                     * in flight fs reads.  So we just return an
                     * error, and be grudgingly let the other file
                     * reads finish.
                     */
                    if (ex) {
                        return next(
                            new errors.InternalError(
                                ex,
                                'unable to read file' + f
                            )
                        );
                    }
                    req.params[f] = data;
                    return true;
                });
            });
            barrier.done('fs');
        }

        function onParsed(err, fields, files) {
            if (err) {
                return next(toRequestError(err));
            }

            req.body = lastValues(fields);
            req.files = collectFiles(files, opts.multiples);

            if (opts.mapParams === false) {
                return next();
            }

            Object.keys(req.body).forEach(function forEach(k) {
                if (req.params[k] && !override) {
                    return;
                }

                req.params[k] = req.body[k];
            });

            if (!opts.mapFiles) {
                return next();
            }

            mapFilesToParams();
            return false;
        }

        return form.parse(req, onParsed).catch(function onFailure(err) {
            return next(toRequestError(err));
        });
    }

    return parseMultipartBody;
}

module.exports = multipartBodyParser;
