// The paginate plugin, re-created faithfully and offline.
//
// The defaults and the totalPages rounding are the observable contract: limit
// defaults to 10, page to 1, and totalPages is Math.ceil(total / limit). The
// page is returned under the key "results".

'use strict';

function paginate(rows, options) {
  const limit = options.limit && options.limit > 0 ? options.limit : 10;
  const page = options.page && options.page > 0 ? options.page : 1;
  const skip = (page - 1) * limit;
  const totalResults = rows.length;
  const totalPages = limit > 0 ? Math.ceil(totalResults / limit) : 0;
  const results = rows.slice(skip, skip + limit);
  return { results, page, limit, totalPages, totalResults };
}

module.exports = { paginate };
