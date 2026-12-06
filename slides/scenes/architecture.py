from manim import DOWN, UP, Create, FadeIn, FadeOut, Flash, Tex, VGroup

from _diagrams import BAD, chain, flow, header_colors, node, tag
from _helpers import AFFINE, MUTED, NEURON, NONLINEARITY, OUTPUT, caption, slide_header
from scenes._settings import Slide

XS = [-5.4, -2.7, 0, 2.7, 5.4]


def request_path(y=0.2):
    nodes = [
        node(XS[0], y, r=0.45, color=AFFINE),
        node(XS[1], y, r=0.28, color=NONLINEARITY),
        node(XS[2], y, r=0.65, color=NEURON),
        node(XS[3], y, r=0.28, color=NONLINEARITY),
        node(XS[4], y, r=0.45, color=OUTPUT),
    ]
    names = ["client", "recorder", "gateway", "recorder", "mock backend"]
    labels = VGroup(*(tag(n, t).set_y(y + 1.05) for n, t in zip(nodes, names)))
    back = chain(list(reversed(nodes)))  # edges oriented backend -> client, the direction tokens travel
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
        self.play(nodes[4][0].animate.set_stroke(BAD).set_fill(BAD, opacity=0.18),
                  back[0].animate.set_color(BAD), Flash(nodes[4][0], color=BAD, line_length=0.25), run_time=0.6)
        self.play(FadeIn(faults), run_time=0.5)
        self.gate()
