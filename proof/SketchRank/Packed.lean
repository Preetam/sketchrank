import Std
namespace Packed

-- The quantized upper ratio of runner-up b to maximum a.
def code (a b : Nat) := if b = 0 then 0 else (255*b + a - 1)/a

theorem quantize {a b : Nat} (h : b ≤ a) :
    255*b ≤ a * code a b ∧ code a b ≤ 255 := by
  unfold code
  split
  · simp_all
  · have pos : 0 < a := by omega
    have m := Nat.div_add_mod (255*b + a - 1) a
    have r := Nat.mod_lt (255*b + a - 1) pos
    constructor
    · omega
    · apply Nat.le_of_not_gt; intro h'
      have p := Nat.mul_le_mul_left a (show 256 ≤ (255*b+a-1)/a by omega)
      omega

structure Row where
  first : Nat
  second : Nat
  other : Nat
  dominates : other ≤ second
  valid : second ≤ first

def total (f : Row → Nat) (xs : List Row) := (xs.map f).sum

theorem aggregate (xs : List Row) (c : Nat)
    (cap : ∀ r ∈ xs, code r.first r.second ≤ c) :
    255 * total Row.other xs ≤ total Row.first xs * c := by
  induction xs with
  | nil => simp [total]
  | cons r xs ih =>
    have a := (quantize r.valid).1
    have b := Nat.mul_le_mul_left r.first (cap r (by simp))
    have d := r.dominates
    have e := ih (fun u hu => cap u (by simp [hu]))
    change 255 * (r.other + total Row.other xs) ≤ (r.first + total Row.first xs) * c
    rw [Nat.add_mul]
    omega

theorem safeSkip (xs : List Row) (c cutoff : Nat)
    (cap : ∀ r ∈ xs, code r.first r.second ≤ c)
    (test : total Row.first xs * c < 255 * cutoff) :
    total Row.other xs < cutoff := by
  have := aggregate xs c cap
  omega

#print axioms quantize
#print axioms aggregate
#print axioms safeSkip
end Packed

namespace Packed

-- The run is represented newest first. An earlier part of the run
-- may contribute to the stored ratio even if it is outside the query.
def runCap : List Row → Nat
  | [] => 0
  | r :: rs => max (code r.first r.second) (runCap rs)

theorem covers (rs : List Row) : ∀ r ∈ rs, code r.first r.second ≤ runCap rs := by
  induction rs with
  | nil => simp
  | cons u rs ih =>
    intro r h
    simp only [List.mem_cons] at h
    unfold runCap
    rcases h with h | h
    · subst r; exact Nat.le_max_left _ _
    · exact Nat.le_trans (ih r h) (Nat.le_max_right _ _)

theorem prefixSafe (rs : List Row) (q cutoff : Nat)
    (test : total Row.first (rs.take q) * runCap rs < 255 * cutoff) :
    total Row.other (rs.take q) < cutoff := by
  exact safeSkip _ _ _ (fun r hr => covers rs r (List.mem_of_mem_take hr)) test

#print axioms covers
#print axioms prefixSafe
end Packed
