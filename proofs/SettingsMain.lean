import Lean.Data.Json
import SettingsMerge

open Lean SettingsMerge

structure SettingsCase where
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

def run (input : String) : Except String Json := do
  let cases : Array SettingsCase ← fromJson? (← Json.parse input)
  return .arr (← cases.mapM fun c => do
    let merged := Value.merge (decode c.live) (decode c.repo)
    let some result := encode c.live c.repo merged | throw "missing merge result"
    return result)

def main : IO UInt32 := do
  match run (← (← IO.getStdin).readToEnd) with
  | .ok json =>
    IO.println json.compress
    return 0
  | .error message =>
    IO.eprintln s!"settings-merge: {message}"
    return 1
