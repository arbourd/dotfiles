# Merge proofs

## Claude, Antigravity, and Codex

[SettingsMerge.lean](SettingsMerge.lean) proves that a nested JSON or TOML
update preserves every local key it omits. Replacing a whole table replaces
its children too. In JSON, `null` deletes a key.

Repeating the same update leaves the result unchanged. The proofs cover
decoded values. Go tests check saving and reloading the files.

## Sage YAML

Sage replaces whole top-level fields except for `skills`. For example, setting
`profiles: {work: {}}` removes a local `dev` profile. Go tests cover these
replacements and the YAML round trip.

[SageMergeProof.lean](SageMergeProof.lean) proves when two skill lists can merge. Each list needs
nonempty names that are unique after lowercasing. Across lists, names with
the same lowercase key must match exactly. For example, `go` updates `go`,
but `Go` conflicts with `go`.

Lean also proves that repeating a successful merge with the same repository
leaves the result unchanged.

## Check the proofs

Run from the repository root with Elan and the Go version in `go.mod` installed.

```sh
(cd proofs && lake build)
```

## Compare Go with Lean

The `proofs` CI job checks sample merges against Lean. Go supplies decoded
JSON and TOML settings and the lowercase keys for Sage skills.

```sh
SAGE_MODEL="$PWD/proofs/.lake/build/bin/sage-merge" \
SETTINGS_MODEL="$PWD/proofs/.lake/build/bin/settings-merge" \
go test -count=1 -run '^Test(Sage|Settings)Model$' -skip '^$' ./internal/merge
```

To replay a failure, replace the `-run` pattern with the failing subtest path,
such as `'^TestSageModel$/^seed101$/^case3$'`. Use the same revision for generated cases.

## Fuzz the YAML round trip

Go saves each successful merge as YAML and checks that previewing it again
gives the same result.

```sh
go test -run '^$' -fuzz '^FuzzPreviewSage$' -fuzztime=30s ./internal/merge
```
