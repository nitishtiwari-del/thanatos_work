#!/usr/bin/env node
"use strict";

const { main } = require("../src/bumpversion/main");

// A closed pipe (for example `bump-my-version show | head`) is not an error
// worth reporting: exit quietly, as the original command does.
for (const stream of [process.stdout, process.stderr]) {
  stream.on("error", (error) => {
    if (error.code === "EPIPE") process.exit(1);
    throw error;
  });
}

process.exitCode = main();
