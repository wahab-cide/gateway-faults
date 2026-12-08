# Checkpoint: Fault Injection Testing of LLM Gateways

## What We Have Done

We wrote a specification of how a gateway must behave when errors occur, with one section per rule and numbered requirements, and modeled its retry rules in TLA+. The TLC model checker shows that a gateway that retries only before the first token reaches the client never duplicates or loses output, and finds a counterexample for a gateway that retries from the beginning.

We built the test system in Go to check gateways against the specification. A mock backend stands in for [vLLM](https://github.com/vllm-project/vllm): it serves the [OpenAI streaming API](https://docs.vllm.ai/en/stable/serving/online_serving/openai_compatible_server/), streams labeled tokens (request, attempt and position), and fails on command by closing or resetting the connection, stalling, returning a 502 or 429, or sending a malformed chunk. Recording proxies sit on both sides of the gateway and log every message. Streaming clients run many requests at once, and a second set uses the official [OpenAI Python SDK](https://github.com/openai/openai-python) to see what a real application sees. A checker merges the logs for each request and checks each rule against its section of the specification. Each run gets its own gateway, backend and ports, so runs go in parallel and replay with the same faults.

To make sure the checker is right, we test it against two small gateways we wrote: a plain proxy and a gateway that blindly retries mid-stream failures. The checker flags exactly what it should: the retrying gateway duplicates output (rule 1) and under-reports usage (rule 2), and the plain proxy passes a malformed chunk through to the SDK, which crashes (rule 4).

We ran eight scenarios, five times each and six runs at a time, against [LiteLLM](https://github.com/BerriAI/litellm) 1.112.0 and [vLLM Router](https://github.com/vllm-project/router) 0.1.17. Both retry a 502 or 429 that arrives before any output, and both forward cancellations, though LiteLLM takes a median of 173 ms against vLLM Router's 11 ms. They differ on everything else. When the backend stalls, LiteLLM times out after 10 seconds and vLLM Router waits until the client gives up. When the backend sends a malformed chunk, LiteLLM turns it into an error, but vLLM Router forwards it and the SDK crashes with a JSON parsing error, which breaks rule 4 on every request. Repeated runs gave the same results, except one LiteLLM cancellation that took 521 ms, just over our 500 ms limit.

## What We Have Left

The written report, and final changes to the slides.

## Trouble

Neither gateway retries a stream that breaks mid-way, so rules 1 and 2 never see a retry after output has started. Both gateways also send no usage when a stream fails, so the client is never told about tokens the backend already generated, and we cannot check LiteLLM's internal spend records without running it with a database.

## Scope Changes

No. The project matches our proposal: two gateways (LiteLLM and vLLM Router) and four rules.

## Evaluation

For each gateway and requirement, we report whether the gateway conforms and how many requests break the rule out of the requests checked, repeated across runs to see whether results are consistent. We also report the checker's results on the two reference gateways, and compare how the two gateways behave on mid-stream failures, early errors, stalls, malformed responses and cancellations.
