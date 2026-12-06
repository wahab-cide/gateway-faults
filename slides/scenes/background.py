from manim import Create, FadeIn, VGroup

from _diagrams import BAD, edge, flow, header_colors, node, tag
from _helpers import AFFINE, MUTED, NEURON, OUTPUT, caption, send_data, slide_header
from scenes._settings import Slide


class BackgroundSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("A ", "gateway", " sits between ", "apps", " and ", "models"),
                              {1: NEURON, 3: AFFINE, 5: OUTPUT})
        ys = [1.4, 0.2, -1.0]
        apps = [node(-4.6, y, r=0.38, color=AFFINE) for y in ys]
        models = [node(4.6, y, r=0.38, color=OUTPUT) for y in ys]
        gateway = node(0, 0.2, r=0.8, color=NEURON)
        labels = VGroup(tag(apps[0], "apps").set_y(2.4), tag(gateway, "gateway").set_y(2.4),
                        tag(models[0], "model servers").set_y(2.4))
        inbound = VGroup(*(edge(m, gateway) for m in models))
        outbound = VGroup(*(edge(gateway, a) for a in apps))
        jobs = caption(r"authentication $\cdot$ rate limits $\cdot$ routing $\cdot$ retries $\cdot$ token streaming",
                       -2.3, font_size=28, color=MUTED)

        self.add(title)
        self.play(Create(inbound), Create(outbound), *(FadeIn(n) for n in apps + models + [gateway]), FadeIn(labels), run_time=1.2)
        self.play(FadeIn(jobs), run_time=0.5)
        self.next_slide(loop=True)
        for _ in range(3):
            send_data(self, inbound, OUTPUT, run_time=0.5)
            send_data(self, outbound, OUTPUT, run_time=0.5)
        self.next_slide()

        # One stream breaks halfway
        question = caption(r"What does the app see when a stream breaks halfway?", -3.2, font_size=32)
        self.play(inbound[0].animate.set_color(BAD).set_opacity(1), models[0][0].animate.set_stroke(BAD), run_time=0.5)
        self.play(FadeIn(question), run_time=0.5)
        self.gate()
