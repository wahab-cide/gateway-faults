from manim import DOWN, LEFT, RIGHT, UP, Create, Dot, FadeIn, Tex, UpdateFromAlphaFunc, VGroup, WHITE, linear

from _diagrams import header_colors, node, tag
from _icons import chip, laptop, router, wire
from _helpers import AFFINE, MUTED, NEURON, OUTPUT, caption, slide_header
from scenes._settings import Slide

# median client-cancel -> backend latency over 100 cancelled requests
LANES = [("vLLM Router", 10.7), ("LiteLLM", 173)]
SECONDS_PER_MS = 4.0 / 173  # LiteLLM's race takes 4 s on screen


class CancelSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("LiteLLM forwards cancellations ", r"16$\times$ slower"), {1: OUTPUT})
        lanes = []
        for (name, ms), y in zip(LANES, (1.0, -1.4)):
            client = laptop(AFFINE, scale=0.7).move_to([-5.0, y, 0])
            gateway = router(NEURON, scale=0.8).move_to([-0.6, y, 0])
            backend = chip(OUTPUT, scale=0.7).move_to([3.8, y, 0])
            edges = VGroup(wire(client, gateway), wire(gateway, backend))
            label = tag(gateway, name, side=DOWN, color=WHITE)
            lanes.append((name, ms, client, gateway, backend, edges, label))
        top = lanes[0]
        columns = VGroup(tag(top[2], "client").set_y(2.2), tag(top[3], "gateway").set_y(2.2), tag(top[4], "backend").set_y(2.2))
        self.add(title, columns)
        for _, _, c, g, b, e, l in lanes:
            self.add(e, c, g, b, l)
        hint = caption(r"The client cancels; how long until the backend stops?", -3.0, font_size=30, color=MUTED)
        self.add(hint)
        self.gate()

        # Both cancels race toward the backend, at speeds proportional to the measured medians
        dots = [Dot(radius=0.09, color=WHITE).set_z_index(4).move_to(e[0].get_start()) for *_, e, _ in lanes]
        self.add(*dots)

        def runner(dot, edges, ms):
            total = ms * SECONDS_PER_MS
            def update(m, alpha):
                t = alpha * 4.2
                frac = min(1.0, t / total)
                seg = 0 if frac < 0.5 else 1
                m.move_to(edges[seg].point_from_proportion((frac - 0.5 * seg) * 2))
            return UpdateFromAlphaFunc(dot, update, rate_func=linear)

        self.play(*(runner(d, lane[5], lane[1]) for d, lane in zip(dots, lanes)), run_time=4.2)
        results = VGroup()
        for name, ms, c, g, b, e, l in lanes:
            b.set_stroke(MUTED)
            results.add(Tex(f"{ms:g} ms", font_size=44, color=OUTPUT if ms > 100 else NEURON).next_to(b, RIGHT, buff=0.3))
        self.remove(*dots)
        self.play(FadeIn(results), run_time=0.4)
        tail = caption(r"median of 100 cancelled requests; 95th percentile 13 ms vs.\ 453 ms", -3.0, font_size=28, color=MUTED)
        self.remove(hint)
        self.add(tail)
        self.gate()
