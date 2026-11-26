// Copyright 2012 Mark Cavage, Inc.  All rights reserved.

'use strict';

var fs = require('fs');

var assert = require('assert-plus');
var formidable = require('formidable');
var once = require('once');
var errors = require('restify-errors');
var vasync = require('vasync');

///--- Helpers

/**
 * Matches the limit errors formidable reports, which name the option that
 * tripped and the limit that was set, e.g.
 * `options.maxFileSize (1024 bytes), received 2048 bytes of file data`.
 *
 * @private
 * @constant LIMIT_ERROR_PATTERN
 * @type {RegExp}
 */
var LIMIT_ERROR_PATTERN = new RegExp(
    '^options\\.(maxFieldsSize|maxFileSize|maxTotalFileSize) ' +
        '\\(\\d+ bytes\\)(?: exceeded)?'
);

/**
 * Names the option that tripped in the limit errors formidable reports, so the
 * errors restify raises keep naming the option restify's users set.
 *
 * formidable enforces the limits restify passes it by its own option names,
 * and derives an extra `maxTotalFileSize` limit out of restify's `maxFileSize`
 * option. restify has always reported those limits under its own option names,
 * as in `maxFileSize exceeded, received 2048 bytes of file data`, so
 * formidable's phrasing is translated back into restify's wording, keeping the
 * byte counts formidable reports. Messages that are not about a limit restify
 * passes are reported as formidable phrased them.
 *
 * @private
 * @function formidableErrorMessage
 * @param {Error} err - the error formidable reported
 * @returns {String} the message restify reports
 */
function formidableErrorMessage(err) {
    return err.message.replace(LIMIT_ERROR_PATTERN, function translate(
        match,
        option
    ) {
        var name = option === 'maxTotalFileSize' ? 'maxFileSize' : option;
        return name + ' exceeded';
    });
}

/**
 * Turns the fields formidable parsed into the values restify exposes on
 * `req.body` and `req.params`: one value per field name, and the value a field
 * sent several times ends up with.
 *
 * @private
 * @function toFieldValues
 * @param {Object} fields - the fields formidable parsed
 * @returns {Object} one value per field name
 */
function toFieldValues(fields) {
    return Object.keys(fields).reduce(function reduceFields(acc, name) {
        var values = fields[name];

        acc[name] = Array.isArray(values) ? values[values.length - 1] : values;
        return acc;
    }, {});
}

/**
 * Turns the files formidable parsed into the entries restify exposes on
 * `req.files`: one file per field name, and an array only when `multiples` is
 * set and several files were sent under the same name.
 *
 * @private
 * @function toFileEntries
 * @param {Object} files - the files formidable parsed, one entry per name
 * @param {Boolean} multiples - whether several files per name are exposed
 * @returns {Object} one `req.files` entry per field name
 */
function toFileEntries(files, multiples) {
    return Object.keys(files).reduce(function reduceFiles(acc, name) {
        var entries = files[name];

        if (!Array.isArray(entries)) {
            entries = [entries];
        }

        acc[name] =
            multiples && entries.length > 1
                ? entries
                : entries[entries.length - 1];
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

    function parseMultipartBody(req, res, originalNext) {
        // save original body on req.rawBody and req._body
        req.rawBody = req._body = undefined;

        var next = once(originalNext);

        if (
            req.getContentType() !== 'multipart/form-data' ||
            (req.getContentLength() === 0 && !req.isChunked())
        ) {
            next();
            return;
        }

        var formOptions = {
            // restify has always accepted the empty files a browser sends for
            // a form input left empty, which formidable rejects unless files
            // of any size are allowed.
            allowEmptyFiles: true,
            minFileSize: 0,
            // restify never limited how many fields a multipart body may
            // carry, only their total size, through `maxFieldsSize`.
            maxFields: Infinity,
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

        var form = new formidable.Formidable(formOptions);

        form.onPart = function onPart(part) {
            // formidable names the part's file name `originalFilename`; the
            // parts restify hands to the multipart handlers carry it as
            // `filename`, which also tells a file part from a field part.
            if (typeof part.originalFilename === 'string') {
                part.filename = part.originalFilename;
            }

            if (part.filename && opts.multipartFileHandler) {
                return opts.multipartFileHandler(part, req);
            }

            if (!part.filename && opts.multipartHandler) {
                return opts.multipartHandler(part, req);
            }

            return formidable.Formidable.prototype.onPart.call(form, part);
        };

        // formidable reports every outcome through the callback it is handed;
        // `parse` itself is async, and restify hands completion of a request to
        // the next handler rather than through a return value, so a parse that
        // fails outright is reported through `next` instead of being dropped.
        form.parse(req, function parse(err, fields, files) {
            if (err) {
                return next(
                    new errors.BadRequestError(formidableErrorMessage(err))
                );
            }

            req.body = toFieldValues(fields);
            req.files = toFileEntries(files, opts.multiples);

            if (opts.mapParams !== false) {
                Object.keys(req.body).forEach(function forEach(k) {
                    if (req.params[k] && !override) {
                        return;
                    }

                    req.params[k] = req.body[k];
                });

                if (opts.mapFiles) {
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
                        fs.readFile(req.files[f].filepath, function readFile(
                            ex,
                            data
                        ) {
                            barrier.done('fs' + f);
                            /*
                             * We want to stop the request here, if
                             * there's an error trying to read the file
                             * from disk. Ideally we'd like to stop the
                             * other oustanding file reads too, but
                             * there's no way to cancel in flight fs
                             * reads. So we just return an error, and
                             * be grudgingly let the other file reads
                             * finish.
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
                    return false;
                } else {
                    return next();
                }
            } else {
                return next();
            }
        }).catch(function onParseFailure(err) {
            return next(err);
        });
    }

    return parseMultipartBody;
}

module.exports = multipartBodyParser;
