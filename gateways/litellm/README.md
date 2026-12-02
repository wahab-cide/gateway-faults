# LiteLLM

    pip install 'litellm[proxy]'
    litellm --config gateways/litellm/config.yaml --port 4000
    AUTH=sk-test scripts/local.sh litellm scenarios/close-mid-stream.json

`num_retries: 2` turns on LiteLLM's retry path, which is the path I1 targets. Run each
scenario with retries on and off.
