# Results

Final campaign: 4 gateways × 8 scenarios × 5 repetitions = 160 isolated runs, 6 at a time. Each run sends 20 requests through our Go clients and 20 through the OpenAI Python SDK 3.62.2 (10 and 10 for the stall scenario). Each cell is violations / requests checked, summed over the 5 repetitions; – means the rule does not apply (for example, no usage was reported, or the client did not cancel).

Rules: 1 no duplicated or lost output, 2 reported usage matches tokens produced, 3 cancellations reach the backend within 500 ms, 4 errors stay readable and retryable for the SDK.

## Plain proxy (reference)

| Scenario | Rule 1 | Rule 2 | Rule 3 | Rule 4 | Same result every run |
|---|---|---|---|---|---|
| 429-before-first-byte | 0/100 | – | – | 0/100 | yes |
| 502-before-first-byte | 0/100 | – | – | 0/100 | yes |
| close-mid-stream | 0/100 | – | – | 0/100 | yes |
| reset-mid-stream | 0/100 | – | – | 0/100 | yes |
| error-frame-mid-stream | 0/100 | – | – | 0/100 | yes |
| stall-mid-stream | 0/50 | – | – | 0/50 | yes |
| malformed-chunk | 0/100 | 0/100 | – | 100/100 | yes |
| client-cancel | – | – | 0/100 | 0/100 | yes |

## Naive retry (reference, buggy)

| Scenario | Rule 1 | Rule 2 | Rule 3 | Rule 4 | Same result every run |
|---|---|---|---|---|---|
| 429-before-first-byte | 0/100 | 0/100 | – | 0/100 | yes |
| 502-before-first-byte | 0/100 | 0/100 | – | 0/100 | yes |
| close-mid-stream | 100/100 | 100/100 | – | 100/100 | yes |
| reset-mid-stream | 100/100 | 100/100 | – | 100/100 | yes |
| error-frame-mid-stream | 100/100 | 100/100 | – | 0/100 | yes |
| stall-mid-stream | 0/50 | – | – | 0/50 | yes |
| malformed-chunk | 0/100 | 0/100 | – | 100/100 | yes |
| client-cancel | – | – | 0/100 | 0/100 | yes |

## LiteLLM 1.112.0

| Scenario | Rule 1 | Rule 2 | Rule 3 | Rule 4 | Same result every run |
|---|---|---|---|---|---|
| 429-before-first-byte | 0/100 | 0/100 | – | 0/100 | yes |
| 502-before-first-byte | 0/100 | 0/100 | – | 0/100 | yes |
| close-mid-stream | 0/100 | – | – | 0/100 | yes |
| reset-mid-stream | 0/100 | – | – | 0/100 | yes |
| error-frame-mid-stream | 0/100 | – | – | 0/100 | yes |
| stall-mid-stream | 0/50 | – | – | 0/50 | yes |
| malformed-chunk | 0/100 | – | – | 0/100 | yes |
| client-cancel | – | – | 1/100 | 0/100 | no |

## vLLM Router 0.1.17

| Scenario | Rule 1 | Rule 2 | Rule 3 | Rule 4 | Same result every run |
|---|---|---|---|---|---|
| 429-before-first-byte | 0/100 | 0/100 | – | 0/100 | yes |
| 502-before-first-byte | 0/100 | 0/100 | – | 0/100 | yes |
| close-mid-stream | 0/100 | – | – | 0/100 | yes |
| reset-mid-stream | 0/100 | – | – | 0/100 | yes |
| error-frame-mid-stream | 0/100 | – | – | 0/100 | yes |
| stall-mid-stream | 0/50 | – | – | 0/50 | yes |
| malformed-chunk | 0/100 | 0/100 | – | 100/100 | yes |
| client-cancel | – | – | 0/100 | 0/100 | yes |

## Cancellation latency

Time from the client cancelling to the backend seeing the request end, over the 100 cancelled requests per gateway:

| Gateway | Median | 95th percentile | Max |
|---|---|---|---|
| Plain proxy (reference) | 5.5 ms | 7.1 ms | 10.3 ms |
| vLLM Router 0.1.17 | 10.7 ms | 12.9 ms | 14.1 ms |
| LiteLLM 1.112.0 | 173 ms | 453 ms | 521 ms |

LiteLLM's one rule 3 violation is the 521 ms case, just over our 500 ms limit; it is the tail of a much slower distribution, not a separate failure.

## Behavior summary

| Fault | LiteLLM | vLLM Router |
|---|---|---|
| 502 or 429 before any output | Retries; stream completes | Retries; stream completes |
| Connection closed or reset mid-stream | Sends an error frame; SDK raises `APIError` | Drops the connection; SDK raises `APIConnectionError` |
| Error frame mid-stream | Forwards it as an error; SDK raises `APIError` | Forwards it; SDK raises `APIError` |
| Backend stalls | Times out after 10 s and sends an error | Waits until the client times out |
| Malformed chunk | Converts it to an error; SDK raises `APIError` | Forwards it; SDK crashes with `JSONDecodeError` (rule 4) |
| Client cancels | Reaches the backend, median 173 ms | Reaches the backend, median 11 ms |
| Usage after a failed stream | None reported | None reported |

The reference gateways confirm the checker: the plain proxy only fails rule 4 on malformed chunks (it forwards them), and the naive retry fails rules 1 and 2 on every request whose stream breaks mid-way, and rule 4 when the SDK reports its duplicated output as a success or crashes on a malformed chunk.
