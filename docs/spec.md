# LLM Gateway Failure Semantics

Draft 0.1, December 2026

## Abstract

An LLM gateway sits between applications and model servers and relays streaming responses. Gateways agree on the format of a successful stream (the OpenAI chat-completions streaming API), but nothing defines what a gateway must do when an upstream stream fails, a client cancels, or a backend sends something invalid. This document defines that behavior as four groups of requirements, describes how a gateway is tested against them, and reports the results for two gateways.

## Conventions

The key words MUST, MUST NOT, SHOULD, SHOULD NOT and MAY are to be interpreted as described in [RFC 2119](https://www.rfc-editor.org/rfc/rfc2119).

A gateway conforms to this document if it meets every MUST and MUST NOT requirement. SHOULD requirements are reported separately.

## Scope

This document covers streaming chat-completion requests (`"stream": true`) with a single choice, relayed by a gateway to one upstream backend at a time. It does not cover tool execution inside the gateway, rate-limit and concurrency counters, non-streaming requests, or requests with more than one choice.

## Terminology

**Request.** One chat-completion call made by a client to the gateway.

**Attempt.** One upstream call the gateway makes to serve a request. A request has one or more attempts.

**Position.** The index of a token in the output of one attempt, starting at 0.

**Commit point.** The moment the gateway sends the first content token of a request to the client. Before it, the client has received no output; after it, the request is *committed*. The term follows the [gRPC retry design](https://github.com/grpc/proposal/blob/master/A6-client-retries.md), where an RPC is committed once the client receives response headers.

**Normal completion.** The gateway ends the stream with a `finish_reason` and the `data: [DONE]` marker, without sending an error.

**Failure signal.** Either a data frame whose JSON object contains an `error` field, sent before any `[DONE]` marker, or the gateway ending the connection without a `[DONE]` marker. Before the commit point, an HTTP error status with a JSON error body is also a failure signal.

**Backend tokens.** Every token the backend generates for a request, counted over all of its attempts, including attempts that failed or were cancelled.

## 1. Output integrity

1.1. Before the commit point, a gateway MAY retry a failed attempt.

1.2. A gateway MUST NOT deliver any position of a request to the client more than once.

1.3. A gateway MUST deliver positions to the client in order and without gaps. A gateway that retries after the commit point MUST continue from the first position the client has not received; a gateway that cannot do this MUST NOT retry after the commit point.

1.4. If a stream ends before the client has received the complete output, the gateway MUST send a failure signal and MUST NOT signal normal completion.

1.5. A gateway MUST NOT deliver output of one request to another.

*Tested by:* rule I1 (`internal/checker/i1.go`). *Formal model:* `spec/tla/GatewayRetry.tla` checks 1.2 to 1.4 for every interleaving of forwards, failures and retries.

## 2. Usage accounting

2.1. When a gateway reports usage for a request, `completion_tokens` MUST equal the number of backend tokens for that request.

2.2. A gateway SHOULD report usage for a request whose stream fails or is cancelled after the backend generated tokens: to the client if the stream is still open, and in the gateway's own records otherwise.

*Tested by:* rule I2 (`internal/checker/i2.go`) for 2.1. Requirement 2.2 is measured from the event logs: backend tokens of requests for which the client received no usage.

## 3. Cancellation

3.1. When a client cancels a request or closes its connection, the gateway MUST end the request's upstream attempt within a bound *B*. This document uses *B* = 500 ms, measured from the client's cancellation to the backend observing the end of the attempt. A deployment MAY choose a different *B*.

*Tested by:* rule I3 (`internal/checker/i3.go`).

## 4. Error signaling

4.1. Every data frame a gateway sends MUST be either a valid JSON object of the streaming format or the `[DONE]` marker. A gateway MUST NOT forward an upstream frame it cannot parse; it SHOULD send a failure signal in its place.

4.2. A gateway MUST report failures in a form that a client SDK recognizes as an API error: an HTTP error status with a JSON error body before the commit point, or an error frame after it.

4.3. A gateway MUST NOT report a transient upstream failure (connection loss, reset, timeout, HTTP 429 or 5xx) with an HTTP status in the 400–499 range other than 408, 409 or 429, since clients treat those as not retryable.

4.4. A gateway SHOULD end an upstream attempt that sends no data for longer than a configured idle timeout, and send a failure signal to the client.

*Tested by:* rule I4 (`internal/checker/i4.go`), using the official [OpenAI Python SDK](https://github.com/openai/openai-python) 3.62.2 as the reference client: a requirement holds if the SDK raises an OpenAI error type rather than a parsing error, and never reports a stream with missing or duplicated output as complete. Requirement 4.4 is measured with the stall scenario.

## Conformance testing

The test system in this repository serves as the conformance suite. For each run it starts the gateway, a mock backend and two recording proxies on fresh ports:

    client ──▶ recorder ──▶ gateway ──▶ recorder ──▶ mock backend

The mock backend implements the streaming API and labels every token as `<request:attempt:position>`, so the text a client receives shows any duplicated, missing, reordered or foreign position. It injects faults on command: closing or resetting the connection, stalling, returning 502 or 429, and sending a malformed chunk, either before the first token or after a chosen number of tokens. Every component writes JSON-line events on a shared clock, and the checker evaluates the rules over each request's events.

The checker is validated against two reference gateways: a plain proxy, and a gateway that retries from the beginning after any failure. It reports no violations of 1.x for the plain proxy, and flags every request on which the retrying gateway retried after the commit point: 300 of 300 in the close, reset and error-frame scenarios.

## Conformance results

Final campaign: 8 fault scenarios, 5 repetitions each, 20 requests per run through Go clients and 20 through the OpenAI SDK (10 and 10 for the stall scenario). Counts are violations out of requests checked, summed over all runs. Every repetition gave the same result except the one LiteLLM cancellation noted below. Full numbers are in [results.md](results.md).

| Requirement | LiteLLM 1.112.0 | vLLM Router 0.1.17 |
| --- | --- | --- |
| 1.1 to 1.5 (output) | conforms: 0/650; never retries after the commit point | conforms: 0/650; never retries after the commit point |
| 2.1 (reported usage) | conforms: 0/200 | conforms: 0/300 |
| 2.2 (usage after failure, SHOULD) | not met: 6,028 backend tokens over 450 failed requests unreported | not met: 3,500 backend tokens over 350 failed requests unreported |
| 3.1 (cancellation within 500 ms) | **does not conform:** 1/100 (521 ms); median 173 ms, 95th percentile 453 ms | conforms: 0/100; median 10.7 ms |
| 4.1 to 4.3 (errors) | conforms: 0/750; malformed chunks become error frames | **does not conform:** 100/750; malformed chunks are forwarded and the SDK raises `JSONDecodeError` |
| 4.4 (idle timeout, SHOULD) | met with our configuration (`stream_timeout: 10`): error after 10 s | not met: no error until the client's own timeout (20 s) |

## Related specifications

This document applies to LLM gateways an approach other distributed systems already use.

- **HTTP** specifies when a retry is safe: a proxy MUST NOT automatically retry a request whose method is not idempotent ([RFC 9110, Section 9.2.2](https://www.rfc-editor.org/rfc/rfc9110#section-9.2.2)). An LLM request is not idempotent, and HTTP says nothing about a response that is partly delivered.
- **Kubernetes Gateway API** standardizes retries for gateways, but only "before sending a response to a client request", and lists streaming APIs as a non-goal ([GEP-1731](https://gateway-api.sigs.k8s.io/geps/gep-1731/)). LLM responses are streams by default.
- **gRPC** defines a commit point after which no retry is attempted ([A6](https://github.com/grpc/proposal/blob/master/A6-client-retries.md), [retry guide](https://grpc.io/docs/guides/retry/)). Section 1 adopts this idea for streamed tokens.
- **Kubernetes** pairs its API definition with an automated conformance suite that any vendor or user can run ([Certified Kubernetes](https://www.cncf.io/certification/software-conformance/)). This document and its test system follow the same structure.
- **Jepsen** tests databases against the consistency guarantees they claim, using fault injection ([analyses](https://jepsen.io/analyses)). Gateways make no claims about failure behavior, so this document first states the guarantees.
- **TLA+** specifications at AWS found design bugs that testing did not ([Newcombe et al., CACM 2015](https://cacm.acm.org/magazines/2015/4/184701-how-amazon-web-services-uses-formal-methods/fulltext)). Section 1 has a TLA+ model in `spec/tla/`.
