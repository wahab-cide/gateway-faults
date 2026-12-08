from manim import DOWN, UP, Create, FadeIn, FadeOut, Flash, Tex, VGroup

from _diagrams import BAD, flow, header_colors, node, tag
from _icons import chip, laptop, recorder, router, wire
from _helpers import AFFINE, MUTED, NEURON, NONLINEARITY, OUTPUT, caption, slide_header
from scenes._settings import Slide

XS = [-5.4, -2.7, 0, 2.7, 5.4]


def request_path(y=0.2):
    nodes = [
        laptop(AFFINE, scale=0.8).move_to([XS[0], y, 0]),
        recorder(NONLINEARITY).move_to([XS[1], y, 0]),
        router(NEURON, scale=0.95).move_to([XS[2], y, 0]),
        recorder(NONLINEARITY).move_to([XS[3], y, 0]),
        chip(OUTPUT, scale=0.85).move_to([XS[4], y, 0]),
    ]
    names = ["client", "recorder", "gateway", "recorder", "mock backend"]
    labels = VGroup(*(tag(n, t).set_y(y + 1.05) for n, t in zip(nodes, names)))
    rev = list(reversed(nodes))  # edges oriented backend -> client, the direction tokens travel
    back = VGroup(*(wire(a, b) for a, b in zip(rev, rev[1:])))
    return nodes, labels, back


class ArchitectureSlide(Slide):
    def construct(self):
        title = header_colors(
            slide_header("The ", "gateway", " runs unchanged between two ", "recorders"),
            {1: NEURON, 3: NONLINEARITY},
        )
        nodes, labels, back = request_path()
        note = caption(r"A mock backend streams tokens; both recorders log every frame.", -2.3, font_size=30)

        self.add(title)
        self.play(Create(back), *(FadeIn(n) for n in nodes), FadeIn(labels), run_time=1.2)
        self.play(FadeIn(note), run_time=0.5)
        self.next_slide(loop=True)
        for _ in range(3):
            flow(self, back, OUTPUT)
        self.next_slide()

        # The backend fails on command
        faults = caption(r"It fails on command: close, reset, stall, 502, 429, malformed chunk.",
                         -2.3, font_size=30)
        self.play(FadeOut(note), run_time=0.3)
        self.play(nodes[4].animate.set_stroke(BAD), back[0].animate.set_color(BAD),
                  Flash(nodes[4], color=BAD, line_length=0.3, flash_radius=0.9), run_time=0.6)
        self.play(FadeIn(faults), run_time=0.5)
        self.gate()
