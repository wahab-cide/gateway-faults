from manim import DOWN, Tex, VGroup

from _helpers import MUTED
from scenes._settings import Slide


class TitleSlide(Slide):
    def construct(self):
        title = Tex("Fault Injection Testing of LLM Gateways", font_size=56)
        subtitle = Tex("What happens to a streaming response when something breaks?", font_size=32)
        course = Tex("CSCI 339 $\\cdot$ Distributed Systems $\\cdot$ Williams College", font_size=24, color=MUTED)
        VGroup(title, subtitle, course).arrange(DOWN, buff=0.45)
        self.add(title, subtitle, course)
        self.gate()
