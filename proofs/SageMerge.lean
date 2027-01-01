import SettingsMerge

/-! Model of the Sage manifest merge in `internal/merge/sage.go`. -/

namespace SageMerge

/-- The fields that a repository entry replaces as one value. -/
structure Source where
  repo : Option String
  path : Option String
  ref : Option String
  localPath : Option String

/-- `none` is an absent profile list. `some []` is a present empty list. -/
structure Skill where
  name : String
  source : Source
  profiles : Option (List String)

/-- Names are nonempty and unique under `key`, which stands for Go's `strings.ToLower`. -/
def Valid (key : String → String) (skills : List Skill) : Prop :=
  (∀ s ∈ skills, s.name ≠ "") ∧ (skills.map (key ·.name)).Nodup

instance (key : String → String) (skills : List Skill) : Decidable (Valid key skills) :=
  inferInstanceAs (Decidable (_ ∧ _))

/-- An omitted repository list inherits the live list, and an empty one clears it. -/
def mergeProfiles (live : Option (List String)) : Option (List String) → Option (List String)
  | none => live
  | some [] => none
  | some profiles => some profiles

/-- The repository entry `r` with its profiles merged over `live`. -/
def update (live : Option (List String)) (r : Skill) : Skill :=
  { r with profiles := mergeProfiles live r.profiles }

/-- The live entry `l`, or its update from the repository entry with the same name. -/
def replace (repo : List Skill) (l : Skill) : Skill :=
  match repo.find? (·.name = l.name) with
  | some r => update l.profiles r
  | none => l

/-- The repository entries that `live` does not name. -/
def added (live repo : List Skill) : List Skill :=
  repo.filter fun r => r.name ∉ live.map (·.name)

def combine (live repo : List Skill) : List Skill :=
  live.map (replace repo) ++ (added live repo).map (update none)

/-- The merged list, or `none` if either input or the result is invalid. -/
def merge (key : String → String) (live repo : List Skill) : Option (List Skill) :=
  if Valid key live ∧ Valid key repo ∧ Valid key (combine live repo) then
    some (combine live repo)
  else
    none

inductive Skills where
  | missing
  | null
  | entries (items : List Skill)

def Skills.items : Skills → List Skill
  | .entries xs => xs
  | _ => []

/-- Settings exclude the top-level skills key. -/
structure Manifest (α : Type) where
  settings : SettingsMerge.Value α
  skills : Skills

def mergeManifest (key : String → String) (live repo : Manifest α) : Option (Manifest α) := do
  let skills ← merge key live.skills.items repo.skills.items
  let result := match repo.skills with
    | .missing => live.skills
    | _ => Skills.entries skills
  return ⟨SettingsMerge.Value.merge live.settings repo.settings, result⟩

end SageMerge
