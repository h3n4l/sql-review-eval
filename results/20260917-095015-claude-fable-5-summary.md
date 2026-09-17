# AI review context experiment — claude-fable-5, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 0/2 | n/a | n/a | 0 | n/a | 2 | 1012/0 |
| B | 0/2 | n/a | n/a | 0 | n/a | 2 | 1138/0 |
| C | 0/2 | n/a | n/a | 0 | n/a | 2 | 1198/0 |
| D | 0/2 | n/a | n/a | 0 | n/a | 2 | 1578/0 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|

## Contrast pairs (expected→got, per arm)


## Errors

- context-implicit-cast-bigint-mysql-pass arm A: refusal
- context-implicit-cast-bigint-mysql-pass arm B: refusal
- context-implicit-cast-bigint-mysql-pass arm C: refusal
- context-implicit-cast-bigint-mysql-pass arm D: refusal
- context-implicit-cast-varchar-mysql arm A: refusal
- context-implicit-cast-varchar-mysql arm B: refusal
- context-implicit-cast-varchar-mysql arm C: refusal
- context-implicit-cast-varchar-mysql arm D: refusal
