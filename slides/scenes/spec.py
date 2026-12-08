from manim import (DOWN, LEFT, RIGHT, UP, Create, FadeIn, Line, RoundedRectangle, Tex, TransformFromCopy,
                   VGroup)

from _diagrams import CHECK, RULE_COLORS, edge, header_colors, node, tag
from _helpers import MUTED, NEURON, caption, slide_header
from scenes._settings import Slide

SECTIONS = [
    (r"\S1 Output integrity", "4 MUST, 1 MAY"),
    (r"\S2 Usage accounting", "1 MUST, 1 SHOULD"),
    (r"\S3 Cancellation", "1 MUST"),
    (r"\S4 Error signaling", "3 MUST, 1 SHOULD"),
]


class SpecSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("The rules become a ", "specification"), {1: CHECK})

        doc = RoundedRectangle(corner_radius=0.2, width=7.4, height=4.9, stroke_color=CHECK, stroke_width=2.5)
        doc.move_to([-2.4, -0.45, 0])
        name = Tex("LLM Gateway Failure Semantics", font_size=34).move_to([doc.get_x(), 1.55, 0])
        rule = Line([doc.get_left()[0] + 0.4, 1.15, 0], [doc.get_right()[0] - 0.4, 1.15, 0], color=MUTED, stroke_width=1.2)

        # The rule badges from the previous slide, in their slide positions
        sources = VGroup(*(node(-6.0 + i * 0.8, 2.35, r=0.26, color=c, label=str(i + 1), font_size=24)
                           for i, c in enumerate(RULE_COLORS)))
        rows = VGroup()
        for i, ((head, count), color) in enumerate(zip(SECTIONS, RULE_COLORS)):
            y = 0.55 - i * 0.95
            badge = node(doc.get_left()[0] + 0.75, y, r=0.26, color=color, label=str(i + 1), font_size=24)
            text = Tex(head, font_size=32).move_to([doc.get_left()[0] + 1.3, y, 0], aligned_edge=LEFT)
            muted = Tex(count, font_size=24, color=MUTED).move_to([doc.get_right()[0] - 0.4, y, 0], aligned_edge=RIGHT)
            rows.add(VGroup(badge, text, muted))

        suite = node(4.6, 0.75, r=0.5, color=NEURON)
        model = node(4.6, -1.65, r=0.5, color=CHECK)
        suite_label = tag(suite, "test suite", side=DOWN, color="#FFFFFF")
        model_label = tag(model, r"TLA+ model of \S1", side=DOWN, color="#FFFFFF")
        anchor = node(doc.get_right()[0] + 0.0, -0.45, r=0.001)
        links = VGroup(edge(anchor, suite), edge(anchor, model))
        note = caption(r"12 requirements, each a MUST, SHOULD or MAY, like an RFC.", -3.35, font_size=28, color=MUTED)

        self.add(title)
        self.play(Create(doc), FadeIn(name), Create(rule), run_time=0.8)
        for src, row in zip(sources, rows):
            self.play(TransformFromCopy(src, row[0]), FadeIn(row[1]), FadeIn(row[2]), run_time=0.5)
        self.play(FadeIn(note), run_time=0.4)
        self.gate()
        self.play(Create(links[0]), FadeIn(suite), FadeIn(suite_label), run_time=0.5)
        self.play(Create(links[1]), FadeIn(model), FadeIn(model_label), run_time=0.5)
        self.gate()
