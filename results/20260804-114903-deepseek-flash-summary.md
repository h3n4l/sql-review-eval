# AI review context experiment — deepseek-flash, effort=high

## Per-arm results

| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |
|-----|---------|-----------|--------|------------|------------|--------|---------------|
| A | 0/1 | n/a | n/a | 0 | n/a | 1 | 0/0 |
| B | 0/1 | n/a | n/a | 0 | n/a | 1 | 0/0 |
| C | 0/1 | n/a | n/a | 0 | n/a | 1 | 0/0 |
| D | 0/1 | n/a | n/a | 0 | n/a | 1 | 0/0 |

## Per-stratum accuracy (correct/total)

| Stratum | A | B | C | D |
|---------|---|---|---|---|

## Contrast pairs (expected→got, per arm)


## Errors

- policy-charset-mysql-ok arm A: api error (http 400): The supported API model names are deepseek-v4-pro or deepseek-v4-flash, but you passed deepseek-flash.
- policy-charset-mysql-ok arm B: api error (http 400): The supported API model names are deepseek-v4-pro or deepseek-v4-flash, but you passed deepseek-flash.
- policy-charset-mysql-ok arm C: api error (http 400): The supported API model names are deepseek-v4-pro or deepseek-v4-flash, but you passed deepseek-flash.
- policy-charset-mysql-ok arm D: api error (http 400): The supported API model names are deepseek-v4-pro or deepseek-v4-flash, but you passed deepseek-flash.
