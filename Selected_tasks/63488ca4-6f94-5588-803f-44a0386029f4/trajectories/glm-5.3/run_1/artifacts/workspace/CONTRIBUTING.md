# Contributing

## Develop

1. Fork this repo

2. Set up the project

  This project has no runtime dependencies. Node.js 22 or greater is required
  to develop it.

  ```shell
  # nothing to install
  ```

3. Make a change

  Fix a bug, add a feature, update the doc, etc

4. Run the Tests

  ```shell
  npm test
  ```

5. Create a Pull Request (PR)

## Add yourself as a contributor

Once your PR has been merged, add the following comment to your PR:

>@all-contributors please add @username for code and test!

_Replace code and test with doc or test or infra or some combination depending on your contribution._

## Package

Run the following to ensure the package step succeeds. The files that ship are
listed in the `files` field of `package.json`.

```shell
npm pack --dry-run
```

## Release Process

### Build

Run the tests and generate the coverage report
```shell
npm run coverage
```

### Publish to npm

_Note: This step can only be run by maintainers. It needs an npm account with
write access to the package._

```shell
npm login
npm publish
```

When publishing for the first time, check that the package name and version in
`package.json` are the ones you want to release.

#### Artifacts upload

- Upload change log
  ```shell
  gh release create v3.0.2 -F CHANGELOG.md
  ```

### Publish to GitHub Packages

_Note: This step can only be run by maintainers._

Add a `publishConfig` field to `package.json`

```json
  "publishConfig": {
    "registry": "https://npm.pkg.github.com"
  }
```

```shell
# publish to github packages
npm publish --registry=https://npm.pkg.github.com
```

## Notes

### Publish to npm

Contributors are not responsible for deploying to npm.

**npm**

- Publish with npm - https://docs.npmjs.com/cli/publish
- Two-factor authentication - https://docs.npmjs.com/configuring-two-factor-authentication
- https://www.npmjs.com/settings/username/tokens
  - get an npm access token

To publish an access token:

```shell
npm whoami
npm token list
```

where the token is scoped to the package

```shell
npm publish
```

Publish locally without uploading

```shell
npm pack
```

### OpenSSF Security Scorecard
- Get Analysis Result: https://api.securityscorecards.dev/#/results/getResult
  - enter platform=github.com, org=cdimascio, repo=dotenv-java
- Step Security - Secure Your Repo Analysis + auto PR - https://app.stepsecurity.io/securerepo
- Step Security - For Repo - https://app.stepsecurity.io/github/cdimascio/actions/dashboard
- OpenSSF Badge Analysis https://www.bestpractices.dev/en/projects/9407


### GPG Key notes

-  `cat ~/.gnupg/gpg.conf`
Note that the keyserver is specified
```
auto-key-retrieve
no-emit-version
keyserver hkp://keyserver.ubuntu.com
```

```

Send and validate keys are present on the keyserver
``shell
# send public key
gpg --keyserver keyserver.ubuntu.com --send-keys D4E6A3593F7EC1BBC039AC99896F36215850D4C7

# search public key
gpg --keyserver keyserver.ubuntu.com --search-keys D4E6A3593F7EC1BBC039AC99896F36215850D4C7

```
