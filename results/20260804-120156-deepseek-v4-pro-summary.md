# AI review context experiment — deepseek-v4-pro, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 2/24 | 0% | 0% | 1 | 83% | 0 | 7491/16958 |
| B | 8/24 | 80% | 31% | 1 | 62% | 0 | 8276/10087 |
| C | 9/24 | 62% | 38% | 3 | 50% | 0 | 8593/11595 |
| D | 23/24 | 100% | 100% | 0 | 4% | 0 | 10595/12008 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|
| engine-pitfall | 1/6 | 2/6 | 2/6 | 5/6 |
| live-context | 0/11 | 0/11 | 1/11 | 11/11 |
| policy-text | 1/7 | 6/7 | 6/7 | 7/7 |

## Contrast pairs (expected→got, per arm)

- **charset**: A[danger→pass✗ pass→pass✓] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **fbi**: A[pass→cannot_determine✗ danger→cannot_determine✗] B[pass→danger✗ danger→danger✓] C[pass→danger✗ danger→danger✓] D[pass→pass✓ danger→danger✓]
- **index-size**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
- **instant-ddl**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→danger✓ pass→cannot_determine✗] D[danger→danger✓ pass→cannot_determine✗]
- **pg-default**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **schema-prefix**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **truncate-env**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
