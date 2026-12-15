---
applyTo: "CHANGELOG.md"
---

# Changelog formatting

- Follow [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).
- Preserve the `# Changelog` heading and historical entries. Curate a dated entry during release preparation from the verified previous release tag to the intended release target. Do not require per-PR updates or add an Unreleased section. List releases newest first.
- Use `## [X.Y.Z] - YYYY-MM-DD`, without a `v` prefix. Use the agreed release date; ask if it is unknown.
- Add exactly one matching reference definition for each new release above the existing bottom definitions. Verify the previous tag and the new tag match the actual change range:

  ```markdown
  [X.Y.Z]: https://github.com/tobiasehlert/teslamateapi/compare/vPREVIOUS...vX.Y.Z
  ```

- Use `### Added`, `### Changed`, `### Deprecated`, `### Removed`, `### Fixed`, and `### Security`, in that order, omitting empty categories. Classify by actual behavior rather than commit prefix. Explain breaking changes, deprecations, removals, and migration implications.
- Preserve verified PR titles, including Conventional Commit prefixes, and link each PR and its author, following existing entries:

  ```markdown
  - feat: support configurable API token header ([#498](https://github.com/tobiasehlert/teslamateapi/pull/498) by [tobiasehlert](https://github.com/tobiasehlert))
  ```

- Verify PR titles, numbers, and authors on GitHub. Include notable direct commits without PRs using commit links. Include verified merged PRs in the release range except routine merge or formatting noise; do not invent entries.
- Consolidate repeated updates to the same dependency into one title-style bullet, with the earliest old and final new versions when verified. Link all contributing PRs in chronological order, retaining individual attribution when authors differ. Keep different directories or modules separate when their ranges differ; preserve grouped update descriptions.
- In Changed, list non-dependency changes first, then dependency updates grouped by CI, Docker, and Go, consistently ordered by name within each group. Preserve historical formatting rather than rewriting older entries.
- For a major release, add an introductory level-three section before the categories describing verified highlights and compatibility implications. Follow the additional review in the release skill; do not invent an announcement URL.
- Keep withdrawn releases in the history and mark their headings `## [X.Y.Z] - YYYY-MM-DD [YANKED]`.
- For GitHub release notes, use the release skill's format: compact same-repository PR references, plain `@username` mentions, verified new contributors when present, and an explicit Full Changelog comparison link. Do not change historical changelog attribution.
