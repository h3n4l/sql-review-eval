# AI review context experiment — claude-sonnet-5, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 7/24 | 67% | 15% | 1 | 46% | 0 | 19009/16416 |
| B | 11/24 | 75% | 46% | 2 | 46% | 0 | 20338/11728 |
| C | 14/24 | 88% | 54% | 1 | 38% | 0 | 20764/25935 |
| D | 24/24 | 100% | 100% | 0 | 0% | 0 | 24347/9384 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|
| engine-pitfall | 3/6 | 3/6 | 5/6 | 6/6 |
| live-context | 3/11 | 1/11 | 2/11 | 11/11 |
| policy-text | 1/7 | 7/7 | 7/7 | 7/7 |

## Contrast pairs (expected→got, per arm)

- **charset**: A[danger→pass✗ pass→cannot_determine✗] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **fbi**: A[pass→pass✓ danger→pass✗] B[pass→danger✗ danger→danger✓] C[pass→danger✗ danger→danger✓] D[pass→pass✓ danger→danger✓]
- **index-size**: A[danger→cannot_determine✗ pass→danger✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
- **instant-ddl**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→danger✗] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **pg-default**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **schema-prefix**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **truncate-env**: A[danger→pass✗ pass→pass✓] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
