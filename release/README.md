# Release a version

Nothing in this folder is part of the template.

1. While working, list the changes in the [changelog](../CHANGELOG.md) under `Unreleased`. Only list what users of the template notice.
2. Commit. You do not have to push.
3. Run one of these commands in the folder of the repository. The changelog explains when to use which.

```sh
go run ./release major
go run ./release minor
go run ./release patch
```

The command runs all tests, shows the new version with its changes and the commits that are not on GitHub yet, and asks before it changes anything. After a _yes,_ it

- makes the unreleased changes a version in the changelog, and writes the number into `Info.plist`
- commits both files, and adds a tag like `v2.1.0` with the changes
- pushes all commits and the tag, together

The tag starts the [release workflow](../.github/workflows/release.yml) on GitHub, which packs the template and creates the release. If the workflow fails, start it again on the [Actions page](https://github.com/ulfschneider/ia-writer-letter/actions).

Without `major`, `minor`, or `patch`, the command publishes the newest version of the changelog as it is. This only works while the version has no tag.
