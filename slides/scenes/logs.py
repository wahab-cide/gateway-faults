from manim import DOWN, UP, Create, FadeIn, Line, Tex, VGroup

from _diagrams import CHECK, RULE_COLORS, flow, header_colors, node
from _icons import magnifier, wire
from _helpers import EDGE, MUTED, caption, send_data, slide_header
from scenes._settings import Slide
from scenes.architecture import request_path


class LogsSlide(Slide):
    def construct(self):
        title = header_colors(
            slide_header("Every component logs; a ", "checker", " tests the rules"), {1: CHECK}
        )
        nodes, labels, back = request_path(y=1.0)
        bus_y = -0.7
        drops = VGroup(*(Line(n.get_bottom(), [n.get_x(), bus_y, 0], color=EDGE, stroke_width=1.6, stroke_opacity=0.6)
                         for n in nodes))
        bus = Line([-5.4, bus_y, 0], [5.4, bus_y, 0], color=EDGE, stroke_width=1.6, stroke_opacity=0.6)
        checker = magnifier(CHECK, scale=0.95).move_to([0, -2.0, 0])
        down = Line([0, bus_y, 0], [0, checker.get_top()[1], 0], color=EDGE, stroke_width=1.6, stroke_opacity=0.6)
        rules = VGroup(*(node(1.5 + i * 0.75, -2.0, r=0.24, color=c, label=str(i + 1), font_size=22)
                         for i, c in enumerate(RULE_COLORS)))
        wires = VGroup(wire(checker, rules[0], width=1.6))
        note = caption(r"One JSON line per event, on one clock, for every request.", -3.2, font_size=28, color=MUTED)

        self.add(title, back, *nodes, labels)
        self.play(Create(drops), Create(bus), run_time=0.8)
        self.play(Create(down), FadeIn(checker), run_time=0.5)
        self.play(Create(wires), FadeIn(rules), FadeIn(note), run_time=0.6)
        self.next_slide(loop=True)
        for _ in range(2):
            send_data(self, drops, MUTED, run_time=0.6)
            send_data(self, VGroup(down), CHECK, run_time=0.4)
        self.next_slide()
