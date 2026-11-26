"use strict";

const { VersionComponentSpec, VersionSpec } = require("./models");

/** Adapted from https://packaging.python.org/en/latest/specifications/version-specifiers/ */
const PEP440_PATTERN = String.raw`
    v?
    (?:
        (?P<major>0|[1-9]\d*)\.
        (?P<minor>0|[1-9]\d*)\.
        (?P<patch>0|[1-9]\d*)
        (?:                                          # pre-release
            [-_\.]?
            (?P<pre>
                (?P<pre_l>a|b|c|rc|alpha|beta|pre|preview)
                [-_\.]?
                (?P<pre_n>[0-9]+)?
            )
        )?
        (?:                                          # post release
            [-_\.]?
            (?P<post>
                post
                [-_\.]?
                [0-9]+
            )
        )?
        (?:                                          # dev release
            [-_\.]?
            (?P<dev>
                dev
                [-_\.]?
                [0-9]+
            )
        )?
    )
    (?:\+(?P<local>[a-z0-9]+(?:[-_\.][a-z0-9]+)*))?   # local version
`;

const PEP440_SERIALIZE_PATTERNS = [
  "{major}.{minor}.{patch}{pre_l}{pre_n}.{post}.{dev}+{local}",
  "{major}.{minor}.{patch}{pre_l}{pre_n}.{post}.{dev}",
  "{major}.{minor}.{patch}{pre_l}{pre_n}.{post}+{local}",
  "{major}.{minor}.{patch}{pre_l}{pre_n}.{dev}+{local}",
  "{major}.{minor}.{patch}.{post}.{dev}+{local}",
  "{major}.{minor}.{patch}{pre_l}{pre_n}.{post}",
  "{major}.{minor}.{patch}{pre_l}{pre_n}.{dev}",
  "{major}.{minor}.{patch}{pre_l}{pre_n}+{local}",
  "{major}.{minor}.{patch}.{post}.{dev}",
  "{major}.{minor}.{patch}.{post}+{local}",
  "{major}.{minor}.{patch}.{dev}+{local}",
  "{major}.{minor}.{patch}.{pre_l}{pre_n}",
  "{major}.{minor}.{patch}.{post}",
  "{major}.{minor}.{patch}.{dev}",
  "{major}.{minor}.{patch}+{local}",
  "{major}.{minor}.{patch}",
];

/** The component configuration of PEP 440 versions. */
const PEP440_COMPONENT_CONFIGS = {
  major: new VersionComponentSpec(),
  minor: new VersionComponentSpec(),
  patch: new VersionComponentSpec(),
  pre_l: new VersionComponentSpec({ values: ["", "a", "b", "rc"] }),
  pre_n: new VersionComponentSpec(),
  post: new VersionComponentSpec({ depends_on: "patch" }),
  dev: new VersionComponentSpec({ depends_on: "patch" }),
  local: new VersionComponentSpec({ depends_on: "patch", optional_value: "" }),
};

/**
 * The version specification for PEP 440.
 *
 * @returns {VersionSpec} The specification.
 */
function pep440VersionSpec() {
  return new VersionSpec(PEP440_COMPONENT_CONFIGS);
}

/** Adapted from https://regex101.com/r/Ly7O1x/3/ */
const SEMVER_PATTERN = String.raw`
    (?P<major>0|[1-9]\d*)\.
    (?P<minor>0|[1-9]\d*)\.
    (?P<patch>0|[1-9]\d*)
    (?:
        -                             # dash separator for pre-release section
        (?P<pre_l>[a-zA-Z-]+)         # pre-release label
        (?P<pre_n>0|[1-9]\d*)         # pre-release version number
    )?                                # pre-release section is optional
    (?:
        \+                            # plus separator for build metadata section
        (?P<buildmetadata>
            [0-9a-zA-Z-]+
            (?:\.[0-9a-zA-Z-]+)*
        )
    )?                                # build metadata section is optional
`;

const SEMVER_SERIALIZE_PATTERNS = [
  "{major}.{minor}.{patch}-{pre_l}{pre_n}+{buildmetadata}",
  "{major}.{minor}.{patch}-{pre_l}{pre_n}",
  "{major}.{minor}.{patch}+{buildmetadata}",
  "{major}.{minor}.{patch}",
];

/** The component configuration of SemVer versions. */
const SEMVER_COMPONENT_CONFIGS = {
  major: new VersionComponentSpec(),
  minor: new VersionComponentSpec(),
  patch: new VersionComponentSpec(),
  pre_l: new VersionComponentSpec({ values: ["", "a", "b", "rc"] }),
  pre_n: new VersionComponentSpec(),
  buildmetadata: new VersionComponentSpec({ independent: true }),
};

/**
 * The version specification for SemVer.
 *
 * @returns {VersionSpec} The specification.
 */
function semverSpec() {
  return new VersionSpec(SEMVER_COMPONENT_CONFIGS);
}

module.exports = {
  PEP440_PATTERN,
  PEP440_SERIALIZE_PATTERNS,
  PEP440_COMPONENT_CONFIGS,
  pep440VersionSpec,
  SEMVER_PATTERN,
  SEMVER_SERIALIZE_PATTERNS,
  SEMVER_COMPONENT_CONFIGS,
  semverSpec,
};
