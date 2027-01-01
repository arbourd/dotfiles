import Lean
import SageMerge

/-! The merge contract. Each theorem holds for every `key` function and lists of any length. -/

namespace SageMerge

variable {key : String → String} {live repo merged : List Skill} {l r : Skill}

theorem merge_eq_some : merge key live repo = some merged ↔
    Valid key live ∧ Valid key repo ∧ Valid key merged ∧ combine live repo = merged := by
  unfold merge
  split <;> grind

/-- Names in a valid list are unique, so a name finds its own entry. -/
theorem Valid.find?_eq (h : Valid key repo) (hr : r ∈ repo) :
    repo.find? (·.name = r.name) = some r := by
  replace h := h.2
  induction repo with
  | nil => simp at hr
  | cons a rest ih =>
    simp only [List.map_cons, List.nodup_cons, List.mem_map, not_exists, not_and] at h
    rcases List.mem_cons.1 hr with rfl | hr
    · simp
    · have : a.name ≠ r.name := fun e => h.1 r hr (by rw [e])
      simp [this, ih hr h.2]

theorem replace_name : (replace repo l).name = l.name := by
  unfold replace
  split
  · next h => simpa [update] using List.find?_some h
  · rfl

/-! ## Output -/

/-- The live names come first, then the repository-only names in repository order. -/
theorem merge_names (h : merge key live repo = some merged) :
    merged.map (·.name) =
      live.map (·.name) ++ (repo.map (·.name)).filter (· ∉ live.map (·.name)) := by
  obtain ⟨-, -, -, rfl⟩ := merge_eq_some.1 h
  simp [combine, added, replace_name, update, List.filter_map, Function.comp_def]

/-- A live-only entry survives intact. -/
theorem merge_live_only (h : merge key live repo = some merged) (hl : l ∈ live)
    (hn : l.name ∉ repo.map (·.name)) : l ∈ merged := by
  obtain ⟨-, -, -, rfl⟩ := merge_eq_some.1 h
  have : repo.find? (·.name = l.name) = none := by
    simp only [List.find?_eq_none, decide_eq_true_eq]
    exact fun r hr e => hn (List.mem_map.2 ⟨r, hr, e⟩)
  exact List.mem_append_left _ (List.mem_map.2 ⟨l, hl, by simp [replace, this]⟩)

/-- A matching entry takes the repository source and merges the profiles. -/
theorem merge_matched (h : merge key live repo = some merged) (hl : l ∈ live) (hr : r ∈ repo)
    (hn : l.name = r.name) :
    { name := r.name, source := r.source, profiles := mergeProfiles l.profiles r.profiles }
      ∈ merged := by
  obtain ⟨-, hrepo, -, rfl⟩ := merge_eq_some.1 h
  exact List.mem_append_left _
    (List.mem_map.2 ⟨l, hl, by simp [replace, hn, hrepo.find?_eq hr, update]⟩)

/-- A repository-only entry keeps its own fields, with no live profiles to inherit. -/
theorem merge_added (h : merge key live repo = some merged) (hr : r ∈ repo)
    (hn : r.name ∉ live.map (·.name)) :
    { name := r.name, source := r.source, profiles := mergeProfiles none r.profiles }
      ∈ merged := by
  obtain ⟨-, -, -, rfl⟩ := merge_eq_some.1 h
  exact List.mem_append_right _
    (List.mem_map.2 ⟨r, List.mem_filter.2 ⟨hr, by simpa using hn⟩, rfl⟩)

/-! ## Profile rules -/

/-- An omitted list keeps the live value, including a present empty list. -/
theorem mergeProfiles_omitted (live : Option (List String)) : mergeProfiles live none = live := rfl

theorem mergeProfiles_empty (live : Option (List String)) :
    mergeProfiles live (some []) = none := rfl

theorem mergeProfiles_set (live : Option (List String)) {profiles : List String}
    (h : profiles ≠ []) : mergeProfiles live (some profiles) = some profiles := by
  cases profiles <;> simp_all [mergeProfiles]

/-! ## Idempotence -/

theorem mergeProfiles_idem (live repo : Option (List String)) :
    mergeProfiles (mergeProfiles live repo) repo = mergeProfiles live repo := by
  unfold mergeProfiles
  split <;> rfl

theorem replace_update (h : Valid key repo) (hr : r ∈ repo) (profiles : Option (List String)) :
    replace repo (update profiles r) = update profiles r := by
  have hf : repo.find? (·.name = (update profiles r).name) = some r := h.find?_eq hr
  simp only [replace, hf]
  simp [update, mergeProfiles_idem]

theorem replace_idem (h : Valid key repo) : replace repo (replace repo l) = replace repo l := by
  cases hf : repo.find? (·.name = l.name) with
  | none => simp [replace, hf]
  | some r =>
    have : replace repo l = update l.profiles r := by simp [replace, hf]
    rw [this, replace_update h (List.mem_of_find?_eq_some hf)]

/-- If a merge succeeds, merging its result with the same repository succeeds and changes nothing. -/
theorem merge_idempotent (h : merge key live repo = some merged) :
    merge key merged repo = some merged := by
  have hnames := merge_names h
  obtain ⟨-, hrepo, hmerged, hc⟩ := merge_eq_some.1 h
  refine merge_eq_some.2 ⟨hmerged, hrepo, hmerged, ?_⟩
  have hadded : added merged repo = [] := by
    simp only [added, hnames, List.filter_eq_nil_iff]
    intro r hr
    have := List.mem_map_of_mem (f := Skill.name) hr
    simp only [List.mem_append, List.mem_filter]
    grind
  have hreplace : ∀ m ∈ merged, replace repo m = m := by
    subst hc
    intro m hm
    rcases List.mem_append.1 hm with hm | hm
    · obtain ⟨l, -, rfl⟩ := List.mem_map.1 hm
      exact replace_idem hrepo
    · obtain ⟨r, hr, rfl⟩ := List.mem_map.1 hm
      exact replace_update hrepo (List.mem_filter.1 hr).1 none
  rw [combine, hadded, List.map_nil, List.append_nil, List.map_congr_left hreplace, List.map_id']

/-! Fail the build if a theorem depends on `sorry` or any axiom outside Lean's standard three. -/
run_cmd
  for name in [``merge_names, ``merge_live_only, ``merge_matched, ``merge_added,
      ``mergeProfiles_omitted, ``mergeProfiles_empty, ``mergeProfiles_set, ``merge_idempotent] do
    for ax in ← Lean.collectAxioms name do
      unless ax ∈ [``propext, ``Classical.choice, ``Quot.sound] do
        throwError "{name} depends on {ax}"

end SageMerge
