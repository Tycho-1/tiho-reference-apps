---
name: release-app
description: Release a new version of an app image to GHCR by updating VERSION and pushing a release tag. Use when the user asks to release, publish, tag, or bump the version of an app.
---

# Release an app

A push to `main` publishes `ghcr.io/tycho-1/<app>:<git-sha>`. A version is published only by the tag `<app>/v<version>`, and CI stops if the tag and `apps/<app>/VERSION` differ.

1. Check that `git status` is clean and that the branch is `main`.
2. Choose the next version. Never reuse a published one. Ask if it is not clear whether the change is major, minor, or patch.
3. Write it to `apps/<app>/VERSION`, run the checks of the app, and commit.
4. Push `main` and wait until its workflow run passes.
5. Tag that commit and push only that tag:

   ```bash
   git tag <app>/v<version>
   git push origin <app>/v<version>
   ```

6. Follow the run with `gh run watch`, and report the image name.

Pushing publishes, so confirm steps 4 and 5 with the user unless they asked for the full release.
