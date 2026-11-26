
# Maintaining This Repository

## Testing and linting

The whole test suite runs with the Go toolchain:

```
$ go vet ./...
$ go test ./...
```

Both need no network access: the module depends only on the Go standard
library.

## Pushing a New Version

Nunjucks attempts to adhere to semantic versioning. The API is very stable, so
from here on out it will most likely be point releases.

1. Do a `pull` from github to make sure you have all the latest updates.

2. View all the changes since the last version:

   ```
   $ git log --oneline v1.2.3..master
   ```

   Replace `v1.2.3` with whatever the last version was, and you'll see all the
   changes going out in this version. Ensure that all significant user-facing
   changes (new features and bugfixes) are mentioned in `CHANGELOG.md`. Change
   the "master (unreleased)" heading in `CHANGELOG.md` to the new version
   number and date.

3. Commit the changes and push to `master` (or a release branch, if using one).

4. Draft a new release on GitHub and copy the changelog to the description.
   The tag and title should both be the version, in the form `v3.3.0`.
   Publish the release.

## Publishing the documentation

The documentation lives in `docs/` and publishes to
<https://mozilla.github.io/nunjucks/>. Follow the instructions in
`docs/README.md`, and push the built `_site` folder onto the `gh-pages`
branch of the `nunjucks` repo to get it live.

5. Add a new "master (unreleased)" section at the top of `CHANGELOG.md`.
