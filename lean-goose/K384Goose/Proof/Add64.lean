/-
A specification of `math/bits.Add64`, proven against Goose's translation of
the Go standard library source. Perennial ships the translation and no proof
of this function, so we supply one.
-/
import Perennial.Proof.math.bits

noncomputable section

namespace Perennial

open Iris Iris.BI Iris.ProgramLogic Iris.Std

/-- The carry out of `bits.Add64`, as the Go source computes it. -/
def math.bits.add64Carry (x y c : w64) : w64 :=
  (x &&& y ||| (x ||| y) &&& ~~~(x + y + c)) >>> W64 63

/-- The sum word of `bits.Add64` is the sum modulo 2^64. -/
theorem math.bits.add64_sum_toNat (x y c : w64) :
    (x + y + c).toNat = (x.toNat + y.toNat + c.toNat) % 2 ^ 64 := by
  simp only [BitVec.toNat_add]
  omega

theorem math.bits.w64_63_toNat : (W64 63).toNat = 63 := by simp [W64]

/-- Shifting a word right by 63 leaves its top bit. -/
theorem math.bits.shr63_toNat (t : w64) :
    (t >>> W64 63).toNat = if t.msb then 1 else 0 := by
  rw [BitVec.ushiftRight_eq', BitVec.toNat_ushiftRight, math.bits.w64_63_toNat,
    Nat.shiftRight_eq_div_pow, BitVec.msb_eq_decide]
  have := t.isLt
  split <;> rename_i h <;> simp only [decide_eq_true_eq] at h <;> omega

/-- The carry word of `bits.Add64` is the sum divided by 2^64, for a carry in
of zero or one. The Go formula takes the top bit of
`(x & y) | ((x | y) &^ sum)`, and the proof reads each top bit as a comparison
with 2^63. -/
theorem math.bits.add64Carry_toNat (x y c : w64) (hc : c.toNat ≤ 1) :
    (math.bits.add64Carry x y c).toNat = (x.toNat + y.toNat + c.toNat) / 2 ^ 64 := by
  have hs := math.bits.add64_sum_toNat x y c
  have hx := x.isLt
  have hy := y.isLt
  unfold math.bits.add64Carry
  rw [math.bits.shr63_toNat, BitVec.msb_or, BitVec.msb_and, BitVec.msb_and, BitVec.msb_or,
    BitVec.msb_not]
  simp only [BitVec.msb_eq_decide, hs]
  generalize x.toNat = X at *
  generalize y.toNat = Y at *
  generalize c.toNat = C at *
  split <;> rename_i h <;>
    simp only [Bool.or_eq_true, Bool.and_eq_true, decide_eq_true_eq, decide_eq_false_iff_not,
      Bool.not_eq_eq_eq_not, Bool.not_true] at h <;> omega

section proof
variable [GooseExts] [GooseSemantics] [GooseInterp]
variable [go_gctx : GoGlobalContext]
variable {hlc : HasLC} {GF : BundledGFunctors} [hG : HeapGS hlc GF]
variable [sem : go.Semantics]
variable [package_sem : math.bits.Assumptions]

/-- `Add64(x, y, c)` returns the sum word and the carry word. -/
theorem math.bits.wp_Add64 (x y c : w64) :
    {{ isPkgInit (PROP := IProp GF) pkg_id.math.bits }}
      (App (App (App (Val (@! math.bits.Add64)) (Val #x)) (Val #y)) (Val #c))
    {{ RET (PairV #(x + y + c) #(math.bits.add64Carry x y c)); True }} := by
  wp_start
  wp_auto
  unfold math.bits.add64Carry
  wp_end

end proof

end Perennial
