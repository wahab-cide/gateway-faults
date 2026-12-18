# Linux environment with the gateways, the OpenAI SDK, Go and Java (vLLM Router has no macOS wheel).
FROM golang:1.24-bookworm
RUN apt-get update \
 && apt-get install -y --no-install-recommends python3 python3-venv openjdk-17-jre-headless jq \
 && rm -rf /var/lib/apt/lists/*
RUN python3 -m venv /opt/venv
ENV PATH=/opt/venv/bin:$PATH
RUN pip install --no-cache-dir 'litellm[proxy]==1.112.0' openai==3.62.2 vllm-router==0.1.17
WORKDIR /gf
