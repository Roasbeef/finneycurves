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
