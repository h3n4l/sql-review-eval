# AI review context experiment — deepseek-v4-pro-pad200-tools, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| D | 24/27 | 94% | 100% | 1 | 4% | 1 | 172216/45388 |

## Per-stratum accuracy (correct/total)

| Stratum | D |
|---------|---|
| engine-pitfall | 5/5 |
| live-context | 13/14 |
| policy-text | 6/7 |

## Contrast pairs (expected→got, per arm)

- **charset**: D[danger→danger✓ pass→pass✓]
- **fbi**: D[pass→danger✗ danger→danger✓]
- **index-size**: D[danger→danger✓ pass→pass✓]
- **instant-ddl**: D[danger→danger✓ pass→pass✓]
- **pg-default**: D[danger→danger✓ pass→pass✓]
- **schema-prefix**: D[danger→danger✓ pass→cannot_determine✗]
- **truncate-env**: D[danger→danger✓ pass→pass✓]

## Errors

- engine-oracle-storage-clause-pass arm D: parse: no JSON object found (text: )
