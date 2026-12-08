from manim import FadeIn

from _helpers import paragraph, slide_header
from scenes._settings import Slide


class OverviewSlide(Slide):
    def construct(self):
        title = slide_header("Overview")
        body = paragraph(
            r"We wrote a specification of what an LLM gateway must do when a streaming request fails, "
            r"checked its retry rules with a model checker, built a test suite for it, "
            r"and tested two real gateways: LiteLLM and vLLM Router.",
            width=10.5, font_size=38,
        ).move_to([0, 0.3, 0])
        self.add(title, body)
        self.gate()
