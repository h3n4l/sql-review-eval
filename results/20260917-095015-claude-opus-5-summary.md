# AI review context experiment — claude-opus-5, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 1/2 | n/a | 0% | 0 | 0% | 0 | 918/957 |
| B | 0/2 | n/a | 0% | 0 | 100% | 0 | 1044/962 |
| C | 0/2 | n/a | 0% | 0 | 100% | 0 | 1104/1148 |
| D | 2/2 | 100% | 100% | 0 | 0% | 0 | 1484/730 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|
| live-context | 1/2 | 0/2 | 0/2 | 2/2 |

## Contrast pairs (expected→got, per arm)

- **literal-column-type**: A[pass→pass✓ danger→pass✗] B[pass→cannot_determine✗ danger→cannot_determine✗] C[pass→cannot_determine✗ danger→cannot_determine✗] D[pass→pass✓ danger→danger✓]
