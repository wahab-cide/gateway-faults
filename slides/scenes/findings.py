from manim import DOWN, LEFT, RIGHT, FadeIn, Tex, VGroup

from _diagrams import BAD, OK, header_colors
from _helpers import MUTED, NEURON, OUTPUT, slide_header
from scenes._settings import Slide

# final campaign: 4 gateways x 8 faults x 5 runs
FINDINGS = [
    ("100\\%", OK, "of errors before any output were retried and recovered", "both gateways"),
    ("9,528", BAD, "tokens generated on failed streams were never reported", "6,028 LiteLLM, 3,500 vLLM Router"),
    ("100\\%", BAD, "of malformed chunks through vLLM Router crashed the SDK", "LiteLLM turned them into errors"),
    ("26 vs.\\ 1", OUTPUT, "tokens generated after a cancel, LiteLLM vs.\\ vLLM Router", "median over 100 cancels"),
]


class FindingsSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("What we ", "found"), {1: NEURON})
        rows = VGroup()
        for i, (number, color, text, detail) in enumerate(FINDINGS):
            y = 1.7 - i * 1.35
            n = Tex(number, font_size=50, color=color).move_to([-3.5, y, 0], aligned_edge=RIGHT)
            body = VGroup(Tex(text, font_size=32), Tex(detail, font_size=24, color=MUTED)).arrange(DOWN, aligned_edge=LEFT, buff=0.1)
            body.move_to([-3.0, y - 0.12, 0], aligned_edge=LEFT)
            rows.add(VGroup(n, body))
        rows.set_x(0)
        self.add(title)
        for r in rows:
            self.play(FadeIn(r), run_time=0.4)
            self.gate()
