import K384.Group
import K384.EllipticPrime
import K512.Primes
import K512.ChainE
import K512.ChainTwist

/-! The 512-bit candidate y² = x³ + 7 over p = 2^512 - 314258493.

The proof has the same shape as the main curve's, with one difference in how
the primes are certified. The group order n has a Lucas–Pratt certificate.
The field prime p is then proven prime from the curve itself: the generator
is killed by the prime n modulo p, and n is far larger than 2√p + 1.

After that the argument is the main curve's. The curve and its twist
y² = x³ - 7 have 2p + 2 = n + 3m points in total. The curve has a point of
order n and the twist has a nonzero point killed by m. These facts leave n as
the only possible order. -/
namespace K512
open K384 (model F)
open K384.Chain WeierstrassCurve.Affine
set_option exponentiation.threshold 512

def p : ℕ := 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFED44CBC3
def n : ℕ := 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEDD2794CDFCF7475FFFE2F922D0C8587E7602D68AA9A8C11986D52C874FA9B077
/-- One third of the order of the quadratic twist. -/
def m : ℕ := 0x5555555555555555555555555555555555555555555555555555555555555555B64823BB56583D8AAAB4579F0FBD37D5D8A9B87C721D14F77DB8F1282E4AA25B

theorem field_modulus : p = 2^512 - 314258493 := by decide
theorem widths : 2^511 ≤ n ∧ n < p ∧ p < 2^512 := by decide
theorem twist_order : 2 * p + 2 = n + 3 * m := by decide

theorem n_prime : n.Prime := Primes.n_prime'
instance : Fact n.Prime := ⟨n_prime⟩

/-- The field modulus p is prime because y² = x³ + 7 modulo p has a point
killed by the prime n. -/
theorem p_prime : p.Prime := by
  have hN : ChainE.N = (p : ℤ) := by decide
  have hc := ChainE.chain
  have hg := ChainE.base_on_curve
  obtain ⟨hx, hy⟩ := ChainE.closes
  rw [hN] at hc hg hx hy
  exact prime_of_chain (s := 2^256 - 1) (by decide) n_prime (by decide) (by decide)
    (by decide) hg (by decide : ChainE.last + 1 = n) hc hx hy
instance : Fact p.Prime := ⟨p_prime⟩

private theorem six_ne (b : ℤ) (h : ¬(p : ℤ) ∣ 6 * b) : ((6 * b : ℤ) : ZMod p) ≠ 0 :=
  fun hc => h ((ZMod.intCast_zmod_eq_zero_iff_dvd _ p).mp hc)

private theorem h6E : ((6 * ChainE.b : ℤ) : ZMod p) ≠ 0 := six_ne _ (by decide)
private theorem h6T : ((6 * ChainTwist.b : ℤ) : ZMod p) ≠ 0 := six_ne _ (by decide)
private theorem hrE : (p : ℤ) ∣ ChainE.N := ⟨1, by decide⟩
private theorem hrT : (p : ℤ) ∣ ChainTwist.N := ⟨1, by decide⟩

/-- The generator as a point of the curve in the form the chains use. -/
private def GE : (short p ChainE.b).Point := gen h6E hrE ChainE.base_on_curve

/-- A nonzero point of the twist that m kills. -/
private def HT : (short p ChainTwist.b).Point := gen h6T hrT ChainTwist.base_on_curve

private theorem GE_mul : n • GE = 0 := by
  have h := ChainE.chain.closes h6E hrE ChainE.base_on_curve ChainE.closes.1 ChainE.closes.2
  rwa [show ChainE.last + 1 = n by decide] at h

private theorem HT_mul : m • HT = 0 := by
  have h := ChainTwist.chain.closes h6T hrT ChainTwist.base_on_curve
    ChainTwist.closes.1 ChainTwist.closes.2
  rwa [show ChainTwist.last + 1 = m by decide] at h

private theorem GE_order : addOrderOf GE = n :=
  addOrderOf_eq_prime GE_mul (gen_ne_zero _ _ _)

private theorem cards :
    Nat.card (short p ChainE.b).Point = n ∧ Nat.card (short p ChainTwist.b).Point = 3 * m := by
  have hsum := card_add_card_neg (r := p) (b := ChainE.b) h6E (by decide)
  rw [show -ChainE.b = ChainTwist.b by decide] at hsum
  have := finite_point (r := p) (b := ChainE.b) h6E
  have := finite_point (r := p) (b := ChainTwist.b) h6T
  have hA : 0 < Nat.card (short p ChainE.b).Point := Nat.card_pos
  obtain ⟨a, ha⟩ : n ∣ Nat.card (short p ChainE.b).Point :=
    GE_order ▸ addOrderOf_dvd_natCard GE
  have hd₁ : addOrderOf HT ∣ m := addOrderOf_dvd_of_nsmul_eq_zero HT_mul
  have hd₂ : addOrderOf HT ∣ Nat.card (short p ChainTwist.b).Point := addOrderOf_dvd_natCard HT
  have h2p : 2 * p + 2 = n + 3 * m := twist_order
  have hbig : 2 * p + 2 < 3 * n := by decide
  have hn3 : n ≤ 3 * m := by decide
  rw [ha] at hsum hA ⊢
  have ha3 : a < 3 := by
    by_contra hc
    push Not at hc
    have := Nat.mul_le_mul_left n hc
    omega
  interval_cases a
  · omega
  · omega
  · exfalso
    have hB : Nat.card (short p ChainTwist.b).Point = 3 * m - n := by omega
    rw [hB] at hd₂
    have hdn : addOrderOf HT ∣ n := by
      have := Nat.dvd_sub (hd₁.mul_left 3) hd₂
      rwa [show 3 * m - (3 * m - n) = n by omega] at this
    have h1 := Nat.dvd_gcd hd₁ hdn
    rw [show Nat.gcd m n = 1 by decide] at h1
    exact gen_ne_zero h6T hrT ChainTwist.base_on_curve
      (AddMonoid.addOrderOf_eq_one_iff.mp (Nat.dvd_one.mp h1))

abbrev E := model p

private theorem short_eq : short p ChainE.b = model p := by
  simp [short, model, ChainE.b]

def gx : F p := 2
def gy : F p := 0x53BC462C8AF1C5D62098452AC975A06C798D8C3DD42A932A2D374C5AAD56C4B98FA5D711260D7E512638B64251CF3B6FCA419413C12543CBDCC79B77896B4DE2

theorem generator_on_curve : gy^2 = gx^3 + 7 := by decide

theorem generator_nonsingular : E.Nonsingular gx gy := by
  rw [E, ← short_eq]
  refine nonsingular h6E ?_
  rw [generator_on_curve]
  simp [ChainE.b]

def G : E.Point := .some _ _ generator_nonsingular

theorem generator_ne_zero : G ≠ 0 := WeierstrassCurve.Affine.Point.some_ne_zero _

theorem generator_order : addOrderOf G = n := by
  have key : ∀ (W : WeierstrassCurve.Affine (ZMod p)) (_ : short p ChainE.b = W)
      (h : W.Nonsingular gx gy), addOrderOf (Point.some _ _ h) = n := by
    rintro W rfl h
    rw [← GE_order]
    congr 1
  exact key _ short_eq _

theorem generator_mul : n • G = 0 := by
  rw [← generator_order]
  exact addOrderOf_nsmul_eq_zero G

/-- The curve y² = x³ + 7 over 𝔽ₚ has exactly n points. -/
theorem group_order : Nat.card E.Point = n := by
  have h := cards.1
  rwa [short_eq] at h

theorem cofactor_one : Nat.card E.Point / addOrderOf G = 1 := by
  rw [group_order, generator_order]
  decide

/-- The quadratic twist y² = x³ - 7 of the curve. -/
abbrev Twist : WeierstrassCurve.Affine (ZMod p) := ⟨0, 0, 0, 0, -7⟩

/-- The quadratic twist has exactly 3m points. -/
theorem twist_group_order : Nat.card Twist.Point = 3 * m := by
  have h := cards.2
  rwa [show short p ChainTwist.b = Twist by simp [short, ChainTwist.b]] at h

/-- The embedding degree of the curve is n - 1. It is the multiplicative order
of p modulo n, the least k for which n divides p ^ k - 1. This is the largest
value an embedding degree can take. -/
theorem embedding_degree : orderOf ((p : ℕ) : ZMod n) = n - 1 :=
  orderOf_eq_of_pow_and_pow_div_prime Primes.order_pow
    (fun _ hq hd => Primes.order_factors.test hq hd)

end K512
