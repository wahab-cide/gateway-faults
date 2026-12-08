from manim import DOWN, Tex, VGroup

from _helpers import MUTED
from scenes._settings import Slide


class TitleSlide(Slide):
    def construct(self):
        title = Tex("Fault Injection Testing of LLM Gateways", font_size=56)
        course = Tex("CSCI 339 $\\cdot$ Distributed Systems $\\cdot$ Williams College", font_size=24, color=MUTED)
        VGroup(title, course).arrange(DOWN, buff=0.5)
        self.add(title, course)
        self.gate()
