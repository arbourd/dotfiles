# Sage skill merge

Lean proves when the Sage model can merge two skill lists. Each list needs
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

Go supplies the lowercase keys. Set `SAGE_MODEL` to compare `PreviewSage`
with Lean on hand-written and generated examples.

```sh
SAGE_MODEL="$PWD/proofs/.lake/build/bin/sage-merge" go test -count=1 -run '^TestSageModel$' -skip '^$' ./internal/merge
```

To replay a failure, replace the `-run` pattern with the failing subtest path,
such as `'^TestSageModel$/^seed101$/^case3$'`. Use the same revision for generated cases.

## Fuzz the YAML round trip

Go saves each successful merge as YAML and checks that previewing it again
gives the same result.

```sh
go test -run '^$' -fuzz '^FuzzPreviewSage$' -fuzztime=30s ./internal/merge
```
