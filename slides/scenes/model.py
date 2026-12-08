from manim import LEFT, RIGHT, FadeIn, Tex, VGroup

from _diagrams import BAD, CHECK, OK, header_colors
from _helpers import MUTED, caption, slide_header
from scenes._settings import Slide

# retry policy, what it does, and what TLC found (None = no violation in any reachable state)
POLICIES = [
    ("commit", "retry only before the commit point", None),
    ("resume", "retry, continuing where the client left off", None),
    ("naive", "retry from the beginning", "duplicate output"),
    ("silent", "report success after losing output", "silent loss"),
]


class ModelSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("A model checker tries ", "every interleaving"), {1: CHECK})
        rows = VGroup()
        for i, (name, what, bug) in enumerate(POLICIES):
            y = 1.9 - i * 0.85
            label = Tex(r"\texttt{" + name + "}", font_size=30).move_to([-6.0, y, 0], aligned_edge=LEFT)
            desc = Tex(what, font_size=28, color=MUTED).move_to([-3.9, y, 0], aligned_edge=LEFT)
            verdict = Tex("no bug" if bug is None else bug, font_size=28, color=OK if bug is None else BAD)
            verdict.move_to([6.2, y, 0], aligned_edge=RIGHT)
            rows.add(VGroup(label, desc, verdict))

        trace_head = Tex(r"TLC's counterexample for \texttt{naive}:", font_size=28).move_to([-6.0, -1.6, 0], aligned_edge=LEFT)
        steps = Tex(r"forward $\rightarrow$ fail $\rightarrow$ retry $\rightarrow$ forward", font_size=30)
        steps.move_to([-6.0, -2.25, 0], aligned_edge=LEFT)
        result = Tex(r"client receives positions $\langle 0, 0 \rangle$", font_size=30, color=BAD)
        result.next_to(steps, RIGHT, buff=0.6)
        note = caption(r"TLA+ model of spec Section 1, checked with TLC", -3.35, font_size=24, color=MUTED)

        self.add(title, note)
        self.play(FadeIn(rows[0]), FadeIn(rows[1]), run_time=0.5)
        self.gate()
        self.play(FadeIn(rows[2]), FadeIn(rows[3]), run_time=0.5)
        self.gate()
        self.play(FadeIn(trace_head), FadeIn(steps), run_time=0.5)
        self.play(FadeIn(result), run_time=0.4)
        self.gate()
