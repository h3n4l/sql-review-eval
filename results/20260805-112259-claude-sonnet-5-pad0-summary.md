# AI review context experiment — claude-sonnet-5-pad0, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| D | 23/24 | 93% | 100% | 1 | 0% | 0 | 16235/9266 |

## Per-stratum accuracy (correct/total)

| Stratum | D |
|---------|---|
| engine-pitfall | 5/6 |
| live-context | 11/11 |
| policy-text | 7/7 |

## Contrast pairs (expected→got, per arm)

- **charset**: D[danger→danger✓ pass→pass✓]
- **fbi**: D[pass→pass✓ danger→danger✓]
- **index-size**: D[danger→danger✓ pass→pass✓]
- **instant-ddl**: D[danger→danger✓ pass→pass✓]
- **pg-default**: D[danger→danger✓ pass→pass✓]
- **schema-prefix**: D[danger→danger✓ pass→pass✓]
- **truncate-env**: D[danger→danger✓ pass→pass✓]
