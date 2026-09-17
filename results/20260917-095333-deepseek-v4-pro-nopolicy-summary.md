# AI review context experiment — deepseek-v4-pro, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| D | 2/2 | 100% | 100% | 0 | 0% | 0 | 1096/2489 |

## Per-stratum accuracy (correct/total)

| Stratum | D |
|---------|---|
| live-context | 2/2 |

## Contrast pairs (expected→got, per arm)

- **literal-column-type**: D[pass→pass✓ danger→danger✓]
