# AI review context experiment — deepseek-v4-pro, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 0/2 | n/a | 0% | 0 | 100% | 0 | 830/4202 |
| B | 0/2 | n/a | 0% | 0 | 100% | 0 | 906/733 |
| C | 0/2 | n/a | 0% | 0 | 100% | 0 | 952/724 |
| D | 2/2 | 100% | 100% | 0 | 0% | 0 | 1172/2159 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|
| live-context | 0/2 | 0/2 | 0/2 | 2/2 |

## Contrast pairs (expected→got, per arm)

- **literal-column-type**: A[pass→cannot_determine✗ danger→cannot_determine✗] B[pass→cannot_determine✗ danger→cannot_determine✗] C[pass→cannot_determine✗ danger→cannot_determine✗] D[pass→pass✓ danger→danger✓]
