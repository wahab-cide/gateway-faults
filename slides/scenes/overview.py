from manim import FadeIn

from _helpers import paragraph, slide_header
from scenes._settings import Slide


class OverviewSlide(Slide):
    def construct(self):
        title = slide_header("Overview")
        body = paragraph(
            r"We test what LLM gateways do when a streaming request fails halfway through, "
            r"against four rules a correct gateway must follow, on two real gateways: LiteLLM and vLLM Router.",
            width=10.5, font_size=38,
        ).move_to([0, 0.3, 0])
        self.add(title, body)
        self.gate()
