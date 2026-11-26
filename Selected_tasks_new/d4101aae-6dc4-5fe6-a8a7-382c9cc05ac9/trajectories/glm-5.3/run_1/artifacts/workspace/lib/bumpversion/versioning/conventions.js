/**
 * Standard version conventions, mirroring
 * `bumpversion/versioning/conventions.py`.
 */

const { VersionComponentSpec, VersionSpec } = require("./models.js");

// Adapted from https://packaging.python.org/en/latest/specifications/version-specifiers/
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
const PEP440_COMPONENT_CONFIGS = () => ({
  major: new VersionComponentSpec(),
  minor: new VersionComponentSpec(),
  patch: new VersionComponentSpec(),
  pre_l: new VersionComponentSpec({ values: ["", "a", "b", "rc"] }),
  pre_n: new VersionComponentSpec(),
  post: new VersionComponentSpec({ dependsOn: "patch" }),
  dev: new VersionComponentSpec({ dependsOn: "patch" }),
  local: new VersionComponentSpec({ dependsOn: "patch", optionalValue: "" }),
});

/**
 * Return a VersionSpec for PEP 440.
 *
 * @returns {VersionSpec} The version spec.
 */
function pep440VersionSpec() {
  return new VersionSpec(PEP440_COMPONENT_CONFIGS());
}

// Adapted from https://regex101.com/r/Ly7O1x/3/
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
const SEMVER_COMPONENT_CONFIGS = () => ({
  major: new VersionComponentSpec(),
  minor: new VersionComponentSpec(),
  patch: new VersionComponentSpec(),
  pre_l: new VersionComponentSpec({ values: ["", "a", "b", "rc"] }),
  pre_n: new VersionComponentSpec(),
  buildmetadata: new VersionComponentSpec({ independent: true }),
});

/**
 * Return a VersionSpec for SEMVER.
 *
 * @returns {VersionSpec} The version spec.
 */
function semverSpec() {
  return new VersionSpec(SEMVER_COMPONENT_CONFIGS());
}

module.exports = {
  PEP440_COMPONENT_CONFIGS,
  PEP440_PATTERN,
  PEP440_SERIALIZE_PATTERNS,
  SEMVER_COMPONENT_CONFIGS,
  SEMVER_PATTERN,
  SEMVER_SERIALIZE_PATTERNS,
  pep440VersionSpec,
  semverSpec,
};
