# Contributing

## Develop

1. Fork this repo

2. Install Node.js

  ```shell
  # node >=22 required
  node --version
  ```

  The library has no runtime or development dependencies, so there is nothing to
  install: `npm install` is not needed.

3. Make a change

  Fix a bug, add a feature, update the doc, etc

4. Run the Tests

  ```shell
  npm test
  ```

  With coverage:

  ```shell
  npm run coverage
  ```

5. Create a Pull Request (PR)

## Add yourself as a contributor

Once your PR has been merged, add the following comment to your PR:

>@all-contributors please add @username for code and test!

_Replace code and test with doc or test or infra or some combination depending on your contribution._

## Package

Run the following to ensure the package step succeeds. It prints the files that
would be published, which must include `index.js` and `src/`.

```shell
npm pack --dry-run
```

## Release Process

### Build

Run the tests and the coverage report

```shell
npm test
npm run coverage
```

### Publish to npm

_Note: This step can only be run by maintainers._

- Bump the version in `package.json` and update `CHANGELOG.md`

  ```shell
  npm version <major|minor|patch>
  ```

- Publish

  ```shell
  npm publish --access public
  ```

- Upload the change log

  ```shell
  gh release create v3.2.0 -F CHANGELOG.md
  ```

### Publish to GitHub Packages

_Note: This step can only be run by maintainers._

```shell
npm publish --registry=https://npm.pkg.github.com
```

## Notes

### OpenSSF Security Scorecard
- Get Analysis Result: https://api.securityscorecards.dev/#/results/getResult
  - enter platform=github.com, org=cdimascio, repo=dotenv-java
- Step Security - Secure Your Repo Analysis + auto PR - https://app.stepsecurity.io/securerepo
- Step Security - For Repo - https://app.stepsecurity.io/github/cdimascio/actions/dashboard
- OpenSSF Badget Analysis https://www.bestpractices.dev/en/projects/9407
