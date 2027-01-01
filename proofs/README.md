# Sage skill merge

Lean proves that repeating a successful merge with the same repository gives
the same skills in the same order, including pins and profiles. The proof
covers decoded lists of any length and assumes each name has a consistent
comparison key.

The Go test compares `PreviewSage` with the Lean model on sample cases.
It writes each successful result as YAML and previews it again.

## Run the comparison

With Elan and the Go version in `go.mod` installed, run these commands from
the repository root.

```sh
(cd proofs && lake build)
SAGE_MODEL="$PWD/proofs/.lake/build/bin/sage-merge" go test -count=1 -run '^TestSageModel$' ./internal/merge
```

Without `SAGE_MODEL`, Go runs only the hand-written examples.

## Replay a failure

Use the subtest name for a hand-written example or the seed and case number
for a generated case on the same revision. Lean runs the full batch once.
Go checks only the selected case.

```sh
go test -v -run '^TestSageModel$/^update_pin_and_inherit_profiles$' ./internal/merge
SAGE_MODEL="$PWD/proofs/.lake/build/bin/sage-merge" go test -count=1 -v -run '^TestSageModel$/^seed101$/^case3$' ./internal/merge
```
