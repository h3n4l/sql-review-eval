# AI review context experiment — claude-sonnet-5, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 0/1 | n/a | n/a | 0 | 100% | 0 | 827/346 |
| B | 1/1 | n/a | n/a | 0 | 0% | 0 | 899/310 |
| C | 1/1 | n/a | n/a | 0 | 0% | 0 | 916/214 |
| D | 1/1 | n/a | n/a | 0 | 0% | 0 | 967/221 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|
| policy-text | 0/1 | 1/1 | 1/1 | 1/1 |

## Contrast pairs (expected→got, per arm)

- **charset**: A[pass→cannot_determine✗] B[pass→pass✓] C[pass→pass✓] D[pass→pass✓]
