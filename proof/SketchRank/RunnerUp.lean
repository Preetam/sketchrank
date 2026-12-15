import SketchRank.Core

namespace SketchRank
variable {n b : Nat} {h : Fin n → Fin b}

/-- In every row the winner is the same ID. The runner-up counts ties.
    We need only a bound on every other member, even for a singleton. -/
inductive Run (h : Fin n → Fin b) (leader : Fin n) :
    List (Row n) → List Nat → List Nat → Prop where
  | nil : Run h leader [] [] []
  | cons {r : Row n} {x ms bs m b'} :
      r leader = m → b' ≤ m →
      (∀ j, h j = h leader → j ≠ leader → r j ≤ b') →
      Run h leader x ms bs → Run h leader (r::x) (m::ms) (b'::bs)

variable {leader : Fin n} {x : List (Row n)} {ms bs : List Nat}

theorem stable (run : Run h leader x ms bs) :
    score x leader = ms.sum ∧
    ∀ j, h j = h leader → j ≠ leader → score x j ≤ bs.sum := by
  induction run with
  | nil => exact ⟨rfl, fun _ _ _ => Nat.le_refl _⟩
  | cons win _ rest _ ih =>
    refine ⟨(congrArg (fun a => a + _) win).trans (congrArg (Nat.add _) ih.1), ?_⟩
    exact fun j bucket other =>
      Nat.add_le_add (rest j bucket other) (ih.2 j bucket other)

/-- If k exact scores exceed this bound, all nonleaders can be skipped. -/
theorem skipOthers (run : Run h leader x ms bs) {k : Nat}
    (full : ¬ Few k (fun i => bs.sum < score x i))
    {j} (bucket : h j = h leader) (other : j ≠ leader) :
    ¬ Top k (score x) j := by
  intro top
  apply full
  rintro ⟨f,d,p⟩
  exact top ⟨f,d,fun i => Nat.lt_of_le_of_lt ((stable run).2 j bucket other) (p i)⟩

#print axioms stable
#print axioms skipOthers
end SketchRank
