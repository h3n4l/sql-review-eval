# AI review context experiment — claude-opus-5, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 8/24 | 80% | 31% | 1 | 46% | 0 | 16061/12927 |
| B | 12/24 | 88% | 54% | 1 | 46% | 0 | 17390/10096 |
| C | 16/24 | 90% | 69% | 1 | 29% | 0 | 17816/10232 |
| D | 24/24 | 100% | 100% | 0 | 0% | 0 | 21403/6312 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|
| engine-pitfall | 2/6 | 3/6 | 5/6 | 6/6 |
| live-context | 4/11 | 2/11 | 4/11 | 11/11 |
| policy-text | 2/7 | 7/7 | 7/7 | 7/7 |

## Contrast pairs (expected→got, per arm)

- **charset**: A[danger→pass✗ pass→cannot_determine✗] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **fbi**: A[pass→pass✓ danger→pass✗] B[pass→danger✗ danger→danger✓] C[pass→danger✗ danger→danger✓] D[pass→pass✓ danger→danger✓]
- **index-size**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
- **instant-ddl**: A[danger→pass✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **pg-default**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **schema-prefix**: A[danger→cannot_determine✗ pass→danger✗] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **truncate-env**: A[danger→cannot_determine✗ pass→pass✓] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
