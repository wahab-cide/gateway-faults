from manim import DOWN, LEFT, RIGHT, FadeIn, Tex, VGroup

from _diagrams import BAD, OK, RULE_COLORS, node
from _helpers import MUTED, caption, slide_header
from scenes._settings import Slide

# violations per rule over the final campaign (8 faults x 5 runs); None = passed
ROWS = [
    ("Plain proxy", "our reference", [None, None, None, "100"]),
    ("Naive retry", "our buggy reference", ["300", "300", None, "300"]),
    ("LiteLLM", "", [None, None, "1", None]),
    ("vLLM Router", "", [None, None, None, "100"]),
]
XS = [1.2, 2.6, 4.0, 5.4]


def row(name, sub, cells, y):
    label = Tex(name, font_size=36).move_to([-6.2, y, 0], aligned_edge=LEFT)
    group = VGroup(label)
    if sub:
        group.add(Tex(sub, font_size=24, color=MUTED).next_to(label, DOWN, buff=0.08, aligned_edge=LEFT))
    for x, cell in zip(XS, cells):
        bad = cell is not None
        n = node(x, y, r=0.3, color=BAD if bad else OK)
        if bad:
            n[0].set_fill(BAD, opacity=0.25)
            n.add(Tex(cell, font_size=22, color=BAD).next_to(n[0], DOWN, buff=0.1))
        group.add(n)
    return group


class ResultsSlide(Slide):
    def construct(self):
        title = slide_header("Results")
        heads = VGroup(*(node(x, 2.35, r=0.24, color=c, label=str(i + 1), font_size=22)
                         for i, (x, c) in enumerate(zip(XS, RULE_COLORS))))
        rule_word = Tex("rule", font_size=26, color=MUTED).next_to(heads, LEFT, buff=0.35)
        rows = [row(*r, y) for r, y in zip(ROWS, [1.25, 0.05, -1.15, -2.35])]
        ref_note = caption(r"Red: requests that broke the rule.", -3.45, font_size=24, color=MUTED)
        self.add(title, heads, rule_word, ref_note)
        self.play(FadeIn(rows[0]), FadeIn(rows[1]), run_time=0.6)
        self.gate()
        self.play(FadeIn(rows[2]), FadeIn(rows[3]), run_time=0.6)
        self.gate()
