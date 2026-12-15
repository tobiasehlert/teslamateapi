---
name: create-release
description: Prepare a TeslaMateApi release, create a reviewable draft after the changelog PR merges, or publish on explicit request, including release notes and workflow verification.
---

# Create a release

## Authorization

- Preparation does not authorize creating a PR, pushing tags, publishing a release, or deploying. Publication is on explicit request after the changelog PR merges, not automatic on merge.
- When asked to create a GitHub release after merge without explicitly requesting publication, create an unpublished draft for review. Draft creation does not authorize publication.
- Before publishing, re-read `.github/workflows/build.yml`: publishing triggers image builds and pushes to Docker Hub and GHCR, signing and attestations, and a Docker Hub description update.
- Never move an existing tag or edit an existing release without authorization. Preserve user edits to existing drafts.
- Support stable releases only. Do not create prereleases or publish prerelease tags: the `release: published` build workflow also runs for prereleases. Prerelease support requires a separately approved workflow change.

## Establish the release scope

1. Inspect the working tree and preserve unrelated changes. Confirm the stable version, release date, and intended target branch and commit; ask about unresolved decisions.
2. Inspect GitHub releases and tags to identify the previous release for the intended release line. Compare that tag with the intended target; do not assume every recently merged PR belongs in the release.
3. Use authenticated `gh` to inspect and paginate merged PRs, their titles, authors, merge commits, and dates. Include notable direct commits with commit links rather than fabricated PR references.
4. Reconcile the commit range with the PR list so notable changes are not omitted or counted twice. Separate user-facing changes from dependency updates.

## Prepare the changelog and notes

1. Follow `.github/instructions/changelog.instructions.md`. Add a dated entry and its matching bottom comparison reference, preserving older entries; do not add an Unreleased section.
2. Summarize significant changes accurately. For a major release, complete the additional review below.
3. Prepare GitHub release notes using the format below. Inspect directly related version references and documentation, updating only what the release requires. The Docker build injects `apiVersion` via a build argument; do not invent a source-code version bump.
4. Review the diff against the verified range, including dependency ranges and attribution. Confirm the new heading has exactly one comparison reference with the correct tags.
5. Check CI for the intended release commit. If code changed during preparation, run relevant tests; `go test -race ./...` covers the main module. For integration changes, follow the PostgreSQL integration-test instructions in `README.md`. Report unavailable validation. Changelog-only preparation does not require Go tests.
6. Present the version, intended target, notes, and blockers for review.

## Additional review for major releases

- Add an introductory level-three section before the change categories in both the changelog and release notes. Summarize verified highlights and compatibility implications; link an announcement only if one exists.
- Review API endpoints and response compatibility, authentication, configuration, commands, TeslaMate database and MQTT compatibility, and upgrade or migration requirements as applicable. Verify claims against code and merged changes; do not infer an API compatibility change from the release number alone.
- Identify required documentation and deployment updates and surface unresolved rollout or compatibility decisions. Do not publish announcements or change other repositories without authorization.

## GitHub release notes format

- Extract only the requested version's entry, stopping at the next release heading. Omit the file and version/date headings; preserve category headings, ordering, and verified PR titles. Do not add a generated "What's Changed" section.
- Use compact same-repository PR references and verified author mentions, for example `- feat(api): add a feature (#123 by @username)`. Retain explicit URLs for cross-repository PRs. Convert changelog author links to plain mentions; omit `[bot]` from bot mentions, for example `@dependabot`.
- Preserve consolidated dependency ranges and all contributing PR references and authors. Resolve any reference-style links into standalone links or include their definitions.
- Check for first-time contributors using the preview endpoint `POST repos/tobiasehlert/teslamateapi/releases/generate-notes` with the confirmed `tag_name`, `target_commitish`, and `previous_tag_name`. Use its New Contributors section as evidence, not its generated change list. If unavailable or inconclusive, verify contribution history; do not guess.
- Include New Contributors only when verified, and finish with exactly one Full Changelog footer using the new version's comparison URL from `CHANGELOG.md`. Never publish placeholders.

  ```markdown
  ### Added

  - <Verified change> (#<PR_NUMBER> by @<AUTHOR>)

  ## New Contributors
  * @<NEW_CONTRIBUTOR> made their first contribution in #<FIRST_PR_NUMBER>

  **Full Changelog**: https://github.com/tobiasehlert/teslamateapi/compare/<PREVIOUS_TAG>...<NEW_TAG>
  ```

## Create a draft or publish after the changelog PR is merged

1. Verify the changelog PR's live merged state and resulting commit. Confirm the intended release target includes it; do not tag an unmerged feature branch or assume a moving branch tip is the intended commit. Resolve the target if additional commits landed after preparation.
2. Read `CHANGELOG.md` from the exact remote target commit. Confirm version, date, comparison link, previous release tag, and CI status. For a publication-only request, report discrepancies rather than rewriting the merged changelog.
3. Check for an existing release and remote tag. Reuse an existing draft rather than creating a duplicate; report an already-published release without editing it. Resolve annotated tags to their commit and require an existing tag to match the confirmed target.
4. For a new release, save the curated body in session artifacts. Verify its scope, attribution, contributors, links, and single Full Changelog footer.
5. Create with `gh release create --repo tobiasehlert/teslamateapi`, the `vX.Y.Z` tag, `--title`, and `--notes-file` pointing to the curated body. Use `--draft` unless publication was explicitly requested. For a new tag pass `--target` with the full confirmed commit SHA, including for drafts; for an existing matching tag use `--verify-tag`. Do not use `--generate-notes`.
6. Verify a draft is unpublished, not a prerelease, and has the intended target and notes. Return its actual URL for review. Publication requires explicit approval; explain that it triggers image builds and pushes.
7. When explicitly asked to publish an existing draft, re-read its live body, tag, target, and prerelease status. Preserve user edits; recheck target, CI, and notes, and surface discrepancies. Publish with `gh release edit <TAG> --repo tobiasehlert/teslamateapi --draft=false` without replacing the notes.
8. Before publishing a maintenance release, inspect the current workflow's image tag behavior and determine whether it would overwrite shared tags, including `latest`, major, or minor tags. `--latest=false` only controls GitHub's latest release designation; it does not prevent registry tag updates. Surface unsafe tag effects and obtain a decision before publishing. Verify the resulting release and its reviewed notes.

## Verify after publication

1. Confirm the `build` workflow triggered by the published release. A manual or main-branch build is not evidence that the release-triggered workflow succeeded.
2. Verify the linux/amd64, linux/arm64, and linux/arm/v7 builds, the multi-architecture manifest and expected release tags in Docker Hub and GHCR, and the signing and attestation steps.
3. Verify the `dockerhub` job updated the Docker Hub description after the build and manifest jobs.
4. Report the actual release URL and distinguish publication from image and description updates. State any failures or inaccessible verification explicitly; do not claim a deployment occurred merely because images were published.
