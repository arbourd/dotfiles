/-! Recursive settings updates in JSON, TOML and Sage YAML. -/

namespace SettingsMerge

/-- Arrays and other values replaced as a whole have an opaque payload. -/
inductive Value (α : Type) where
  | missing
  | null
  | atom (value : α)
  | object (fields : String → Value α)

namespace Value

variable {α : Type}

def child (v : Value α) (key : String) : Value α :=
  match v with
  | .object fields => fields key
  | _ => .missing

def lookup (v : Value α) : List String → Value α
  | [] => v
  | k :: ks => (v.child k).lookup ks

/-- JSON and Sage use null to delete a field. TOML has no null values. -/
def merge (live : Value α) : Value α → Value α
  | .missing => live
  | .null => .missing
  | .atom a => .atom a
  | .object fields => .object fun k => merge (live.child k) (fields k)

/-- A path is visible unless a replacement or deletion hides it higher up. -/
inductive Visible : Value α → List String → Prop where
  | here (v) : Visible v []
  | missing (path) : Visible .missing path
  | nested {fields k ks} : Visible (fields k) ks → Visible (.object fields) (k :: ks)

/-- State the result at each path independently of the merge implementation. -/
def Applied (live repo result : Value α) : Prop :=
  match repo with
  | .missing => result = live
  | .null => result = .missing
  | .atom a => result = .atom a
  | .object _ => ∃ fields, result = .object fields

theorem lookup_missing (path : List String) : (missing : Value α).lookup path = missing := by
  induction path with
  | nil => rfl
  | cons _ _ ih => exact ih

theorem lookup_merge (live repo : Value α) (path : List String) (h : repo.Visible path) :
    Applied (live.lookup path) (repo.lookup path) ((merge live repo).lookup path) := by
  induction h generalizing live with
  | here v =>
    cases v with
    | object => exact ⟨_, rfl⟩
    | _ => rfl
  | missing path => rw [lookup_missing]; rfl
  | nested _ ih => exact ih _

theorem merge_idempotent (live repo : Value α) :
    merge (merge live repo) repo = merge live repo := by
  induction repo generalizing live with
  | object fields ih => exact congrArg Value.object (funext fun k => ih k (live.child k))
  | _ => rfl

end Value
end SettingsMerge
