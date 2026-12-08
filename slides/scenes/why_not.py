from manim import DOWN, LEFT, RIGHT, UP, FadeIn, Tex, VGroup

from _diagrams import RULE_COLORS, header_colors, node
from _helpers import MUTED, NEURON, slide_header
from scenes._settings import Slide

# What existing API-gateway specs say, and why it does not cover LLM streams
SPECS = [
    ("HTTP, RFC 9110", r"``A proxy MUST NOT automatically retry non-idempotent requests.''",
     ["Would forbid even safe retries of LLM POSTs,",
      "and has no notion of a half-delivered response."]),
    ("Kubernetes Gateway API", r"Retries happen ``before sending a response''; streaming is a non-goal.",
     ["LLM responses are streams that keep going",
      "for seconds or minutes after output starts."]),
    ("gRPC and Envoy", r"No retry once response headers have been sent.",
     ["The closest fit, but nothing on token usage,",
      "cancellation cost, or errors inside a 200 stream."]),
]
GAPS = ["output after the first token", "usage per token", "cost of a late cancel", "errors inside a 200 stream"]


class WhyNotSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("API gateway specs stop where ", "LLM streams", " start"), {1: NEURON})
        rows = VGroup()
        for i, (name, says, gap) in enumerate(SPECS):
            y = 1.95 - i * 1.4
            left = VGroup(Tex(name, font_size=32), Tex(says, font_size=20, color=MUTED)).arrange(DOWN, aligned_edge=LEFT, buff=0.14)
            left.move_to([-6.4, y, 0], aligned_edge=LEFT)
            right = VGroup(*(Tex(t, font_size=26) for t in gap)).arrange(DOWN, aligned_edge=LEFT, buff=0.1)
            if right.width > 5.8:
                right.scale_to_fit_width(5.8)
            right.move_to([1.1, y, 0], aligned_edge=LEFT)
            rows.add(VGroup(left, right))

        missing = Tex("What none of them covers:", font_size=26, color=MUTED).move_to([-6.4, -2.45, 0], aligned_edge=LEFT)
        badges = VGroup()
        for i, (text, color) in enumerate(zip(GAPS, RULE_COLORS)):
            b = node(0, 0, r=0.22, color=color, label=str(i + 1), font_size=20)
            badges.add(VGroup(b, Tex(text, font_size=23)).arrange(RIGHT, buff=0.18))
        badges.arrange(RIGHT, buff=0.55)
        if badges.width > 12.8:
            badges.scale_to_fit_width(12.8)
        badges.move_to([-6.4, -3.1, 0], aligned_edge=LEFT)

        self.add(title)
        for r in rows:
            self.play(FadeIn(r[0]), run_time=0.4)
            self.play(FadeIn(r[1]), run_time=0.4)
            self.gate()
        self.play(FadeIn(missing), FadeIn(badges), run_time=0.5)
        self.gate()
