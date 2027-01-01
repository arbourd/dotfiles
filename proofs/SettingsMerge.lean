/-! Claude and Antigravity JSON merge patches and Codex TOML table merges. -/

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

/-- JSON uses null to delete a field. TOML has no null values. -/
def merge (live : Value α) : Value α → Value α
  | .missing => live
  | .null => .missing
  | .atom a => .atom a
  | .object fields => .object fun k => merge (live.child k) (fields k)

/-- A repository can omit a whole subtree or omit a key inside a nested patch. -/
inductive Omits : Value α → List String → Prop where
  | missing (path) : Omits .missing path
  | nested {fields k ks} : Omits (fields k) ks → Omits (.object fields) (k :: ks)

theorem lookup_omitted (live repo : Value α) (path : List String) (h : repo.Omits path) :
    (merge live repo).lookup path = live.lookup path := by
  induction h generalizing live with
  | missing => rfl
  | nested _ ih => exact ih _

theorem merge_idempotent (live repo : Value α) :
    merge (merge live repo) repo = merge live repo := by
  induction repo generalizing live with
  | object fields ih => exact congrArg Value.object (funext fun k => ih k (live.child k))
  | _ => rfl

end Value
end SettingsMerge
