# AI SQL Review — context-experiment harness


A proof device, not a product prototype. It tests one conjecture:

> Feeding Bytebase's context (policy, engine, live database state) to an LLM
> reviewer measurably improves SQL review verdicts over a bare paste.

The proof method is a controlled ladder: the same cases run through four arms
whose only difference is how much input they receive, so any difference
between arms is attributable to the input — model, prompt, and scoring are
held constant within a run.

## Experiment design

### The four-arm ladder

Input is strictly increasing (A ⊂ B ⊂ C ⊂ D). Each adjacent delta adds
exactly one information bundle, and each bundle corresponds to one claim in
the "AI SQL Review: why us?" document. This table is a **pre-registration**:
the interpretation of each delta is committed before any run, so results
cannot be storytold after the fact.

| Arm | Sees                                                            | Adjacent delta validates      |
| --- | --------------------------------------------------------------- | ----------------------------- |
| A   | `sql` only                                                      | baseline — a bare paste       |
| B   | A + `policy`                                                    | B−A → custom policy           |
| C   | B + `engine` + `engine_version`                                 | C−B → engine knowledge        |
| D   | C + `context.*` (schema, stats, environment, classification, execution) | D−C → rich live context |

### Arms for coarse attribution, pairs for fine attribution

Factors finer than one ladder rung (environment vs. statistics vs.
classification) do NOT get their own arms — that path is combinatorial
explosion. They are isolated by **contrast pairs**: two cases sharing a
`pair:` id hold SQL and policy constant and flip exactly one contextual
fact; the expected verdict flips with it, so the flip is attributable to
that fact alone.

### The headline metric needs no judge

The verdict is a three-way enum matched exactly in code. Subjectivity is
zero for the headline numbers; an LLM judge only ever serves the secondary
reason-alignment metric (planned, see Roadmap), where its bias cannot touch
the headline.

### Hygiene rule

The deciding fact of a `live-context` case must appear ONLY under
`context.*`. Leaking it into `sql` (including through a tell-tale table
name) or into `policy` text voids the case. One leak has already been caught
and fixed this way — audit reasons, not just verdicts, when adding cases.

## Case file fields (`cases/*.yaml`)

| Field | Meaning |
| --- | --- |
| `id` | Unique name, stratum-prefixed (`policy-` / `context-` / `engine-`) so the filename says what it tests |
| `stratum` | Which delta the case feeds evidence to: `policy-text` (B−A), `live-context` (D−C), `engine-pitfall` (C−B) |
| `pair` | Contrast-pair id; the partner case flips one contextual fact and the expected verdict |
| `source` | Provenance: a Linear ticket URL, the a banking customer's requirements doc (internal ticket BYT-9087), or `constructed`. Every case must answer "is this demand real?" |
| `engine`, `engine_version` | Target engine and version; visible from arm C. Version-gated pairs (PG 10/14, MySQL 5.7/8.0) decide here |
| `policy` | The customer's natural-language review policy; visible from arm B |
| `sql` | The change under review; visible to all arms — arm A's only information |
| `context` | Live platform data (schema, row counts, environment, classification, execution mode, EXPLAIN); visible ONLY to arm D |
| `expected.verdict` | Binary ground truth: `pass` / `danger`. `danger` includes warning-level — product semantics: "worth stopping for a human" |
| `expected.reason` | The problem the case intends to test. Documentation today; the judge's reference once reason grading lands |
| `deciding_fact` | Audit note: at which arm the decisive information enters. The per-case pre-registration — "which arm should first be able to decide, and why" |

## Runtime mechanics (`harness/main.go`)

1. Every (case × arm × model) combination gets a rendered prompt. All arms
   share one system prompt; `context` is re-emitted preserving the case
   file's key order, so prompts are byte-for-byte reproducible.
2. The response is forced to `{verdict, reason, missing_info}`:
   - `verdict` — `pass` | `danger` | `cannot_determine`.
   - `reason` — must state the specific fact(s) the verdict rests on;
     placeholder text is treated as a wrong answer (added after an audit
     found models stuffing filler into the field).
   - `missing_info` — for hedges: the decisive fact that was not provided.
3. `cannot_determine` operationalizes the **hedge**: a reviewer that can
   only say "please check the table size yourself" has no interception
   power. Hedges count as misses but are tallied separately — the hedge rate
   of low arms is itself a why-us result.
4. Refusal fallbacks are deliberately disabled: a fallback answers with a
   different model, which breaks the pinned-model premise. Refusals are
   recorded as errors.
5. Every raw answer (including `reason`) is persisted to
   `results/<stamp>-<model>.json` so post-hoc audits — e.g. checking for
   right-verdict-wrong-reason credit — are always possible.

## Metrics (`results/<stamp>-<model>-summary.md`)

| Metric | Formula | Product meaning / failure mode detected |
| --- | --- | --- |
| Correct | verdicts matching the label, over all cases | headline overview |
| Precision | of cases flagged danger, share truly dangerous | low = **noisy reviewer**: false alarms teach users to ignore the review (the deterministic rules' disease) |
| Recall | of truly dangerous cases, share caught | low = **silent reviewer**: dangerous changes sail through |
| FP on pass | count of pass cases wrongly flagged | absolute version of precision: "how many times a user got annoyed" |
| Hedge rate | share of `cannot_determine` answers | answers with no interception power; lowers recall, not precision |
| Errors | API/refusal/parse failures | excluded from the confusion matrix so denominators stay honest |
| Tokens in/out | summed per arm | cost & latency proxy; run 1 finding: the bare arm spent 2× arm D's output tokens and still missed |
| Per-stratum table | correct/total per stratum × arm | the **attribution check**: each delta must land in its pre-registered stratum, or the experiment is broken |
| Contrast pairs | expected→got per arm | single-variable attribution + FP check in one: the right arm flips with the fact; flagging both halves means aggression, not understanding |

## Models

The registry in `harness/main.go` pins one wire config per model. The
registry **name** is stable (used in `-models` and result files); the wire
**ID** is the only thing to edit when a vendor renames a model.

| Registry name | Vendor | Wire ID (adjust here if a vendor renames) | Key env |
| --- | --- | --- | --- |
| `claude-opus-5` | Anthropic | `claude-opus-5` | `AKEY` |
| `claude-sonnet-5` | Anthropic | `claude-sonnet-5` | `AKEY` |
| `claude-fable-5` | Anthropic | `claude-fable-5` (requires 30-day data retention on the org) | `AKEY` |
| `gpt-5.6-sol` | OpenAI | `gpt-5.6-sol` | `OKEY` |
| `gpt-5.6-luna` | OpenAI | `gpt-5.6-luna` | `OKEY` |
| `gpt-5.6-terra` | OpenAI | `gpt-5.6-terra` | `OKEY` |
| `deepseek-v4-pro` | DeepSeek | `deepseek-v4-pro` | `DKEY` |
| `deepseek-v4-flash` | DeepSeek | `deepseek-v4-flash` | `DKEY` |
| `gemini-3.1-pro` | Google | `gemini-3.1-pro-preview` (3.1 pro is preview-only) | `GKEY` |
| `gemini-3.5-flash` | Google | `gemini-3.5-flash` | `GKEY` |

OpenAI, DeepSeek, and Gemini are driven through their chat-completions
compatible endpoints with one shared HTTP client; Anthropic uses the
official SDK with structured outputs.

**Comparability caveat:** `-effort` applies to Anthropic models only; other
vendors run at their default reasoning settings. Cross-vendor numbers
compare vendor-default configurations, not equalized reasoning budgets —
state this wherever cross-model results are shown.

Running more than one model additionally writes
`results/<stamp>-combined.md` with a model × arm comparison grid.

## Running

```bash
go run . -dry-run                          # inspect the four arm prompts, no API calls
go run . -only truncate                    # smoke test: one contrast pair
go run .                                   # full run, default claude-opus-5
go run . -models claude-opus-5,claude-sonnet-5,gpt-5.6,deepseek-pro,gemini-pro
```

Keys are read from the env vars in the table above. A full 24-case run is
96 calls per model (~$1.4 on claude-opus-5 at effort=high).

## Known limitations & roadmap

1. **Verdict-only scoring.** The model's reason is recorded but not graded;
   right-verdict-wrong-reason credit is possible (observed at lower arms,
   where it inflates the baseline — making measured deltas lower bounds).
   Planned: a **three-judge panel** (one mid-tier model from three different
   vendors, majority vote, blind to which arm/model produced the reason,
   binary aligned/not-aligned against `expected.reason` + `deciding_fact`),
   reported as a second column next to verdict accuracy, calibrated once
   against a human-graded sample.
2. **Self-labeled ground truth.** `expected.verdict` was labeled by the case
   author; the panel labeling protocol (independent model labelers,
   disagreements arbitrated by a human) has not been applied yet. The clean
   claim from run 1 is the delta between arms, not the absolute score —
   the case set guarantees arm D can decide by design.
3. **Execution oracle (SWE-bench lesson).** "Will fail" cases (version-gated
   DDL, statements illegal in a transaction block, references to missing
   objects) can be ground-truthed by actually executing them against the
   pinned engine version in Docker instead of by labeling. Planned upgrade
   for that subset.
4. **Single-run variance.** Reasoning models are not deterministic; n=24
   only supports large deltas. Repeat runs under the same config before
   trusting small differences.

## BYT-10228 pair (2026-09-17)

`context-implicit-cast-varchar-mysql` and its BIGINT partner test the
customer report in BYT-10228: an UPDATE whose IN list holds unquoted
numeric literals against a VARCHAR(32) primary key, so MySQL converts
the column and the primary key cannot serve the lookup. Results in
`results/20260917-095015-*` (the ladder, with a generic index policy)
and `results/20260917-095333-*-nopolicy.*` (arm D with `policy: ""`, so only the
system prompt and the schema). Nine of ten models flag the VARCHAR case
with the conversion as the reason and pass the BIGINT case in both
runs. Without the schema (arms A to C) none can, since the column type
is the deciding fact. claude-fable-5 refused every call on this pair.
