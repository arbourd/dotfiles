import Lean.Data.Json
import SageMerge

/-! Reads a JSON array of cases from stdin and writes a JSON array of merge results. -/

open Lean SageMerge

structure WireSkill where
  name : String
  key : String
  repo : Option String
  path : Option String
  ref : Option String
  localPath : Option String
  profiles : Option (List String)
deriving FromJson, ToJson

structure Case where
  live : List WireSkill
  repo : List WireSkill
deriving FromJson, ToJson

def WireSkill.toSkill (w : WireSkill) : Skill where
  name := w.name
  source := { repo := w.repo, path := w.path, ref := w.ref, localPath := w.localPath }
  profiles := w.profiles

def WireSkill.ofSkill (key : String → String) (s : Skill) : WireSkill where
  name := s.name
  key := key s.name
  repo := s.source.repo
  path := s.source.path
  ref := s.source.ref
  localPath := s.source.localPath
  profiles := s.profiles

/-- Go supplies the same lowercase key for every occurrence of a name. -/
def Case.key (c : Case) : String → String :=
  let keys := (c.live ++ c.repo).map fun w => (w.name, w.key)
  fun name => (keys.lookup name).getD name

def run (input : String) : Except String Json := do
  let json ← Json.parse input
  let cases : List Case ← fromJson? json
  -- Derived decoders accept missing and unknown fields, so require an exact round trip.
  if toJson cases != json then
    throw "input has missing or unknown fields"
  let results := cases.map fun c =>
    let key := c.key
    match merge key (c.live.map (·.toSkill)) (c.repo.map (·.toSkill)) with
      | some skills => toJson (skills.map (WireSkill.ofSkill key))
      | none => Json.bool false
  return toJson results

def main : IO UInt32 := do
  match run (← (← IO.getStdin).readToEnd) with
  | .ok json =>
    IO.println json.compress
    return 0
  | .error message =>
    IO.eprintln s!"sage-merge: {message}"
    return 1
