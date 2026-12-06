from manim import DOWN, LEFT, RIGHT, UP, FadeIn, Tex, VGroup, WHITE

from _diagrams import header_colors, node
from _helpers import AFFINE, MUTED, NEURON, OUTPUT, slide_header
from scenes._settings import Slide

FIXES = [
    ("vLLM Router", NEURON, ["check upstream frames before forwarding them", "add an idle timeout for stalled streams"]),
    ("LiteLLM", NEURON, ["forward client disconnects immediately"]),
    ("Both", WHITE, ["report usage for failed and cancelled streams"]),
    ("Everyone", AFFINE, ["write failure behavior down as rules, and test it"]),
]


class FixesSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("What gateways should ", "fix"), {1: OUTPUT})
        rows = VGroup()
        y = 1.8
        for name, color, items in FIXES:
            label = Tex(name, font_size=34, color=color).move_to([-2.6, y, 0], aligned_edge=RIGHT)
            body = VGroup(*(Tex(t, font_size=30) for t in items)).arrange(DOWN, aligned_edge=LEFT, buff=0.18)
            body.move_to([-2.0, y, 0], aligned_edge=LEFT).align_to(label, UP)
            rows.add(VGroup(label, body))
            y -= max(label.height, body.height) + 0.75
        rows.set_x(0)
        self.add(title)
        for r in rows:
            self.play(FadeIn(r), run_time=0.4)
            self.gate()
