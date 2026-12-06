# Slides

Final presentation (~7 minutes) for the gateway-faults project. Built with
[Manim](https://www.manim.community/) and [manim-slides](https://github.com/jeertmans/manim-slides);
the deck tooling (`deck.py`, `_helpers.py`, `web/`) is forked from
[charlietharas/mathcqm](https://github.com/charlietharas/mathcqm), with its deploy command removed.

## Setup

    conda env create -f environment.yml
    conda activate manim

You also need LaTeX with `dvisvgm` (on macOS: `brew install --cask basictex`, then
`sudo tlmgr install standalone preview dvisvgm cm-super doublestroke relsize physics rsfs wasy wasysym setspace everysel microtype xcolor`).

## Build and present

    python deck.py build    # renders changed scenes, exports the deck
    python deck.py serve    # http://localhost:8000/ (video), /img/ (pictures)

## Files

| Path | What it is |
| --- | --- |
| `deck.toml` | Slide order and deck settings |
| `scenes/` | One Manim scene per slide |
| `_diagrams.py` | Boxes, arrows, tables and token rows used by our slides |
| `_helpers.py` | Shared text layout and palette (from mathcqm) |
| `deck.py` | Render, export and serve the deck |

The numbers on the results slides come from `docs/results.md`.
