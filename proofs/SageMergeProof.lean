import Lean
import SageMerge

/-! The merge contract. Each theorem holds for every `key` function and lists of any length. -/

namespace SageMerge

variable {key : String → String} {live repo merged : List Skill} {l r : Skill}

theorem merge_eq_some : merge key live repo = some merged ↔
    Valid key live ∧ Valid key repo ∧ Valid key merged ∧ combine live repo = merged := by
  grind [merge]

/-- Each comparison key identifies a single entry in a valid list. -/
theorem Valid.eq_of_key (h : Valid key repo) (hl : l ∈ repo) (hr : r ∈ repo)
    (he : key l.name = key r.name) : l = r := by
  have distinct : repo.Pairwise (fun a b => key a.name ≠ key b.name) :=
    List.pairwise_map.1 h.2
  have same : repo.Pairwise (fun a b => key a.name = key b.name → a = b) :=
    distinct.imp fun ne e => False.elim (ne e)
  exact List.Pairwise.forall_of_forall_of_flip (fun _ _ _ => rfl) same
    (distinct.imp fun ne e => False.elim (ne e.symm)) hl hr he

/-- Names in a valid list are unique, so a name finds its own entry. -/
theorem Valid.find?_eq (h : Valid key repo) (hr : r ∈ repo) :
    repo.find? (·.name = r.name) = some r := by
  cases hf : repo.find? (·.name = r.name) with
  | none => exact False.elim (by simpa using List.find?_eq_none.1 hf r hr)
  | some s =>
    have hn : s.name = r.name := by simpa using List.find?_some hf
    rw [h.eq_of_key (List.mem_of_find?_eq_some hf) hr (congrArg key hn)]

theorem replace_name : (replace repo l).name = l.name := by
  unfold replace
  split
  · next h => simpa [update] using List.find?_some h
  · rfl

/-! ## Success -/

/-- Exact matches are updates. Different spellings with the same key prevent a merge. -/
theorem merge_succeeds_iff (hl : Valid key live) (hr : Valid key repo) :
    (∃ result, merge key live repo = some result) ↔
      ∀ l ∈ live, ∀ r ∈ repo, key l.name = key r.name → l.name = r.name := by
  have nonempty : ∀ s ∈ combine live repo, s.name ≠ "" := by
    simp only [combine, List.forall_mem_append, List.forall_mem_map, replace_name, update]
    exact ⟨hl.1, fun r h => hr.1 r (List.mem_filter.1 h).1⟩
  have unique : ((added live repo).map (key ·.name)).Nodup :=
    hr.2.sublist (List.filter_sublist.map _)
  simp [merge, hl, hr]
  rw [Valid, and_iff_right nonempty]
  simp only [combine, List.map_append, List.map_map, Function.comp_def, replace_name,
    update, List.nodup_append, hl.2, unique, true_and]
  simp only [List.forall_mem_map, added, List.forall_mem_filter, decide_eq_true_eq]
  constructor
  · intro disjoint l hL r hR he
    by_cases present : r.name ∈ live.map (·.name)
    · obtain ⟨s, hs, hn⟩ := List.mem_map.1 present
      rw [hl.eq_of_key hL hs (by rw [hn, he]), hn]
    · exact (disjoint l hL r hR present he).elim
  · exact fun agree l hL r hR absent he => absent (List.mem_map.2 ⟨l, hL, agree l hL r hR he⟩)

/-- An invalid list has an empty name or a comparison key that occurs more than once. -/
theorem invalid_iff {skills : List Skill} : ¬ Valid key skills ↔
    (∃ s ∈ skills, s.name = "") ∨ (∃ k, 1 < (skills.map (key ·.name)).count k) := by
  rw [Valid, Classical.not_and_iff_not_or_not, List.nodup_iff_count]
  simp

/-- Every rejection has a witness in one input or a conflicting pair across the inputs. -/
theorem merge_rejected_iff : merge key live repo = none ↔
    ((∃ s ∈ live, s.name = "") ∨ (∃ k, 1 < (live.map (key ·.name)).count k)) ∨
    ((∃ s ∈ repo, s.name = "") ∨ (∃ k, 1 < (repo.map (key ·.name)).count k)) ∨
    (∃ l ∈ live, ∃ r ∈ repo, key l.name = key r.name ∧ l.name ≠ r.name) := by
  simp only [← invalid_iff]
  by_cases hl : Valid key live
  · by_cases hr : Valid key repo
    · simpa [hl, hr, Option.eq_none_iff_forall_ne_some] using not_congr (merge_succeeds_iff hl hr)
    · simp [merge, hr]
  · simp [merge, hl]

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

namespace Manifest

variable {α : Type} {a b result : Manifest α}

/-- Missing skills preserve the live field. Null and explicit lists produce a list. -/
theorem merge_eq_some : mergeManifest key a b = some result ↔
    result.settings = SettingsMerge.Value.merge a.settings b.settings ∧
    merge key a.skills.items b.skills.items = some result.skills.items ∧
    (b.skills = .missing → result.skills = a.skills) ∧
    (b.skills ≠ .missing → result.skills = .entries result.skills.items) := by
  unfold mergeManifest
  cases hm : merge key a.skills.items b.skills.items with
  | none => simp
  | some xs =>
    cases hb : b.skills with
    | missing =>
      have empty : replace [] = id := by funext s; simp [replace]
      have same : xs = a.skills.items := by
        simpa [hb, Skills.items, combine, added, empty] using
          (SageMerge.merge_eq_some.mp hm).2.2.2.symm
      cases result
      simp [same, eq_comm, and_comm]
      intro _ h
      rw [h]
    | null | entries =>
      cases result with
      | mk fields skills =>
        cases skills <;> simp [Skills.items, eq_comm, and_comm]

theorem merge_idempotent (h : mergeManifest key a b = some result) :
    mergeManifest key result b = some result := by
  obtain ⟨settings, skills, _, present⟩ := merge_eq_some.mp h
  refine merge_eq_some.mpr ⟨?_, SageMerge.merge_idempotent skills, fun _ => rfl, present⟩
  rw [settings, SettingsMerge.Value.merge_idempotent]

end Manifest

/-! Fail the build if a theorem depends on `sorry` or any axiom outside Lean's standard three. -/
run_cmd
  for name in [``SettingsMerge.Value.lookup_merge, ``SettingsMerge.Value.merge_idempotent,
      ``merge_succeeds_iff, ``merge_rejected_iff, ``merge_names, ``merge_live_only,
      ``merge_matched, ``merge_added, ``mergeProfiles_omitted, ``mergeProfiles_empty,
      ``mergeProfiles_set, ``merge_idempotent, ``Manifest.merge_eq_some, ``Manifest.merge_idempotent] do
    for ax in ← Lean.collectAxioms name do
      unless ax ∈ [``propext, ``Classical.choice, ``Quot.sound] do
        throwError "{name} depends on {ax}"

end SageMerge
