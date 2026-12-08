from manim import (DOWN, UP, Create, DrawBorderThenFill, FadeIn, FadeOut, Line, Tex, VGroup, Write)

from _diagrams import BAD, header_colors
from _helpers import AFFINE, MUTED, NEURON, OUTPUT, caption, send_data, slide_header
from _icons import laptop, robot, router, screen_line
from scenes._settings import Slide


class BackgroundSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("A ", "gateway", " sits between ", "apps", " and ", "models"),
                              {1: NEURON, 3: AFFINE, 5: OUTPUT})
        ys = [1.45, 0.15, -1.15]
        apps = [laptop(AFFINE, scale=0.75).move_to([-5.0, y, 0]) for y in ys]
        models = [robot(OUTPUT, scale=0.72).move_to([5.0, y, 0]) for y in ys]
        gateway = router(NEURON, scale=1.15).move_to([0, 0.15, 0])
        labels = VGroup(*(Tex(t, font_size=26, color=MUTED).move_to([x, 2.55, 0])
                          for t, x in (("apps", -5.0), ("gateway", 0), ("models", 5.0))))
        g_in, g_out = gateway.get_right(), gateway.get_left()
        inbound = VGroup(*(Line(m.get_left(), g_in, color="#687383", stroke_width=2) for m in models))
        outbound = VGroup(*(Line(g_out, a.get_right(), color="#687383", stroke_width=2) for a in apps))
        jobs = caption(r"authentication $\cdot$ rate limits $\cdot$ routing $\cdot$ retries $\cdot$ token streaming",
                       -2.45, font_size=28, color=MUTED)

        self.add(title)
        self.play(*(DrawBorderThenFill(a) for a in apps), DrawBorderThenFill(gateway),
                  *(DrawBorderThenFill(m) for m in models), FadeIn(labels), run_time=1.4)
        self.play(Create(inbound), Create(outbound), run_time=0.7)
        self.play(FadeIn(jobs), run_time=0.4)
        self.gate()

        # Tokens stream from each model through the gateway, and text fills each app's screen
        self.next_slide(loop=True)
        lines = []
        for row in range(3):
            send_data(self, inbound, OUTPUT, run_time=0.45)
            send_data(self, outbound, OUTPUT, run_time=0.45)
            new = [screen_line(a, row, frac=(0.9, 1.0, 0.55)[row]) for a in apps]
            self.play(*(Create(l) for l in new), run_time=0.35)
            lines += new
        self.wait(0.4)
        self.play(*(FadeOut(l) for l in lines), run_time=0.3)
        self.next_slide()

        # One stream breaks halfway: the app's text stops mid-line
        partial = screen_line(apps[0], 0, frac=0.45)
        self.play(Create(partial), run_time=0.3)
        self.play(inbound[0].animate.set_color(BAD), models[0].accent.animate.set_stroke(BAD),
                  models[0].eyes.animate.set_color(BAD), run_time=0.4)
        mark = Tex("?", font_size=40, color=BAD).move_to(apps[0].screen.get_center() + DOWN * 0.08 + 0.2 * (apps[0].screen.get_right() - apps[0].screen.get_center()))
        question = caption(r"What does the app see when a stream breaks halfway?", -3.25, font_size=32)
        self.play(Write(mark), FadeIn(question), run_time=0.5)
        self.gate()
