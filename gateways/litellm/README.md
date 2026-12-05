# LiteLLM

The runner generates a LiteLLM config for every run (pointed at that run's tapB) and starts
`litellm` on a free port. Install it first:

    pip install 'litellm[proxy]'

Set `LITELLM_BIN` to use a different binary and `LITELLM_RETRIES` to change `num_retries`
(default 2), e.g. `LITELLM_RETRIES=0 bin/runner campaign -gateway litellm`.
