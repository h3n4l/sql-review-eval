# AI review context experiment — deepseek-v4-flash, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 2/24 | 50% | 8% | 1 | 79% | 0 | 9387/37066 |
| B | 7/24 | 71% | 38% | 2 | 62% | 0 | 10172/15431 |
| C | 10/24 | 71% | 38% | 2 | 50% | 0 | 10489/20684 |
| D | 23/24 | 93% | 100% | 1 | 0% | 0 | 12491/18067 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|
| engine-pitfall | 0/6 | 0/6 | 3/6 | 5/6 |
| live-context | 2/11 | 0/11 | 1/11 | 11/11 |
| policy-text | 0/7 | 7/7 | 6/7 | 7/7 |

## Contrast pairs (expected→got, per arm)

- **charset**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **fbi**: A[pass→cannot_determine✗ danger→cannot_determine✗] B[pass→danger✗ danger→danger✓] C[pass→danger✗ danger→danger✓] D[pass→pass✓ danger→danger✓]
- **index-size**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
- **instant-ddl**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→danger✓ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
- **pg-default**: A[danger→cannot_determine✗ pass→pass✓] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **schema-prefix**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→danger✓ pass→pass✓] C[danger→danger✓ pass→pass✓] D[danger→danger✓ pass→pass✓]
- **truncate-env**: A[danger→cannot_determine✗ pass→cannot_determine✗] B[danger→cannot_determine✗ pass→cannot_determine✗] C[danger→cannot_determine✗ pass→cannot_determine✗] D[danger→danger✓ pass→pass✓]
