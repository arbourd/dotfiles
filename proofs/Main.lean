import Lean.Data.Json
import SageMerge

open Lean SettingsMerge

structure Case where
  kind : String
  keys : Json
  live : Json
  repo : Json
deriving FromJson

local instance : Inhabited (Value Json) := ⟨.missing⟩

partial def decode : Json → Value Json
  | .null => .null
  | .obj fields => .object fun k =>
    match fields.get? k with
    | some v => decode v
    | none => .missing
  | v => .atom v

def keys : Json → List String
  | .obj fields => fields.keys
  | _ => []

/-- Only keys from the two input objects can occur in the result. -/
partial def encode (live repo : Json) : Value Json → Option Json
  | .missing => none
  | .null => some .null
  | .atom v => some v
  | .object fields =>
    let names := (keys live ++ keys repo).eraseDups
    some <| Json.mkObj <| names.filterMap fun k =>
      let child := encode (live.getObjValD k) (repo.getObjValD k) (fields k)
      child.map fun v => (k, v)

def decodeSkill (v : Json) : Except String SageMerge.Skill := do
  let name ← v.getObjVal? "name" >>= fromJson?
  let repo ← fromJson? (v.getObjValD "repo")
  let path ← fromJson? (v.getObjValD "path")
  let ref ← fromJson? (v.getObjValD "ref")
  let localPath ← fromJson? (v.getObjValD "local_path")
  let profiles ← fromJson? (v.getObjValD "profiles")
  return ⟨name, ⟨repo, path, ref, localPath⟩, profiles⟩

def encodeSkill (s : SageMerge.Skill) : Json :=
  let fields := [("name", toJson s.name), ("repo", toJson s.source.repo),
    ("path", toJson s.source.path), ("ref", toJson s.source.ref),
    ("local_path", toJson s.source.localPath), ("profiles", toJson s.profiles)]
  Json.mkObj (fields.filter fun (_, v) => v != .null)

def manifest (v : Json) : Except String (SageMerge.Manifest Json) := do
  let fields ← v.getObj?
  let skills ← match fields.get? "skills" with
    | none => pure SageMerge.Skills.missing
    | some .null => pure SageMerge.Skills.null
    | some list => do
      let entries ← list.getArr?
      pure (.entries (← entries.toList.mapM decodeSkill))
  return ⟨decode (.obj (fields.erase "skills")), skills⟩

def compareCase (c : Case) : Except String Json := do
  match c.kind with
  | "settings" =>
    let merged := Value.merge (decode c.live) (decode c.repo)
    let some result := encode c.live c.repo merged | throw "missing merge result"
    return result
  | "sage" =>
    let live ← manifest c.live
    let repo ← manifest c.repo
    let key := fun name => ((c.keys.getObjValD name).getStr?).toOption.getD name
    let some merged := SageMerge.mergeManifest key live repo | return .bool false
    let some result := encode c.live c.repo merged.settings | throw "missing settings"
    match merged.skills with
    | .missing => return result
    | .null => return result.setObjVal! "skills" .null
    | .entries xs => return result.setObjVal! "skills" (toJson (xs.map encodeSkill))
  | _ => throw s!"unknown merge kind: {c.kind}"

def run (input : String) : Except String Json := do
  let cases : Array Case ← fromJson? (← Json.parse input)
  return .arr (← cases.mapM compareCase)

def main : IO UInt32 := do
  match run (← (← IO.getStdin).readToEnd) with
  | .ok json =>
    IO.println json.compress
    return 0
  | .error message =>
    IO.eprintln s!"merge-model: {message}"
    return 1
