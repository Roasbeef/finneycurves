/-
`foldCarry` of field.go, as Goose translates it, computes what the extracted
limb model `K384.Limbs.Gen.foldCarry` says it computes.
-/
import K384Goose.Proof.Add64
import Perennial.Proof.encoding.binary.Base
import K384Goose.GeneratedProof.github_com.roasbeef.finneycurves
import K384.Limbs.Field

noncomputable section

namespace Perennial

open Iris Iris.BI Iris.ProgramLogic Iris.Std Iris.ProofMode

/-- The limb model of `foldCarry`, with every word operation written out. -/
theorem foldCarry_nat (r0 r1 r2 r3 r4 r5 c m n0 n1 n2 n3 n4 n5 : Nat)
    (hm : m = c * 225114369 % 2 ^ 64)
    (h0 : n0 = (r0 + m + 0) / 2 ^ 64) (h1 : n1 = (r1 + 0 + n0) / 2 ^ 64)
    (h2 : n2 = (r2 + 0 + n1) / 2 ^ 64) (h3 : n3 = (r3 + 0 + n2) / 2 ^ 64)
    (h4 : n4 = (r4 + 0 + n3) / 2 ^ 64) (h5 : n5 = (r5 + 0 + n4) / 2 ^ 64) :
    ((((r0 + m) % 2 ^ 64 + 0) % 2 ^ 64 + n5 * 225114369 % 2 ^ 64) % 2 ^ 64,
      ((r1 + 0) % 2 ^ 64 + n0) % 2 ^ 64, ((r2 + 0) % 2 ^ 64 + n1) % 2 ^ 64,
      ((r3 + 0) % 2 ^ 64 + n2) % 2 ^ 64, ((r4 + 0) % 2 ^ 64 + n3) % 2 ^ 64,
      ((r5 + 0) % 2 ^ 64 + n4) % 2 ^ 64) =
    K384.Limbs.Gen.foldCarry r0 r1 r2 r3 r4 r5 c := by
  unfold K384.Limbs.Gen.foldCarry K384.Limbs.wmul K384.Limbs.addLo K384.Limbs.addCy
    K384.Limbs.wadd
  simp only [Prod.mk.injEq]
  refine ⟨?_, ?_, ?_, ?_, ?_, ?_⟩ <;> omega

theorem w64_K_toNat : (W64 225114369).toNat = 225114369 := by simp [W64]

theorem w64_zero_toNat : (W64 0).toNat = 0 := by simp [W64]

/-- The sum word of an `Add64` whose second operand is zero. -/
theorem carry_word_toNat (r k : w64) :
    (r + W64 0 + k).toNat = ((r.toNat + 0) % 2 ^ 64 + k.toNat) % 2 ^ 64 := by
  rw [BitVec.toNat_add, BitVec.toNat_add, w64_zero_toNat]

/-- The low word after both folds. -/
theorem low_word_toNat (r c k : w64) :
    (r + c * W64 225114369 + W64 0 + k * W64 225114369).toNat =
      (((r.toNat + (c * W64 225114369).toNat) % 2 ^ 64 + 0) % 2 ^ 64 +
        k.toNat * 225114369 % 2 ^ 64) % 2 ^ 64 := by
  rw [BitVec.toNat_add, BitVec.toNat_add, BitVec.toNat_add, w64_zero_toNat,
    BitVec.toNat_mul k, w64_K_toNat]

open math.bits in
/-- The words Goose's `foldCarry` leaves in the array are the ones the limb
model computes. Each carry is zero or one, which is what lets the Go carry
formula be read as a division. -/
theorem foldCarry_words (r0 r1 r2 r3 r4 r5 c k0 k1 k2 k3 k4 k5 : w64)
    (e0 : k0 = add64Carry r0 (c * W64 225114369) (W64 0))
    (e1 : k1 = add64Carry r1 (W64 0) k0) (e2 : k2 = add64Carry r2 (W64 0) k1)
    (e3 : k3 = add64Carry r3 (W64 0) k2) (e4 : k4 = add64Carry r4 (W64 0) k3)
    (e5 : k5 = add64Carry r5 (W64 0) k4) :
    ((r0 + c * W64 225114369 + W64 0 + k5 * W64 225114369).toNat,
      (r1 + W64 0 + k0).toNat, (r2 + W64 0 + k1).toNat, (r3 + W64 0 + k2).toNat,
      (r4 + W64 0 + k3).toNat, (r5 + W64 0 + k4).toNat) =
    K384.Limbs.Gen.foldCarry r0.toNat r1.toNat r2.toNat r3.toNat r4.toNat r5.toNat c.toNat := by
  have hK := w64_K_toNat
  have hZ := w64_zero_toNat
  have b0 := r0.isLt
  have b1 := r1.isLt
  have b2 := r2.isLt
  have b3 := r3.isLt
  have b4 := r4.isLt
  have b5 := r5.isLt
  have bc := (c * W64 225114369).isLt
  have h0 := add64Carry_toNat r0 (c * W64 225114369) (W64 0) (by rw [hZ]; exact Nat.zero_le 1)
  rw [← e0, hZ] at h0
  have h1 := add64Carry_toNat r1 (W64 0) k0 (by omega)
  rw [← e1, hZ] at h1
  have h2 := add64Carry_toNat r2 (W64 0) k1 (by omega)
  rw [← e2, hZ] at h2
  have h3 := add64Carry_toNat r3 (W64 0) k2 (by omega)
  rw [← e3, hZ] at h3
  have h4 := add64Carry_toNat r4 (W64 0) k3 (by omega)
  rw [← e4, hZ] at h4
  have h5 := add64Carry_toNat r5 (W64 0) k4 (by omega)
  rw [← e5, hZ] at h5
  have key := foldCarry_nat r0.toNat r1.toNat r2.toNat r3.toNat r4.toNat r5.toNat c.toNat
    (c * W64 225114369).toNat k0.toNat k1.toNat k2.toNat k3.toNat k4.toNat k5.toNat
    (by rw [BitVec.toNat_mul, hK]) h0 h1 h2 h3 h4 h5
  rw [low_word_toNat, carry_word_toNat r1, carry_word_toNat r2, carry_word_toNat r3,
    carry_word_toNat r4, carry_word_toNat r5]
  exact key

section proof
variable [GooseExts] [GooseSemantics] [GooseInterp]
variable [go_gctx : GoGlobalContext]
variable {hlc : HasLC} {GF : BundledGFunctors} [hG : HeapGS hlc GF]
variable [sem : go.Semantics]
variable [package_sem : github_com.roasbeef.finneycurves.Assumptions]

/-- `foldCarry` reads no package variable, so its proof needs nothing from the
package's initialization. -/
instance isPkgInit_inst : IsPkgInit (IProp GF) pkg_id.github_com.roasbeef.finneycurves :=
  define_is_pkg_init iprop(True)
instance get_isPkgInit_wf_inst :
    GetIsPkgInitWf (IProp GF) pkg_id.github_com.roasbeef.finneycurves :=
  build_get_is_pkg_init_wf

open github_com.roasbeef.finneycurves in
/-- Goose's translation of `foldCarry` cannot panic or get stuck, and when it
returns it leaves in the array the six words that `K384.Limbs.Gen.foldCarry` computes from the
old contents and `c`. -/
theorem wp_foldCarry (r : Loc) (r0 r1 r2 r3 r4 r5 c : w64) :
    {{ isPkgInit (PROP := IProp GF) pkg_id.github_com.roasbeef.finneycurves ∗
       r ↦ (array.mk 6 [r0, r1, r2, r3, r4, r5] : GoArray w64 6) }}
      (App (App (Val (@! foldCarry)) (Val #r)) (Val #c))
    {{ (s0 s1 s2 s3 s4 s5 : w64), RET #();
       r ↦ (array.mk 6 [s0, s1, s2, s3, s4, s5] : GoArray w64 6) ∗
       ⌜(s0.toNat, s1.toNat, s2.toNat, s3.toNat, s4.toNat, s5.toNat) =
         K384.Limbs.Gen.foldCarry r0.toNat r1.toNat r2.toNat r3.toNat r4.toNat r5.toNat
           c.toNat⌝ }} := by
  wp_start as Hr
  wp_auto
  icases array_acc (V := w64) _ (sint.Z (W64 0)) _ _ _ r0 (by decide)
    (by simp (disch := decide) only [encoding.binary.sint_W64_lit]; simp) $$ Hr with ⟨He, Hr⟩
  simp (disch := decide) only [encoding.binary.sint_W64_lit]
  wp_auto
  wp_apply math.bits.wp_Add64
  ihave Hr := Hr $$ %_ He
  simp (disch := decide) only [encoding.binary.sint_W64_lit, Int.reduceToNat, List.set_cons_zero]
  icases array_acc (V := w64) _ (sint.Z (W64 1)) _ _ _ r1 (by decide)
    (by simp (disch := decide) only [encoding.binary.sint_W64_lit]; simp) $$ Hr with ⟨He, Hr⟩
  simp (disch := decide) only [encoding.binary.sint_W64_lit]
  wp_auto
  wp_apply math.bits.wp_Add64
  ihave Hr := Hr $$ %_ He
  simp (disch := decide) only [encoding.binary.sint_W64_lit, Int.reduceToNat, List.set_cons_zero,
    List.set_cons_succ]
  icases array_acc (V := w64) _ (sint.Z (W64 2)) _ _ _ r2 (by decide)
    (by simp (disch := decide) only [encoding.binary.sint_W64_lit]; simp) $$ Hr with ⟨He, Hr⟩
  simp (disch := decide) only [encoding.binary.sint_W64_lit]
  wp_auto
  wp_apply math.bits.wp_Add64
  ihave Hr := Hr $$ %_ He
  simp (disch := decide) only [encoding.binary.sint_W64_lit, Int.reduceToNat, List.set_cons_zero,
    List.set_cons_succ]
  icases array_acc (V := w64) _ (sint.Z (W64 3)) _ _ _ r3 (by decide)
    (by simp (disch := decide) only [encoding.binary.sint_W64_lit]; simp) $$ Hr with ⟨He, Hr⟩
  simp (disch := decide) only [encoding.binary.sint_W64_lit]
  wp_auto
  wp_apply math.bits.wp_Add64
  ihave Hr := Hr $$ %_ He
  simp (disch := decide) only [encoding.binary.sint_W64_lit, Int.reduceToNat, List.set_cons_zero,
    List.set_cons_succ]
  icases array_acc (V := w64) _ (sint.Z (W64 4)) _ _ _ r4 (by decide)
    (by simp (disch := decide) only [encoding.binary.sint_W64_lit]; simp) $$ Hr with ⟨He, Hr⟩
  simp (disch := decide) only [encoding.binary.sint_W64_lit]
  wp_auto
  wp_apply math.bits.wp_Add64
  ihave Hr := Hr $$ %_ He
  simp (disch := decide) only [encoding.binary.sint_W64_lit, Int.reduceToNat, List.set_cons_zero,
    List.set_cons_succ]
  icases array_acc (V := w64) _ (sint.Z (W64 5)) _ _ _ r5 (by decide)
    (by simp (disch := decide) only [encoding.binary.sint_W64_lit]; simp) $$ Hr with ⟨He, Hr⟩
  simp (disch := decide) only [encoding.binary.sint_W64_lit]
  wp_auto
  wp_apply math.bits.wp_Add64
  ihave Hr := Hr $$ %_ He
  simp (disch := decide) only [encoding.binary.sint_W64_lit, Int.reduceToNat, List.set_cons_zero,
    List.set_cons_succ]
  icases array_acc (V := w64) _ 0 _ _ _ (r0 + c * W64 225114369 + W64 0) (by decide)
    (by simp) $$ Hr with ⟨He, Hr⟩
  wp_auto
  ihave Hr := Hr $$ %_ He
  simp (disch := decide) only [Int.reduceToNat, List.set_cons_zero]
  iapply HΦ
  iframe Hr
  ipureintro
  exact foldCarry_words r0 r1 r2 r3 r4 r5 c _ _ _ _ _ _ rfl rfl rfl rfl rfl rfl

open github_com.roasbeef.finneycurves K384.Limbs in
/-- The same triple with the arithmetic meaning: when `(c + 1) * fieldC` is at
most 2^64, the array ends up holding a representative of the old value plus
`c * 2^384`, modulo p. -/
theorem wp_foldCarry_rep (r : Loc) (r0 r1 r2 r3 r4 r5 c : w64)
    (hc : (c.toNat + 1) * 225114369 ≤ W) :
    {{ isPkgInit (PROP := IProp GF) pkg_id.github_com.roasbeef.finneycurves ∗
       r ↦ (array.mk 6 [r0, r1, r2, r3, r4, r5] : GoArray w64 6) }}
      (App (App (Val (@! foldCarry)) (Val #r)) (Val #c))
    {{ (s0 s1 s2 s3 s4 s5 : w64), RET #();
       r ↦ (array.mk 6 [s0, s1, s2, s3, s4, s5] : GoArray w64 6) ∗
       ⌜Rep (s0.toNat, s1.toNat, s2.toNat, s3.toNat, s4.toNat, s5.toNat)
         (val6 (r0.toNat, r1.toNat, r2.toNat, r3.toNat, r4.toNat, r5.toNat) +
           W6 * c.toNat)⌝ }} := by
  iintro %Φ ⟨#Hpkg, Hr⟩ HΦ
  wp_apply wp_foldCarry $$ [$Hr] as %s0 %s1 %s2 %s3 %s4 %s5 ⟨Hr, %Heq⟩
  iapply HΦ
  iframe Hr
  ipureintro
  rw [Heq]
  exact foldCarry_spec _ _ _ _ _ _ _
    ⟨r0.isLt, r1.isLt, r2.isLt, r3.isLt, r4.isLt, r5.isLt⟩ hc

end proof

end Perennial
