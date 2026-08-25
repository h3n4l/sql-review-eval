# AI review context experiment — claude-sonnet-5-pad200c-select, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| D | 25/27 | 94% | 94% | 1 | 4% | 0 | 122153/13359 |

## Per-stratum accuracy (correct/total)

| Stratum | D |
|---------|---|
| engine-pitfall | 5/6 |
| live-context | 13/14 |
| policy-text | 7/7 |

## Contrast pairs (expected→got, per arm)

- **charset**: D[danger→danger✓ pass→pass✓]
- **fbi**: D[pass→pass✓ danger→danger✓]
- **index-size**: D[danger→danger✓ pass→pass✓]
- **instant-ddl**: D[danger→danger✓ pass→pass✓]
- **pg-default**: D[danger→danger✓ pass→pass✓]
- **schema-prefix**: D[danger→danger✓ pass→pass✓]
- **truncate-env**: D[danger→danger✓ pass→pass✓]
