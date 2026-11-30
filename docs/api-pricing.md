# Pricing catalogue

`GET /api/pricing` lists the models and pricing groups available to the caller.
Read `billing_mode` first when choosing how to calculate a model's price.

## Formula-based pricing

For `billing_mode: "tiered_expr"`, use `billing_expr`. The catalogue omits
`model_ratio`, `completion_ratio`, `model_price`, and the other legacy rate
fields for these models. `quota_type` remains `0`.

For token pricing, evaluate the expression using the request and its recorded
usage, divide by 1,000,000, and multiply by the selected group's coefficient.
Look up the selected group's key in the top-level `group_ratio` object. A
model's `enable_groups` lists its enabled groups. Sign in to see the effective
coefficients for your account. With automatic group selection, use the group
that served the request.

For example, `tier("standard", p * 5 + c * 25)` with 1,000 input tokens,
200 output tokens, and a group coefficient of `0.2` costs
`(1000 * 5 + 200 * 25) / 1000000 * 0.2 = $0.002` for the tokens.

Expressions can select different tiers based on the request or context length.
When a formula prices cache reads or writes separately, exclude those tokens
from the input count if the reported input total already includes them.

## Legacy pricing

For entries without `billing_mode: "tiered_expr"`, use `model_price` when
`quota_type` is `1`, and use the model's token coefficients when it is `0`.
