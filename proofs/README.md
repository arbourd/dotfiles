# Merge proofs

## Settings

[SettingsMerge.lean](SettingsMerge.lean) proves what happens at each key in
JSON, TOML and Sage YAML. Omitted keys keep their local values. Scalars and
lists replace them. Objects merge recursively. JSON and YAML use `null` to
delete a key. For example, `profiles: {work: {}}` keeps a local `dev` profile.

## Sage skills

[SageMerge.lean](SageMerge.lean) applies the settings rules to the rest of the
manifest and merges `skills` by name. Omitting `skills` keeps the live field
as is. Setting it to `null` or `[]` keeps live skills and creates an empty
list if the field was absent.

[SageMergeProof.lean](SageMergeProof.lean) proves when two skill lists can merge. Each list needs
nonempty names that are unique after lowercasing. Across lists, names with
the same lowercase key must match exactly. For example, `go` updates `go`,
but `Go` conflicts with `go`.

Lean proves that repeating a successful merge leaves the whole result unchanged
for every format. Go tests cover parsing and saving files.

## Check the proofs

Run from the repository root with Elan and the Go version in `go.mod` installed.

```sh
(cd proofs && lake build)
```

## Compare Go with Lean

The `proofs` CI job checks sample merges against Lean. Go supplies decoded
settings and manifests, including the lowercase keys for Sage skills.

```sh
MERGE_MODEL="$PWD/proofs/.lake/build/bin/merge-model" \
go test -count=1 -run '^Test(Sage|Merge)Model$' -skip '^$' ./internal/merge
```

To replay a failure, replace the `-run` pattern with the failing subtest path,
such as `'^TestSageModel$/^seed101$/^case3$'`. Use the same revision for generated cases.

## Fuzz the YAML round trip

Go saves each successful merge as YAML and checks that previewing it again
gives the same result.

```sh
go test -run '^$' -fuzz '^FuzzPreviewSage$' -fuzztime=30s ./internal/merge
```
