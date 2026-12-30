# Releasing

How to publish a new version of _Letter_ on GitHub. This is for maintaining the template, you do not need it to write letters.

## In short

1. List your changes in the [changelog](CHANGELOG.md) under `Unreleased`.
2. Commit. You do not have to push.
3. Run one of these commands in the folder of the repository, and answer with `yes`:

```sh
go run ./release patch   # 1.3.0 becomes 1.3.1
go run ./release minor   # 1.3.0 becomes 1.4.0
go run ./release major   # 1.3.0 becomes 2.0.0
```

The top of the changelog explains which one to use.

## What you need

- a Mac with iA Writer in the Applications folder, for the [tests](test/README.md)
- [Go](https://go.dev)
- git, with the permission to push to the repository

## Write the changelog

The changelog follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Collect the changes under `Unreleased` while you work, in the groups `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, and `Security`. Leave out groups without changes:

```markdown
## [Unreleased]

### Added

- print a page number on long letters
```

Only list what users of the template notice, not changes of tests, tools, or the README. The entries become the text of the release on GitHub.

Do not add the version, its date, or its link. The command does that.

## What the command does

1. It checks that you are on `master`, everything is committed, and GitHub has no commits that are missing on your computer.
2. It runs all tests.
3. It shows the new version with its changes, and the commits that are not on GitHub yet.
4. It asks whether to publish. With any answer other than `yes`, nothing is changed.
5. It makes the unreleased changes a version in the changelog, writes the number into `Info.plist`, and commits both files.
6. It adds a tag like `v1.4.0`, which contains the changes.
7. It pushes all commits and the tag together.

The tag starts the [release workflow](.github/workflows/release.yml) on GitHub. It packs the template as `letter.iatemplate.zip`, and creates the release with the changes from the tag. This takes about a minute. The download link in the README always leads to the newest release.

## Publish a version that is already in the changelog

```sh
go run ./release
```

Without `patch`, `minor`, or `major`, the command publishes the newest version of the changelog as it is. This works when the version has no tag, and nothing is listed under `Unreleased`. It is needed for version 1.3.0, the first one with a release, and to repeat a failed release.

## When something goes wrong

**The command stops before the question.** Nothing is changed. The message tells the reason.

**The push fails.** The version is committed and tagged, but only on your computer. The message has the git command to push it again.

**The workflow fails on GitHub.** Look at the error on the [Actions page](https://github.com/ulfschneider/ia-writer-letter/actions). If it was a temporary problem, start the workflow again there.

**The workflow itself has a mistake.** Starting it again does not help, because it uses the files of the tag. As long as there is no release for the version, correct the mistake and commit. Then remove the tag and publish the version again, here for version 1.4.0:

```sh
git push origin --delete v1.4.0
git tag --delete v1.4.0
go run ./release
```

**The release has a mistake.** For a mistake in the text, edit the release on GitHub, and correct the changelog. For a mistake in the template, publish a new version. Do not move the tag, because the old version may already be installed.

## The files

- `release/main.go`: the command
- `release/changelog.go`: reads and changes the changelog
- `release/release_test.go`: the tests of the command. They use a temporary repository, and publish nothing
- `.github/workflows/release.yml`: the workflow on GitHub
