from manim import DOWN, LEFT, Dot, FadeIn, Line, Tex, VGroup

from _diagrams import BAD, RULE_COLORS
from _helpers import EDGE, MUTED, caption, slide_header
from scenes._settings import Slide

# Per rule: None = no request failed it, else (failed, out of, which requests).
# "Out of" counts the requests in the scenarios that can trigger that failure, over all 5 repetitions.
AFTER = "after output"
ROWS = [
    ("Plain proxy", "pass-through: checks the checker",
     [None, None, None, (100, 100, "malformed chunk")]),
    ("Naive retry", "known bug: checks the checker",
     [(300, 300, AFTER), (300, 300, AFTER), None, (300, 300, "bad stream")]),
    ("LiteLLM", "1.112.0",
     [None, None, (1, 100, "521 ms"), None]),
    ("vLLM Router", "0.1.17",
     [None, None, None, (100, 100, "malformed chunk")]),
]
RULES = [r"\S1 output", r"\S2.1 usage", r"\S3.1 cancel", r"\S4 errors"]
XS = [-0.35, 1.65, 3.65, 5.65]
YS = [1.15, 0.05, -1.15, -2.25]
LEFT_X, RIGHT_X = -6.3, 6.5


def cell(x, y, value):
    if value is None:
        return Dot([x, y, 0], radius=0.045, color=MUTED, fill_opacity=0.6)
    failed, total, why = value
    frac = Tex(f"{failed}/{total}", font_size=34, color=BAD).move_to([x, y + 0.12, 0])
    label = Tex(why, font_size=19, color=MUTED).next_to(frac, DOWN, buff=0.1).set_x(x)
    return VGroup(frac, label)


def row(name, sub, values, y):
    label = VGroup(Tex(name, font_size=34), Tex(sub, font_size=21, color=MUTED)).arrange(
        DOWN, aligned_edge=LEFT, buff=0.08).move_to([LEFT_X, y, 0], aligned_edge=LEFT)
    return VGroup(label, *(cell(x, y, v) for x, v in zip(XS, values)))


class ResultsSlide(Slide):
    def construct(self):
        title = slide_header("Conformance results")
        heads = VGroup(*(Tex(t, font_size=28, color=c).move_to([x, 2.1, 0]) for t, x, c in zip(RULES, XS, RULE_COLORS)))
        rule = Line([LEFT_X, 1.72, 0], [RIGHT_X, 1.72, 0], stroke_color=EDGE, stroke_width=1.5)
        split = Line([LEFT_X, -0.55, 0], [RIGHT_X, -0.55, 0], stroke_color=EDGE, stroke_width=1, stroke_opacity=0.5)
        rows = [row(*r, y) for r, y in zip(ROWS, YS)]
        note = caption(r"Failed requests, out of those the fault could affect. A dot: none failed.",
                       -3.3, font_size=22, color=MUTED)
        self.add(title, heads, rule, note)

        self.play(FadeIn(rows[0]), FadeIn(rows[1]), run_time=0.6)
        self.gate()
        self.play(FadeIn(split), FadeIn(rows[2]), FadeIn(rows[3]), run_time=0.6)
        self.gate()
