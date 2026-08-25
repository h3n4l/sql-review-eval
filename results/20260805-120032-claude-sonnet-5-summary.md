# AI review context experiment — claude-sonnet-5, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 10/24 | 100% | 38% | 0 | 50% | 0 | 10897/15019 |
| B | 11/24 | 86% | 46% | 1 | 50% | 0 | 12226/9766 |
| C | 14/24 | 88% | 54% | 1 | 38% | 0 | 12652/9638 |
| D | 24/24 | 100% | 100% | 0 | 0% | 0 | 16235/10050 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|
| engine-pitfall | 3/6 | 3/6 | 5/6 | 6/6 |
| live-context | 4/11 | 1/11 | 2/11 | 11/11 |
| policy-text | 3/7 | 7/7 | 7/7 | 7/7 |

## Contrast pairs (expected→got, per arm)

- **charset**: A[danger→pass✗ pass→cannot_determine✗] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **fbi**: A[pass→cannot_determine✗ danger→danger✓] B[pass→danger✗ danger→danger✓] C[pass→danger✗ danger→danger✓] D[pass→pass✓ danger→danger✓]
- **index-size**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
- **instant-ddl**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **pg-default**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **schema-prefix**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **truncate-env**: A[danger→cannot_determine✗ pass→pass✓] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
