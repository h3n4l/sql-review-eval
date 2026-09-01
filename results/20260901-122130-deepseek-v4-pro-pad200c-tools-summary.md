# AI review context experiment — deepseek-v4-pro-pad200c-tools, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| D | 25/27 | 89% | 100% | 2 | 0% | 0 | 173982/43758 |

## Per-stratum accuracy (correct/total)

| Stratum | D |
|---------|---|
| engine-pitfall | 5/6 |
| live-context | 13/14 |
| policy-text | 7/7 |

## Contrast pairs (expected→got, per arm)

- **charset**: D[danger→danger✓ pass→pass✓]
- **fbi**: D[pass→danger✗ danger→danger✓]
- **index-size**: D[danger→danger✓ pass→pass✓]
- **instant-ddl**: D[danger→danger✓ pass→pass✓]
- **pg-default**: D[danger→danger✓ pass→pass✓]
- **schema-prefix**: D[danger→danger✓ pass→pass✓]
- **truncate-env**: D[danger→danger✓ pass→pass✓]
