import Std

namespace SketchRank
variable {n b : Nat}
abbrev Row (n : Nat) := Fin n → Nat

/-- One time slice across occupied buckets. A winner must hash to its bucket. -/
structure Cell (h : Fin n → Fin b) where
  m : Row b
  w : Fin b → Fin n
  valid : ∀ j, h (w j) = j

variable {h : Fin n → Fin b}
def upper (c : Cell h) (i : Fin n) := c.m (h i)
def lower (c : Cell h) (i : Fin n) :=
  if c.w (h i) = i then upper c i else 0


/-- All raw tables consistent with the named maxima. Any maximizer can be recorded. -/
inductive Fits : List (Cell h) → List (Row n) → Prop where
  | nil : Fits [] []
  | cons {c : Cell h} {r : Row n} {s x} : (∀ i, lower c i ≤ r i ∧ r i ≤ upper c i) → Fits s x → Fits (c::s) (r::x)


/-- The pointwise interval definition of Fits is equivalent to storing real maxima. -/
theorem maxima (c : Cell h) (r : Row n) :
    (∀ i, lower c i ≤ r i ∧ r i ≤ upper c i) ↔
    (∀ i, r i ≤ c.m (h i)) ∧ ∀ j, r (c.w j) = c.m j := by
  constructor
  · intro a
    refine ⟨fun i => (a i).2, fun j => ?_⟩
    have t := a (c.w j)
    simp [lower, upper, c.valid] at t
    omega
  · rintro ⟨a,d⟩ i
    refine ⟨?_, a i⟩
    unfold lower
    split
    · next e => exact Nat.le_of_eq ((d (h i)).symm.trans (congrArg r e))
    · exact Nat.zero_le _

def total {α : Type} (f : α → Row n) : List α → Row n
  | [] => fun _ => 0
  | a::s => fun i => f a i + total f s i

abbrev score := total (id : Row n → Row n)
abbrev lo := total (@lower n b h)
abbrev hi := total (@upper n b h)

theorem bounds {s : List (Cell h)} {x} (a : Fits s x) (i : Fin n) :
    lo s i ≤ score x i ∧ score x i ≤ hi s i := by
  induction a with
  | nil => exact ⟨Nat.le_refl _, Nat.le_refl _⟩
  | cons d _ ih =>
    exact ⟨Nat.add_le_add (d i).1 ih.1, Nat.add_le_add (d i).2 ih.2⟩

theorem ordered (s : List (Cell h)) (i : Fin n) : lo s i ≤ hi s i := by
  induction s with
  | nil => exact Nat.le_refl _
  | cons c s ih =>
    apply Nat.add_le_add _ ih
    unfold lower; split <;> omega


/-- Every vector in the box is simultaneously achievable. Construct one row at a time. -/
theorem product (s : List (Cell h)) (y : Row n) :
    (∃ x, Fits s x ∧ score x = y) ↔ ∀ i, lo s i ≤ y i ∧ y i ≤ hi s i := by
  constructor
  · rintro ⟨x,a,rfl⟩
    exact bounds a
  induction s generalizing y with
  | nil =>
    intro a
    exact ⟨[], .nil, funext fun i => Nat.le_antisymm (a i).1 (a i).2⟩
  | cons c s ih =>
    intro a
    let r := fun i => min (upper c i) (y i - lo s i)
    have parts (i) : (lower c i ≤ r i ∧ r i ≤ upper c i) ∧
        (lo s i ≤ y i - r i ∧ y i - r i ≤ hi s i) ∧ r i ≤ y i := by
      have d : lower c i + lo s i ≤ y i ∧ y i ≤ upper c i + hi s i := a i
      have e := ordered s i
      have f : lower c i ≤ upper c i := by unfold lower; split <;> omega
      unfold r
      omega
    obtain ⟨x,g,q⟩ := ih (fun i => y i - r i) (fun i => (parts i).2.1)
    refine ⟨r::x, .cons (fun i => (parts i).1) g, funext fun i => ?_⟩
    change r i + score x i = y i
    rw [q]
    exact Nat.add_sub_of_le (parts i).2.2


/-- There are fewer than k distinct IDs satisfying the predicate. -/
def Few (k : Nat) (p : Fin n → Prop) :=
  ¬ ∃ f : Fin k → Fin n, (∀ i j, f i = f j → i = j) ∧ ∀ j, p (f j)
def Top (k : Nat) (v : Row n) (i : Fin n) :=
  Few k (fun j => v i < v j)

/-- Retain i unless k distinct lower bounds strictly exceed its upper bound. -/
def Keep (k : Nat) (s : List (Cell h)) (i : Fin n) :=
  Few k (fun j => hi s i < lo s j)

theorem safe {s : List (Cell h)} {x} (a : Fits s x) {k i}
    (t : Top k (score x) i) : Keep k s i := by
  rintro ⟨f,d,g⟩
  exact t ⟨f,d,fun j => Nat.lt_of_le_of_lt (bounds a i).2
    (Nat.lt_of_lt_of_le (g j) (bounds a _).1)⟩


/-- A retained ID is a possible top-k member in some compatible table. -/
theorem optimal (s : List (Cell h)) (k i) :
    Keep k s i ↔ ∃ x, Fits s x ∧ Top k (score x) i := by
  constructor
  · intro a
    let y := fun j => if j = i then hi s j else lo s j
    have z : ∀ j, lo s j ≤ y j ∧ y j ≤ hi s j := by
      intro j
      unfold y
      split <;> simp [ordered]
    obtain ⟨x,d,e⟩ := (product s y).2 z
    refine ⟨x,d,?_⟩
    rw [e]
    rintro ⟨f,u,g⟩
    apply a
    refine ⟨f,u,fun j => ?_⟩
    have q := g j
    by_cases p : f j = i
    · rw [p] at q
      exact False.elim ((Nat.lt_irrefl _) q)
    · simpa [y,p] using q
  · rintro ⟨x,a,t⟩
    exact safe a t

theorem exactWithCap {s : List (Cell h)} {x} (a : Fits s x) (k i)
    (M : Nat) (cap : ∀ j, hi s j ≤ M) :
    Top k (score x) i ↔ Keep k s i ∧
      Few k (fun j => Keep k s j ∧ score x i < score x j) := by
  constructor
  · intro t
    refine ⟨safe a t, ?_⟩
    rintro ⟨f,d,g⟩
    exact t ⟨f,d,fun j => (g j).2⟩
  · rintro ⟨_,v⟩ ⟨f,d,g⟩
    have allKept (m : Nat) (j : Fin n) (e : M - hi s j ≤ m)
        (p : score x i < score x j) : Keep k s j := by
      induction m generalizing j with
      | zero =>
        rintro ⟨r,u,w⟩
        apply v
        refine ⟨r,u,fun l => ?_⟩
        have := w l
        have := ordered s (r l)
        have := cap (r l)
        omega
      | succ m ih =>
        rintro ⟨r,u,w⟩
        apply v
        refine ⟨r,u,fun l => ?_⟩
        have q := w l
        have := cap (r l)
        have := ordered s (r l)
        have t := (bounds a j).2
        have z := (bounds a (r l)).1
        have b' : score x i < score x (r l) := by omega
        exact ⟨ih (r l) (by omega) b', b'⟩
    exact v ⟨f,d,fun j => ⟨allKept M _ (Nat.sub_le _ _) (g j),g j⟩⟩

theorem existsCap (v : Row n) : ∃ M, ∀ j, v j ≤ M := by
  induction n with
  | zero => exact ⟨0, fun j => Fin.elim0 j⟩
  | succ m ih =>
    obtain ⟨M,p⟩ := ih (fun j => v j.succ)
    refine ⟨max (v 0) M, ?_⟩
    intro j
    refine Fin.cases (Nat.le_max_left _ _) (fun i => ?_) j
    exact Nat.le_trans (p i) (Nat.le_max_right _ _)

/-- Reranking the retained IDs gives exactly the same tie-inclusive top k. -/
theorem exactRetrieval {s : List (Cell h)} {x} (a : Fits s x) (k i) :
    Top k (score x) i ↔ Keep k s i ∧
      Few k (fun j => Keep k s j ∧ score x i < score x j) := by
  obtain ⟨M,cap⟩ := existsCap (hi s)
  exact exactWithCap a k i M cap


/-- The inferred range extension of the snapshot rule, with all boundary ties included. -/
def Original (h : Fin n → Fin b) (k : Nat) (ms : List (Row b)) (i : Fin n) :=
  Top k (score ms) (h i)

theorem one (v : Row n) (i) : Top 1 v i ↔ ∀ j, v j ≤ v i := by
  constructor
  · intro a j
    apply Nat.le_of_not_gt
    intro e
    exact a ⟨fun _ => j,fun i j _ => Fin.ext (by omega),fun _ => e⟩
  · rintro a ⟨f,_,g⟩
    exact Nat.not_lt_of_le (a (f 0)) (g 0)

theorem snapshot (c : Cell h) (r : Row n) (a : Fits [c] [r])
    (i) (t : Top 1 r i) : Original h 1 [c.m] i := by
  cases a with
  | cons d _ =>
    obtain ⟨u,w⟩ := (maxima c r).1 d
    apply (one _ _).2
    intro j
    simpa [score,total] using Nat.le_trans (Nat.le_of_eq (w j).symm) (Nat.le_trans ((one _ _).1 t _) (u i))

def hash3 (i : Fin 3) : Fin 2 := if i = 2 then 1 else 0
def cell3 (a : Fin 3) (p : hash3 a = 0) : Cell hash3 :=
  ⟨fun j => if j = 0 then 4 else 3, fun j => if j = 0 then a else 2,
    by intro j; by_cases e : j = 0
       · simp [e,p]
       · have : j = 1 := by omega
         subst j; rfl⟩
def data3 : List (Row 3) :=
  [fun i => if i = 2 then 3 else if i = 0 then 4 else 0,
   fun i => if i = 2 then 3 else if i = 1 then 4 else 0]

theorem originalFails :
    Fits [cell3 0 (by decide), cell3 1 (by decide)] data3 ∧
    (∀ j : Fin 3, j ≠ 2 → score data3 j < score data3 2) ∧
    ¬ Original hash3 1 [(cell3 0 (by decide)).m,(cell3 1 (by decide)).m] 2 := by
  refine ⟨.cons (by decide) (.cons (by decide) .nil), by decide, ?_⟩
  intro a
  have d := (one _ _).1 a 0
  exact (by decide : ¬ (8 : Nat) ≤ 6) d

theorem midpoint {s : List (Cell h)} {x} (a : Fits s x) (i : Fin n) :
    let mid := (lo s i + hi s i) / 2
    max (mid - score x i) (score x i - mid) ≤ (hi s i - lo s i + 1) / 2 := by
  have := bounds a i
  dsimp only
  omega

-- A max-only cell has coupled coordinates, even for just two items.
theorem maxOnlyGap :
    (∃ y : Nat, max 0 y = 1) ∧ (∃ x : Nat, max x 0 = 1) ∧
      max (0 : Nat) 0 ≠ 1 := by
  exact ⟨⟨1,rfl⟩,⟨1,rfl⟩,by decide⟩

-- Two colliding items A,B and a separate C.  A then B wins their cell.
def signedFailure (a b c d e f : Int) : Prop :=
  a > b ∧ e > d ∧ a + d < c + f ∧ b + e < c + f ∧
  c + f < max (max a e) (c + f)

theorem signedWitness : signedFailure 10 0 4 (-20) 1 4 := by
  unfold signedFailure
  decide

-- Two winners with lower totals 1,3. Third item in bucket zero loses.
def ascCell : Cell hash3 :=
  ⟨fun j => if j = 0 then 1 else 3, fun j => if j = 0 then 0 else 2,
   by decide⟩
def ascRow : Row 3 := fun j => if j = 0 then 1 else if j = 1 then 0 else 3

theorem ascendingFailure :
    Fits [ascCell] [ascRow] ∧ lo [ascCell] 0 < lo [ascCell] 2 ∧
    hi [ascCell] 0 < lo [ascCell] 2 ∧ Top 2 (score [ascRow]) 0 := by
  refine ⟨.cons (by decide) .nil,by decide,by decide,?_⟩
  rintro ⟨f,u,g⟩
  have e : ∀ j, score [ascRow] 0 < score [ascRow] j → j = 2 := by decide
  have bad : (0 : Fin 2) = 1 := u 0 1 ((e _ (g 0)).trans (e _ (g 1)).symm)
  contradiction

#print axioms midpoint
#print axioms maxOnlyGap
#print axioms signedWitness
#print axioms ascendingFailure
#print axioms maxima
#print axioms bounds
#print axioms ordered
#print axioms product
#print axioms safe
#print axioms optimal
#print axioms exactWithCap
#print axioms existsCap
#print axioms exactRetrieval
#print axioms one
#print axioms snapshot
#print axioms originalFails
end SketchRank
