import numpy as np
from manim import Create, FadeIn, LaggedStart, VGroup

from _diagrams import chain, header_colors, node
from _helpers import AFFINE, MUTED, NEURON, NONLINEARITY, OUTPUT, caption, send_data, slide_header
from scenes._settings import Slide


def mini_run(x, y):
    xs = x + np.array([-1.6, -0.8, 0, 0.8, 1.6])
    nodes = [node(xs[0], y, r=0.16, color=AFFINE, stroke_width=2), node(xs[1], y, r=0.1, color=NONLINEARITY, stroke_width=2),
             node(xs[2], y, r=0.22, color=NEURON, stroke_width=2), node(xs[3], y, r=0.1, color=NONLINEARITY, stroke_width=2),
             node(xs[4], y, r=0.16, color=OUTPUT, stroke_width=2)]
    return nodes, chain(list(reversed(nodes)), width=1.5)


class IsolationSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("Runs share nothing, so they go in ", "parallel"), {1: AFFINE})
        runs = [mini_run(x, y) for y in (1.4, 0.0, -1.4) for x in (-4.2, 0, 4.2)]
        note = caption(r"Each run gets its own ports, gateway process and logs.", -2.75, font_size=30)
        replay = caption(r"Any run can be replayed with the same faults.", -3.4, font_size=26, color=MUTED)
        self.add(title)
        self.play(LaggedStart(*(FadeIn(VGroup(*n, e)) for n, e in runs), lag_ratio=0.08), run_time=1.2)
        self.play(FadeIn(note), FadeIn(replay), run_time=0.5)
        self.next_slide(loop=True)
        for _ in range(2):
            # every run streams at once
            for k in range(4):
                send_data(self, VGroup(*(e[k] for _, e in runs)), OUTPUT, run_time=0.3)
        self.next_slide()
