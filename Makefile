IMAGE    ?= gf-demo
OUT      ?= /tmp/demo
PARALLEL ?= 4
RECORDED ?= runs/campaign-20261205-175458/naive-retry/close-mid-stream-175728-5d7676

.PHONY: build test vet fmt image shell tools model selftest duplicate live compare recorded cancel demo

build:
	go build -o bin/ ./cmd/...

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

# Docker image with LiteLLM, vLLM Router, the OpenAI SDK, Go and Java.
# vLLM Router ships Linux wheels only, so on macOS everything runs in this image.
image:
	docker build -t $(IMAGE) .

# Shell in the image with the repo mounted at /gf. The targets below run inside it.
shell:
	docker run --rm -it -v "$(CURDIR)":/gf $(IMAGE) bash

tools: build
	which litellm vllm-router java
	python3 -c "import openai; print('openai', openai.__version__)"

# Model-check spec section 1 under each retry policy.
model:
	spec/tla/check.sh

# Run the passthrough and naive-retry reference gateways through the built-in scenarios.
selftest: build
	bin/runner selftest -parallel $(PARALLEL) -out $(OUT)

# Token positions received by one naive-retry request after a mid-stream close.
duplicate:
	@d=$$(ls -d $(OUT)/selftest-*/naive-retry/close-mid-stream-* | head -1); \
	jq -r 'select(.kind=="done") | .data.text' $$d/sdk.jsonl | head -1 | grep -o ':[0-9]:[0-9]*>' | tr '\n' ' '; echo

# Both gateways on the malformed-chunk scenario.
live: build
	bin/runner run -gateway vllm-router -scenario scenarios/malformed-chunk.json -out $(OUT)
	bin/runner run -gateway litellm -scenario scenarios/malformed-chunk.json -out $(OUT)

# Exceptions the OpenAI SDK raised behind each gateway in those runs.
compare:
	@for g in vllm-router litellm; do echo "== $$g"; \
	jq -r 'select(.kind=="done") | "\(.data.exc_type) openai_error=\(.data.openai_error)"' $(OUT)/$$g/malformed-chunk-*/sdk.jsonl | sort | uniq -c; done

# Both gateways on the client-cancel scenario.
cancel: build
	bin/runner run -gateway vllm-router -scenario scenarios/client-cancel.json -out $(OUT)
	bin/runner run -gateway litellm -scenario scenarios/client-cancel.json -out $(OUT)

# Re-check a run from the recorded campaign.
recorded: build
	bin/runner check $(RECORDED)

demo: model selftest duplicate live compare recorded
