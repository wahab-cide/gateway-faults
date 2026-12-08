from manim import DOWN, LEFT, UP, Tex, VGroup

from _diagrams import CHECK
from _helpers import AFFINE, MUTED, NEURON, OUTPUT, caption, slide_header
from scenes._settings import Slide


def column(head, lines, color):
    h = Tex(head, font_size=40, color=color)
    body = VGroup(*(Tex(t, font_size=30) for t in lines)).arrange(DOWN, buff=0.3)
    return VGroup(h, body).arrange(DOWN, buff=0.5)


class ImplementationSlide(Slide):
    def construct(self):
        title = slide_header("Implementation")
        cols = VGroup(
            column("Specification", [r"\texttt{docs/spec.md}", "TLA+ model", "checked with TLC"], CHECK),
            column("Test system", ["Go 1.24", "standard library only", "about 2,300 lines"], NEURON),
            column("Gateways", ["LiteLLM 1.112 (Python)", "vLLM Router 0.1.17 (Rust)", "two of our own"], OUTPUT),
            column("Real client", ["OpenAI Python SDK", "version 3.62"], AFFINE),
        ).arrange(buff=0.8, aligned_edge=UP)
        cols.scale_to_fit_width(min(cols.width, 12.6)).move_to([0, 0.5, 0])
        scale = caption(r"160 isolated runs: 4 gateways $\times$ 8 faults $\times$ 5 repeats", -2.6, font_size=32, color=MUTED)
        self.add(title)
        for c in cols:
            self.add(c)
            self.gate()
        self.add(scale)
        self.gate()
