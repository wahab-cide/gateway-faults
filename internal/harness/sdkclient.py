"""Streaming clients built on the official OpenAI Python SDK.

Records, per request, whether the SDK finished the stream normally or raised, which
exception it raised, the HTTP status if any, and the text it delivered. Written as
JSON-line events (component "sdk") in the same format as the Go components.
"""
import argparse
import concurrent.futures as cf
import json
import threading
import time

import openai

lock = threading.Lock()


def emit(out, nonce, kind, data):
    line = json.dumps({"ts": time.time_ns(), "component": "sdk", "nonce": nonce, "attempt": 0, "kind": kind, "data": data})
    with lock:
        out.write(line + "\n")
        out.flush()


def one(client, args, nonce, out):
    emit(out, nonce, "req_start", {"max_tokens": args.max_tokens, "sdk": "openai-python " + openai.__version__})
    text, finish, ok = [], None, False
    exc = {}
    try:
        stream = client.chat.completions.create(
            model=args.model,
            messages=[{"role": "user", "content": f"nonce={nonce} Generate tokens."}],
            stream=True,
            max_tokens=args.max_tokens,
            stream_options={"include_usage": True},
        )
        for chunk in stream:
            for ch in chunk.choices:
                if ch.delta and ch.delta.content:
                    text.append(ch.delta.content)
                if ch.finish_reason:
                    finish = ch.finish_reason
        ok = True
    except Exception as e:  # record exactly what an application would catch
        exc = {
            "exc_type": type(e).__name__,
            "openai_error": isinstance(e, openai.OpenAIError),
            "status_code": getattr(e, "status_code", None),
            "message": str(e)[:300],
        }
    emit(out, nonce, "done", {"ok": ok, "finish_reason": finish, "text": "".join(text), **exc})


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--base-url", required=True)
    p.add_argument("--api-key", default="none")
    p.add_argument("--model", default="mock")
    p.add_argument("--run", required=True)
    p.add_argument("--n", type=int, default=10)
    p.add_argument("--concurrency", type=int, default=4)
    p.add_argument("--max-tokens", type=int, default=32)
    p.add_argument("--timeout", type=float, default=30)
    p.add_argument("--out", required=True)
    args = p.parse_args()
    # max_retries=0: we want to see the raw outcome, not the SDK's own retries.
    client = openai.OpenAI(base_url=args.base_url, api_key=args.api_key, max_retries=0, timeout=args.timeout)
    with open(args.out, "a") as out, cf.ThreadPoolExecutor(args.concurrency) as pool:
        list(pool.map(lambda i: one(client, args, f"{args.run}-{i:04d}", out), range(args.n)))


if __name__ == "__main__":
    main()
