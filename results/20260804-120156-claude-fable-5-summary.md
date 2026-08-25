# AI review context experiment — claude-fable-5, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 8/24 | 100% | 23% | 0 | 46% | 0 | 19009/11062 |
| B | 9/24 | 86% | 46% | 1 | 58% | 0 | 20338/7845 |
| C | 12/24 | 86% | 46% | 1 | 46% | 0 | 20764/7344 |
| D | 22/24 | 93% | 100% | 1 | 4% | 0 | 24347/6292 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|
| engine-pitfall | 3/6 | 3/6 | 5/6 | 5/6 |
| live-context | 3/11 | 1/11 | 1/11 | 11/11 |
| policy-text | 2/7 | 5/7 | 6/7 | 6/7 |

## Contrast pairs (expected→got, per arm)

- **charset**: A[danger→pass✗ pass→cannot_determine✗] B[danger→danger✓ pass→cannot_determine✗] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **fbi**: A[pass→pass✓ danger→pass✗] B[pass→danger✗ danger→danger✓] C[pass→danger✗ danger→danger✓] D[pass→pass✓ danger→danger✓]
- **index-size**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
- **instant-ddl**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **pg-default**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **schema-prefix**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→danger✓ pass→cannot_determine✗] C[danger→danger✓ pass→cannot_determine✗] D[danger→danger✓ pass→cannot_determine✗]
- **truncate-env**: A[danger→pass✗ pass→pass✓] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
