# Terminal deck

The same talk as `slides/`, as a [presenterm](https://github.com/mfontanini/presenterm) deck that shows the real spec,
code, TLA+ model and recorded results. Demo blocks run real commands on the recorded final campaign: the TLC model
checker, our checker (`runner check`) and two small scripts that read the run logs.

## Setup (once)

```sh
brew install presenterm          # the slide tool
slides-term/setup.sh             # unpacks runs/final-campaign.tgz for the demos
```

The demos also need Python 3, Java (for TLC) and Go (to build `bin/runner` if it is missing).

## Present

```sh
presenterm -x slides-term/presentation.md
```

`-x` enables the demo blocks: press `ctrl+e` on a slide to run them. Arrow keys move between slides;
`ctrl+p` jumps to a slide by number. Use a terminal at least 120 columns wide; a dark theme works best.

## Demo scripts

| Script | Shows |
| --- | --- |
| `demo/tlc.sh POLICY` | TLC on `spec/tla` for one retry policy, with the counterexample trace if any |
| `demo/saw.sh RUN REQ` | the token positions one request received, by attempt, duplicates in brackets |
| `demo/check.sh RUN` | `runner check` on a recorded run |
| `demo/frames.sh RUN REQ` | malformed or error SSE frames on both sides of the gateway, and what the SDK raised |
