.. image:: https://github.com/wireservice/csvkit/workflows/CI/badge.svg
    :target: https://github.com/wireservice/csvkit/actions
    :alt: Build status

csvkit is a suite of command-line tools for converting to and working with CSV, the king of tabular file formats.

It is inspired by pdftk, GDAL and the original csvcut tool by Joe Germuska and Aaron Bycoffe.

Important links:

* Documentation: https://csvkit.rtfd.org/
* Repository:    https://github.com/wireservice/csvkit
* Issues:        https://github.com/wireservice/csvkit/issues
* Schemas:       https://github.com/wireservice/ffs

Installation
============

csvkit is written in JavaScript and runs on Node.js 22 or later. It has no
runtime dependencies outside Node's standard library.

.. code-block:: bash

    npm install -g csvkit

The tools can also be run from a checkout of this repository, without
installing them:

.. code-block:: bash

    node bin/csvlook.js examples/dummy.csv

Usage
=====

The suite provides fourteen tools:

============== ==============================================================
Tool           Description
============== ==============================================================
``csvclean``   Report and fix common errors in a CSV file.
``csvcut``     Filter and truncate CSV files.
``csvformat``  Convert a CSV file to a custom output format.
``csvgrep``    Search CSV files.
``csvjoin``    Execute a SQL-like join to merge CSV files.
``csvjson``    Convert a CSV file into JSON (or GeoJSON).
``csvlook``    Render a CSV file as a Markdown-compatible, fixed-width table.
``csvpy``      Load a CSV file into a CSV reader and drop into a shell.
``csvsort``    Sort CSV files.
``csvsql``     Generate SQL statements, or execute them on a database.
``csvstack``   Stack up the rows from multiple CSV files.
``csvstat``    Print descriptive statistics for each column in a CSV file.
``in2csv``     Convert common tabular data formats to CSV.
``sql2csv``    Execute a SQL query and output the result to a CSV file.
============== ==============================================================

For example:

.. code-block:: bash

    csvlook examples/dummy.csv
    csvstat --mean examples/dummy.csv
    in2csv examples/test.xlsx | csvcut -c 1,3

Tests
=====

The test suite runs with the Node.js test runner:

.. code-block:: bash

    npm test
