from manim import DOWN, LEFT, RIGHT, UP, FadeIn, Tex, VGroup

from _diagrams import header_colors, node
from _helpers import AFFINE, MUTED, NEURON, OUTPUT, slide_header
from scenes._settings import Slide

FIXES = [
    ("Users", AFFINE, ["know what a gateway guarantees", "when a stream fails"]),
    ("Builders", NEURON, ["12 testable requirements, and a suite", "to check them on every release"]),
    ("Projects", OUTPUT, ["bugs to fix today: malformed chunks (vLLM Router),", "slow cancels (LiteLLM), unreported usage (both)"]),
]


class FixesSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("What the ", "spec", " gives"), {1: NEURON})
        rows = VGroup()
        y = 1.8
        for name, color, items in FIXES:
            label = Tex(name, font_size=34, color=color).move_to([-2.6, y, 0], aligned_edge=RIGHT)
            body = VGroup(*(Tex(t, font_size=30) for t in items)).arrange(DOWN, aligned_edge=LEFT, buff=0.18)
            body.move_to([-2.0, y, 0], aligned_edge=LEFT).align_to(label, UP)
            rows.add(VGroup(label, body))
            y -= max(label.height, body.height) + 0.9
        rows.set_x(0)
        self.add(title)
        for r in rows:
            self.play(FadeIn(r), run_time=0.4)
            self.gate()
