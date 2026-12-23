# Log

Append-only. Newest entries at the bottom. Entry headings follow
`## [YYYY-MM-DD] kind | Title`, with kind one of `ingest`, `query`, `lint`
or `change`. `grep "^## \[" docs/log.md | tail -5` shows the last five.

## [2026-12-05] ingest | Original k384 write-up and Lean README

Imported `docs/k384` from the `docs/k384-curves` branch of `Roasbeef/btcd`.
The two prose documents are kept verbatim in `docs/raw/`. Re-derived every
constant with `k384 verify` and built the Lean project. All claims confirmed
except `verify.gp`, which wasn't run because PARI/GP isn't installed.
Pages: sources/original-writeup, curves/smallest-c, curves/lean-certified,
verification/lean-proofs.

## [2026-12-05] ingest | Search output up to c = 10^9

Scanned `p = 2^384 − c` for every odd `c` up to 10^8, then `p ≡ 3 (mod 4)`
up to 10^9, plus the `2^k − 2^32 − c` family at five sizes. Found the twist
cofactor floor of 3, the twist-optimal curves at `c = 3,474,933` (b = 11),
`c = 42,367,239` (b = 7, `p ≡ 1 mod 4`) and `c = 225,114,369` (b = 7,
`p ≡ 3 mod 4`), and the SECG first-hit pattern.
Pages: sources/search-data, concepts/selection-rules, concepts/twist-security,
concepts/cm-order-computation, concepts/secg-selection-rule,
concepts/two-cycle, curves/twist-optimal-b11, curves/secp384k1.

## [2026-12-05] change | Limb implementation added

Added the optimized Go package (field, scalar, group, multiplication) for
`p = 2^384 − 464289`, tested against `math/big`.
Pages: implementation/field-arithmetic, implementation/scalar-arithmetic,
implementation/point-multiplication, implementation/benchmarks.

## [2026-12-05] ingest | Independent implementation review

One adversarial review pass over the implementation and the README's
mathematical claims at commit `3494104`. No correctness bug. Six wording or
bound findings, all acted on. The reviewer showed the reciprocal split bound
is provable at 2^192.
Pages: sources/implementation-review, concepts/glv-endomorphism,
verification/status.

## [2026-12-05] change | Main curve moved to c = 225,114,369

Decision by the repo owner: the implementation targets the b = 7
twist-optimal prime instead of `c = 464,289`. Constants, addition-chain
tails and the scalar reduction (now four limbs, four rounds) changed.
Benchmarks re-run. Lean GLV proofs generated for the new prime. The review
above predates this change, which the affected pages say.
Pages: curves/secp384k1, curves/smallest-c, overview, verification/status,
implementation/scalar-arithmetic, implementation/benchmarks.

## [2026-12-05] query | Does the main curve still allow GLV and the other libsecp256k1 techniques?

Yes. Each technique depends on a property the main curve has
(`p ≡ 1 mod 3`, `p ≡ 3 mod 4`, `a = 0`, one-word fold constant, prime
order). Filed as a page listing each technique, what it needs, and whether
the repo implements it.
Pages: concepts/libsecp256k1-techniques.

## [2026-12-05] change | Docs restructured as a wiki

Split the single README into `docs/wiki/` pages with `docs/index.md`, this
log, `docs/raw/` for sources and `AGENTS.md` as the schema. Search data
moved from `data/` to `docs/raw/data/`. README reduced to an entry point.

## [2026-12-05] lint | First pass after the restructure

Checked that every relative link resolves, every wiki page is in the index
and has an inbound link, and that row counts and constants quoted in the
pages match `docs/raw/data` and `k384 params`. Re-ran `go test ./...` and
`k384 verify`.

## [2026-12-06] change | PARI/GP run, verify.gp extended

Installed PARI/GP 2.19.1 and ran `verify.gp`, extended to all four curves.
Found that PARI counts points on `j = 0` curves with the CM formula, so the
script was never an independent SEA count as the original write-up said.
Added a check that uses only Hasse's bound and random points.
Pages: verification/status, concepts/cm-order-computation,
sources/original-writeup, curves/secp384k1.

## [2026-12-06] change | Lean: main curve group order and the reciprocal split

Proved in Lean that the main curve has exactly `n` points, with `p` and `n`
prime and no hypotheses, by counting the curve and its twist together and
certifying `n` through the cycle partner. Proved the split bound for the
reciprocal rounding the Go code uses. Build and audit re-run and clean.
Pages: verification/lean-proofs, verification/status, curves/secp384k1,
concepts/glv-endomorphism.

## [2026-12-06] change | Faster field arithmetic, safegcd, Schnorr, constant-time signing

Rewrote the 768-bit product, squaring and reduction as two carry chains per
row, which nearly halved field multiplication. Added safegcd inversion in
constant-time and variable-time forms, a BIP340-shaped Schnorr scheme, and a
signing path with complete addition formulas and masked lookups. Tried Go's
experimental `simd` package: a loss for field multiplication, a win for the
table lookup. Benchmarks re-run.
Pages: implementation/field-arithmetic, implementation/inversion,
implementation/constant-time, implementation/schnorr, implementation/simd,
implementation/point-multiplication, implementation/scalar-arithmetic,
implementation/benchmarks, concepts/libsecp256k1-techniques, overview.

## [2026-12-06] ingest | Second implementation review

One adversarial pass over the Go changes since the first review. No
arithmetic bug. One finding acted on: a zero-value `PublicKey` accepted
every signature. Also stale operation counts in comments and two test
gaps, all fixed. The reviewer found no secret-dependent branch in the arm64
assembly of the signing path.
Pages: sources/second-review, verification/status, open-questions,
implementation/constant-time, implementation/schnorr.

## [2026-12-06] query | Which open questions are now closed?

Rewrote the open-questions page: eight items moved to a "settled" table
with pointers to where each answer lives, and the remaining gaps restated
(limb code not formally tied to the proofs, constant-time claim unmeasured,
exact embedding degree, blinding, the half-delta safegcd bound, batch
verification).
Pages: open-questions.

## [2026-12-06] lint | After the second round of changes

Checked links, index coverage and inbound links for all 27 wiki pages.
Re-ran `go test ./...` in both builds, `k384 verify`, `gp -fq verify.gp`,
and the Lean build and audit.

## [2026-12-05] query | What is the exact embedding degree?

GMP-ECM factored `n − 1` after PARI/GP's `factor` didn't finish. The order
of `p` modulo `n` is `n − 1`. Checked in `k384 verify` and `verify.gp` with
the factor list given, and proven in Lean (`K384.Main.embedding_degree`,
with Lucas-Pratt certificates for the factors in `MainEmbedding.lean`).
Pages: curves/secp384k1, verification/lean-proofs, verification/status,
open-questions.

## [2026-12-05] query | Can the limb code be proven in Lean?

Added `limbmodel`, which extracts nineteen straight-line functions of
`field.go` and `scalar.go` into Lean definitions, and `lean/K384/Limbs`,
which proves each returns the right residue. Two Go tests tie the model to
the source. The proof of `foldCarry` showed its documented precondition was
too weak at the edge (no caller was affected), and the comment is fixed.
Tried Goose from Perennial on the package: it translates all but eleven
statements, and linking it would need a toolchain change and a proof per
function. The README also gained a table of key and signature sizes.
Pages: verification/limb-proofs (new), verification/lean-proofs,
verification/status, open-questions, overview,
implementation/field-arithmetic, implementation/scalar-arithmetic.

## [2026-12-05] lint | After the limb proofs

Checked links, index coverage and inbound links for all 28 wiki pages.
Re-ran `go test ./...` in both builds, `k384 verify`, `gp -fq verify.gp`,
and the Lean build and audit. The three entries above carry the date they
were written on; the entries dated 2026-12-06 before them were written
earlier.

## [2026-12-05] ingest | 2-cycle partners of the b = 7 curves

A colleague asked for the search to be re-run with the secp/secq cycle
required. The cycle of primes exists for every candidate, so the new
`k384 cycle` command reports the partner's shape instead:
`docs/raw/data/p384-cycle-b7.tsv`, 2,009 rows. The main curve's partner
needs `b' = 5`. With `b' = 7` required, the main rule's first hit is
`c = 280,709,265`. The main curve is unchanged.
Pages: concepts/two-cycle, concepts/selection-rules, sources/search-data,
open-questions.

## [2026-12-05] lint | Lean 4.36

Moved the Lean project from Lean 4.26.0 and mathlib v4.26.0 to v4.36.0 of
both, the toolchain Perennial pins. The changes were mechanical:
`Point.some` takes its coordinates explicitly, one mathlib lemma lost an
argument, some names were deprecated, and two proofs in the limb files
needed a different tactic for the same step. No statement changed. The
build has 6,458 jobs and the audit still prints 62 lines with only the
standard axioms. Lake warns that the files don't use the module system,
which was left alone.
Pages: verification/lean-proofs, verification/status,
verification/limb-proofs.

## [2026-12-05] ingest | Goose and Perennial link for foldCarry

Added `lean-goose/`, a second Lake package that requires Perennial at
commit `e52e490` and the `lean/` package. Goose translated the field arithmetic
with no errors: 28 function bodies, 26 of them from `field.go`, the rest of the package
as opaque constants. Perennial and mathlib v4.36.0 build in one project,
8,577 jobs. Proven there: a specification of `bits.Add64` against Goose's
translation of the standard library, and `wp_foldCarry`, which says the
translated `foldCarry` leaves in memory exactly the words that the
extracted model `Gen.foldCarry` computes. `wp_foldCarry_rep` combines that
with `foldCarry_spec`. The audit prints only the standard axioms. The other
27 translated functions have no proof. Ran `lake build` and
`lake env lean Audit.lean` in `lean-goose/`, and `regen.sh` reproduces the
committed translation byte for byte.
Pages: verification/goose-link (new), verification/limb-proofs,
verification/status, open-questions.

## [2026-12-05] ingest | 512-bit scan and first full-rule hit

Ran `k384 search -k 512 -pmod4 3` for every `c` up to 10⁹, 12,103 rows, kept
as `docs/raw/data/p512-c-upto-1e9-pmod4-3.tsv`. The main curve's rule has
its first 512-bit hit at `c = 314,258,493`, with six more below 10⁹.
`k384 params -k 512 -c 314258493 -b 7` passes, and reports a `b = 7` cycle
partner. A one-off PARI/GP script and its output are kept as
`docs/raw/2026-12-05-p512-check.gp` and `.out`: primality of `p`, `n` and the
twist's 511-bit factor, the order by `ellcard`, the twist and the partner by
random points, and small factors of the other five orders. The embedding
degree is only shown to exceed 100,000. Nothing was implemented or proven in
Lean for this curve.
Pages: curves/secp512k1-candidate (new), concepts/selection-rules,
concepts/two-cycle, sources/search-data, open-questions.

## [2026-12-05] query | Embedding degree of the 512-bit candidate

Factored `n − 1` for `c = 314,258,493` at 512 bits. GMP-ECM found a 54-bit
factor at `B1 = 10⁵`, and PARI/GP's `factor` completed the factorization:
`2 · 3⁵ · 7 · 23`, four primes of 37 to 59 bits, and a 306-bit prime, each
proven prime by `isprime`. `p` is a primitive root modulo `n`, so the
embedding degree is `n − 1`. The script and its output are kept as
`docs/raw/2026-12-05-p512-embedding.gp` and `.out`. This corrects the
previous entry's "only shown to exceed 100,000". Not proven in Lean.
Pages: curves/secp512k1-candidate, open-questions.

## [2026-12-05] change | Lean and PARI/GP proofs for the 512-bit candidate

Added a second Lean library, `K512`, in the `lean/` package.
`lean/K512/Curve.lean` proves `p_prime`, `n_prime`, `generator_order`,
`group_order`, `cofactor_one`, `twist_group_order` and `embedding_degree`
for `p = 2⁵¹² − 314,258,493`, and `K512/Glv.lean` the six GLV theorems.
`n` has a Lucas-Pratt certificate and `p` is proven prime from the generator
chain, the reverse of the main curve, because `p − 1` didn't factor and
`n − 1` did. `lean/scripts/gen_k512.py` generates the certificate and the
two chains, and `k384 lean` gained `-k` and `-ns` flags. `gen_main.py`'s
chain writer takes the script name as a parameter, with no change to its
output. `verify.gp` gained `koblitzk` with the width as a parameter and two
blocks for the 512-bit curve. Ran `lake build` (6,471 jobs) and
`lake env lean Audit.lean` (76 lines, standard axioms only),
`gp -fq verify.gp`, `go test ./...` and `k384 verify`. `lean-goose/` was not
rebuilt. The candidate page gained implementation notes, which describe
choices and not built code.

An independent review found no soundness problem and three inaccuracies in
the new text, all fixed: the scalar fold shrinks by about four limbs per
round, not three; the note on vector lookups implied a measured AVX-512
result; and GMP-ECM is not needed for `n − 1`. That last one corrects the
previous entry and the candidate page as first pushed: PARI/GP's `factor`
returns the whole factorization in a few seconds.
Pages: curves/secp512k1-candidate, verification/lean-proofs,
verification/status, open-questions.

## [2026-12-05] change | Eight-limb package for the 512-bit candidate

Added `secp512k1/`, the root package widened to eight limbs for
`p = 2⁵¹² − 314,258,493`: field, scalars, safegcd, group law, GLV
multiplication, the constant-time signing path and Schnorr with SHA-512,
with the root package's tests ported and new ones for the wider bounds. The
masked table lookup has NEON, AVX2 and AVX-512 versions. Ran `go vet` and
`go test` on arm64 with and without `GOEXPERIMENT=simd` (98.8% statement
coverage), and the cross-compiled linux/amd64 tests on an Intel i9-13900K.
Benchmarked both curves on both machines. The raw output is in
`docs/raw/2026-12-05-bench-512`. The M4 Max was at a load average near 27,
so its figures are rough. The AVX-512 lookup has never run, since neither
machine has AVX-512. No Lean work for the eight-limb code. An independent
review of the port found no defects. Following it, added `TestWnaf` and a
log line in `TestBaseLookupVectors` that names the vector versions a run
covered (on the Intel machine: AVX2 yes, AVX-512 no).
Pages: implementation/secp512k1-package (new), implementation/benchmarks,
implementation/simd, curves/secp512k1-candidate, verification/status,
open-questions.

## [2026-12-06] change | Nickname Finney for the curve family

Gave the main curve the nickname Finney-384 and the 512-bit candidate the
nickname Finney-512, after Hal Finney, who proposed the GLV endomorphism for
secp256k1 verification in a bitcointalk post of February 2011
(https://bitcointalk.org/index.php?topic=3238.0). The systematic names and package names are unchanged. Fifth and
Octave, then Hemiola and Diapason, were considered first and dropped: Fifth
is ambiguous, Octave collides with GNU Octave, and Hemiola is also a Coq
framework from MIT. A web search on this date found no elliptic curve named
Finney. Names for each curve's 2-cycle partner are not chosen yet.
Pages: curves/secp384k1, curves/secp512k1-candidate.

## [2026-12-06] change | Nickname Hal for the 2-cycle partners

Named the 2-cycle partner of Finney-384 (`y² = x³ + 5` over F_n) Hal-384 and
the partner of Finney-512 (`y² = x³ + 7` over F_n) Hal-512, so each pair is the
surname and first name of Hal Finney. RPOW and a plain "partner" were the
alternatives. No search for other uses of the name Hal was done. Only the
Finney curves are implemented.
Pages: concepts/two-cycle, curves/secp384k1, curves/secp512k1-candidate.

## [2026-12-06] fix | Open questions: x86 SIMD wording

The SIMD entry on the open questions page said the experiments ran on arm64
only. The AVX2 lookup also ran, on an Intel i9-13900K. Only the AVX-512
lookup and IFMA multiplication are untried.
Pages: open-questions.

## [2026-12-06] change | Rename the repo to finneycurves

Renamed the repo and Go module from secp384k1 to finneycurves
(github.com/roasbeef/finneycurves), since it now holds the 384-bit curve, the
512-bit candidate and their Finney and Hal nicknames. The package names
secp384k1 and secp512k1 are unchanged. A hyphenated name was dropped because the
user preferred none. Goose keys its config file and output by the module path, so
`lean-goose/K384Goose/Code/github_com/roasbeef/` now holds `finneycurves.toml`
and the regenerated translation, which is identical to the old one apart from
the name, and `FoldCarry.lean` refers to the new namespace. Raw benchmark
files under `docs/raw/` still show the old import path, as they should.
Pages: verification/goose-link.

## [2026-12-17] query | The cubic and sextic twists and invalid-curve attacks

A reader of the write-up pointed out that a `j = 0` curve has six twists, that
an unchecked `(x, y)` can land on any of them, and that bk511 falls to an
invalid-curve attack in about 2^48 operations. Computed the six orders for
Finney-384, Finney-512, secp256k1, bk383 and bk511 with PARI/GP 2.15.4 and
factored them with trial division and GMP-ECM (up to 450 curves at
`B1 = 250000`). The bk511 figure reproduces at 2^48.1. Finney-384 comes out at
2^41.7 and Finney-512 at 2^127.1, the latter resting on two unfactored
composites. Scripts and output are in `docs/raw/2026-12-17-six-twists*`. The
twist page previously said single-coordinate ECDH lands on the quadratic
twist, which only holds for an x-only ladder, and that is corrected. The
reader's message itself is not in `docs/raw/`. `go test ./...` and
`k384 verify` were not re-run, since no code or constant changed.
Pages: concepts/twist-security, open-questions, index.

## [2026-12-17] query | Scoring every scanned curve on all six twists

Scored the 17,493 prime-order rows with `n < p` in the 384-bit and 512-bit
scans on their five wrong twists: factors below 2^20 and primality of the
rest for all of them, then ECM on the 123 best rows and rule first hits. No
row has a prime rest on all five. Among fully factored rows the best are
`c = 326,392,185` (`b = 7`, 384 bits, 2^115.9) and `c = 462,796,353`
(`b = 3`, 512 bits, 2^187.9), with large factors proven prime by PARI/GP
`isprime`. Neither is adopted or the first hit of a rule. The cost model now
counts prime powers, which moves Finney-384 to 2^41.6, Finney-512 to 2^118.6
and bk383 to 2^69.5. The lighter ECM pass of the scan misses factors the
deeper one found, so rows with unfactored composites are not ranked. Moved
the material from the twist page to its own page. `go test ./...` and
`k384 verify` were not re-run, since no code or constant changed.
Pages: concepts/six-twists (new), concepts/twist-security,
concepts/selection-rules, sources/search-data, open-questions, index.

## [2026-12-23] change | Curve page for the six-twist lead

Added a page for `c = 326,392,185` with the output of
`go run ./cmd/k384 params -c 326392185 -b 7`, stating that it is a lead and
not a candidate, and that its advantage only applies to unchecked points.
Nothing else was run.
Pages: curves/invalid-point-lead (new), concepts/six-twists, index.
