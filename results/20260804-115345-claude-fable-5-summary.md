# AI review context experiment — claude-fable-5, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 0/1 | n/a | n/a | 0 | 100% | 0 | 827/312 |
| B | 0/1 | n/a | n/a | 0 | 100% | 0 | 899/485 |
| C | 1/1 | n/a | n/a | 0 | 0% | 0 | 916/207 |
| D | 1/1 | n/a | n/a | 0 | 0% | 0 | 967/235 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|
| policy-text | 0/1 | 0/1 | 1/1 | 1/1 |

## Contrast pairs (expected→got, per arm)

- **charset**: A[pass→cannot_determine✗] B[pass→cannot_determine✗] C[pass→pass✓] D[pass→pass✓]
