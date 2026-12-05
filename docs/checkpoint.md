# Checkpoint: Fault Injection Testing of LLM Gateways

## What We Have Done

We built the core test system in Go. A mock backend stands in for [vLLM](https://github.com/vllm-project/vllm): it serves the [OpenAI streaming API](https://docs.vllm.ai/en/stable/serving/online_serving/openai_compatible_server/), streams labeled tokens (request, attempt and position), and fails on command by closing or resetting the connection, stalling, returning a 502 or 429, or sending a malformed chunk. Recording proxies sit on both sides of the gateway and log every message. A load generator runs many streaming clients at once and can cancel mid-stream. A checker merges the logs for each request and checks rules 1 (no duplicated or lost output) and 3 (cancellations reach the backend in time). Each run starts its own gateway, backend and recording proxies on fresh ports and saves its own logs, so runs never share state: we run many in parallel and can replay any run with the same faults.

To make sure the checker is right, we test it against two small gateways we wrote: a plain proxy, which must pass, and a gateway that blindly retries mid-stream failures, which must fail. The plain proxy passes every scenario, and the retrying gateway fails rule 1 on every request where a stream breaks.

We then ran six scenarios, twice each and four runs at a time, against [LiteLLM](https://github.com/BerriAI/litellm) 1.112.0 with retries on. LiteLLM retries a 502 that arrives before any output, and the client gets a complete stream. When a stream breaks mid-way, LiteLLM does not retry; it sends an error message and then the normal end-of-stream marker. When the backend stalls, LiteLLM gives up after its stream timeout, sends an error message and closes the backend connection. Cancellations reached the backend in time. Repeated runs gave the same results, and we found no violations of rules 1 or 3.

## What We Have Left

Rule 2 (reported token usage matches tokens produced) and rule 4 (error messages stay readable and retryable for real clients), including whether the official [OpenAI Python SDK](https://github.com/openai/openai-python) treats LiteLLM's error-then-end-of-stream as a failure or a success. Testing [vLLM Router](https://github.com/vllm-project/router). Repeated runs of each scenario, a results table and the written report.

## Trouble

So far LiteLLM handles the failures we injected safely, so our results may describe how gateways behave rather than list bugs. Rule 2 needs each gateway's own usage records, which every gateway exposes differently.

## Scope Changes

No. The project matches our proposal: two gateways (LiteLLM and vLLM Router) and four rules.

## Evaluation

For each gateway and scenario, we will report how many requests break each rule out of the requests checked, repeated across runs to see whether results are consistent. We will also report the checker's own accuracy on the two reference gateways, and describe each gateway's behavior on mid-stream failures, early errors and cancellations.
