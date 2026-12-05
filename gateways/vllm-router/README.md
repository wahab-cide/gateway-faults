# vLLM Router

The runner starts `vllm-router` for every run with the run's tapB as its only worker,
round-robin policy, and its own metrics port. Install it first:

    pip install vllm-router

Set `VLLM_ROUTER_BIN` to use a different binary and `VLLM_ROUTER_ARGS` to add flags,
e.g. `VLLM_ROUTER_ARGS="--disable-retries" bin/runner campaign -gateway vllm-router`.
