from manim import DOWN, LEFT, Tex, VGroup

from _diagrams import RULE_COLORS, node
from _helpers import slide_header
from scenes._settings import Slide


class RulesSlide(Slide):
    def construct(self):
        title = slide_header("Four rules for a correct gateway")
        texts = [
            "No output is duplicated or lost",
            "Reported usage matches tokens produced",
            "Cancellations reach the backend within 500 ms",
            "Errors stay readable and retryable",
        ]
        rows = VGroup()
        for i, (text, color) in enumerate(zip(texts, RULE_COLORS)):
            badge = node(0, 0, r=0.32, color=color, label=str(i + 1), font_size=30)
            rows.add(VGroup(badge, Tex(text, font_size=38)).arrange(buff=0.5))
        rows.arrange(DOWN, buff=0.55, aligned_edge=LEFT).move_to([0, -0.25, 0])
        self.add(title)
        for r in rows:
            self.add(r)
            self.gate()
