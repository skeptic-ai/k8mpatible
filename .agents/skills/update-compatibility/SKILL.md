---
name: update-compatibility
description: Refresh k8mpatible YAML from upstream docUrl matrices.
---

# Update compatibility definitions

Use this when refreshing one tool or auditing all of `client/compatibility/*.yaml`. These files are embedded in the binary; the YAML exported by a cluster scan is not an input. Run the commands below from the repository root.

## Read the upstream row before changing an edge

1. List the in-scope files (`git ls-files 'client/compatibility/*.yaml'` for a full audit). Inspect **each node** in each file: its `name`, `docUrl`, and the component identified by `kubernetesResource`. A file may describe multiple tools. For example, an OpenTelemetry Operator matrix is not evidence about the standalone Collector. Leave discovery settings and unrelated dependency edges alone.
2. Open the node's `docUrl`. Read the table headings, legend, footnotes, and release selector. Match the **released application version**, not the Helm chart version, a release candidate, or the documentation site's development branch. For older rows, follow the project's release-specific docs or tagged source. If a link moved, verify its official replacement points to the same component and update `docUrl`.
3. Record the source URL (prefer a release permalink), tool release, exact row or short quote, and what it establishes: *supported*, *tested*, or *minimum required*. A minimum is not a tested ceiling. Don't fill gaps between tested versions unless the project has an explicit rule for that tool (see the comments in `argoworkflows.yaml`). If the source is unavailable, ambiguous, or covers another product, leave the affected row unchanged and report the gap. Don't delete historical rows just because the current page no longer shows them.

## Translate the evidence into YAML

Keep the existing node names and capitalization (`Kubernetes` is case-sensitive). Update the existing edge for `(source, source minor, destination)` or add one if missing. `CheckCompatibility` in `client/tools.go` returns on the **first** matching edge, so a second edge for the same key won't extend the first. For disjoint supported intervals, use `||` within one `versionRange` rather than filling the gap.

For example, **if** a row lists Kubernetes minors 1.28 through 1.30 inclusive for a tool's 2.10 line, its edge would be:

```yaml
- source: example-tool
  sourceVersion: "2.10"
  destination: Kubernetes
  versionRange: ">=1.28, <1.31"
  compatible: true
```

Quote version strings. The matcher groups stable source releases by major/minor but checks the destination patch: `<1.31` includes `1.30.9`; a documented `>=1.30.3` minimum must not be rounded down. If support changed between source patches, cite the applicable patch and explain the minor-level limitation. Use an open range only for an explicit open-ended policy. No matching source edge yields `Unknown`; outside an existing positive edge the checker returns `NotCompatible`. Neither is evidence of observed breakage. Don't add `compatible: false` for an unlisted version.

## Verify and report

- Add or update a table-driven case using `LoadGraphFromYAML` and `CheckCompatibility` against the changed file (see `client/compatibility_test.go`). Check the first included version, a nonzero patch of the last included minor, and the first excluded version where a bound exists. For disjoint ranges, test the gap; for patch minima, test immediately below the floor.
- Run `go test ./client -run '^TestCompatibilityFiles$'` for schema and duplicate-edge checks, then `go test ./...` for the full unit suite. Review `git diff --check` and the data diff for unrelated changes.
- In the PR, list each in-scope file as changed, already current, or not verifiable. For each change give the old and new range, the linked upstream row, and any interpretation or limitation. For a full audit, use the file-by-file format in `docs/compatibility-research-2026-10-20.md`. Report which tests ran; unit checks validate the graph, not an installation on a real cluster.
