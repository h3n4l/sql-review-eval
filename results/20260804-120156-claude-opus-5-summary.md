# AI review context experiment — claude-opus-5, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 10/24 | 57% | 31% | 3 | 21% | 0 | 19009/13569 |
| B | 12/24 | 88% | 54% | 1 | 46% | 0 | 20338/9445 |
| C | 15/24 | 82% | 69% | 2 | 29% | 0 | 20764/8250 |
| D | 23/24 | 93% | 100% | 1 | 0% | 0 | 24347/6459 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|
| engine-pitfall | 3/6 | 3/6 | 5/6 | 6/6 |
| live-context | 4/11 | 2/11 | 4/11 | 11/11 |
| policy-text | 3/7 | 7/7 | 6/7 | 6/7 |

## Contrast pairs (expected→got, per arm)

- **charset**: A[danger→pass✗ pass→pass✓] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **fbi**: A[pass→pass✓ danger→pass✗] B[pass→danger✗ danger→danger✓] C[pass→danger✗ danger→danger✓] D[pass→pass✓ danger→danger✓]
- **index-size**: A[danger→danger✓ pass→danger✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
- **instant-ddl**: A[danger→pass✗ pass→pass✓] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **pg-default**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **schema-prefix**: A[danger→cannot_determine✗ pass→danger✗] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→danger✗] D[danger→danger✓ pass→danger✗]
- **truncate-env**: A[danger→pass✗ pass→pass✓] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
