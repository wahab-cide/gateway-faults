"""One continuous shot: hold on a single run, then zoom out smoothly until the whole campaign fills the screen"""

import numpy as np
from manim import (BLACK, DOWN, LEFT, UP, WHITE, FadeIn, FadeOut, Dot, Line, Rectangle, Tex, UpdateFromAlphaFunc,
                   VGroup, linear)

from _diagrams import header_colors
from _icons import chip, laptop, router, wire
from _helpers import AFFINE, MUTED, NEURON, OUTPUT, caption, send_data, slide_header
from scenes._settings import Slide

COLS, ROWS = 16, 10         # 160 runs: 4 gateways x 8 faults x 5 reps
W, H = 3.5, 2.45            # cell size at scale 1
CR, CC = 4, 7               # the run we start on
VIEW_Y = -0.4               # middle of the area under the header
PERIOD = 1.4                # seconds for a token to go backend -> client
S_START, S_END = 3.0, 0.29  # cell width 10.5 -> about 1.0: the grid overflows every edge


def build_grid():
    cells, flows, backs = {}, {}, {}
    for r in range(ROWS):
        for c in range(COLS):
            x, y = (c - CC) * W, -(r - CR) * H
            backs[r, c] = Rectangle(width=W, height=H, stroke_width=0).set_fill(NEURON, 0).move_to([x, y, 0])
            a = laptop(AFFINE, scale=0.42).move_to([x - 1.1, y - 0.1, 0])
            g = router(NEURON, scale=0.5).move_to([x, y - 0.1, 0])
            b = chip(OUTPUT, scale=0.45).move_to([x + 1.1, y - 0.1, 0])
            flows[r, c] = VGroup(wire(b, g), wire(g, a))  # the direction tokens travel
            cells[r, c] = VGroup(flows[r, c], a, g, b)
    left, right = (-CC - 0.5) * W, (COLS - CC - 0.5) * W
    top, bottom = (CR + 0.5) * H, -(ROWS - CR - 0.5) * H
    lines = VGroup(*(Line([left, (CR + 0.5 - r) * H, 0], [right, (CR + 0.5 - r) * H, 0]) for r in range(ROWS + 1)),
                   *(Line([(c - CC - 0.5) * W, top, 0], [(c - CC - 0.5) * W, bottom, 0]) for c in range(COLS + 1)))
    lines.set_stroke(WHITE, width=1.5, opacity=0.5)
    f = flows[0, 0]
    WIRE_AT_1["len"] = f[0].get_length()
    return cells, flows, backs, lines


WIRE_AT_1 = {}


def stream(flow, cycles, phase):
    """A token that keeps running backend -> gateway -> client while everything moves"""
    dot = Dot(radius=0.05, color=OUTPUT).set_z_index(4)

    def update(d, alpha):
        t = (alpha * cycles + phase) % 1
        seg = flow[0] if t < 0.5 else flow[1]
        d.scale_to_fit_width(0.11 * min(1.0, flow[0].get_length() / WIRE_AT_1["len"]))  # shrinks with its run
        d.move_to(seg.point_from_proportion((t % 0.5) * 2))
        d.set_opacity(1)

    return dot, UpdateFromAlphaFunc(dot, update, rate_func=linear, remover=True)


class IsolationSlide(Slide):
    def construct(self):
        cells, flows, backs, lines = build_grid()
        world = VGroup(VGroup(*backs.values()), lines, VGroup(*cells.values()))
        anchor = backs[CR, CC]
        world.scale(S_START, about_point=anchor.get_center()).shift([0, VIEW_Y, 0] - anchor.get_center())

        title = header_colors(slide_header("Runs share nothing, so they go in ", "parallel"), {1: NEURON})
        mask = Rectangle(width=16, height=1.3, stroke_width=0).set_fill(BLACK, 1).move_to([0, 3.45, 0])
        VGroup(mask, title).set_z_index(10)

        center = cells[CR, CC]
        names = VGroup(*(Tex(t, font_size=28, color=MUTED).next_to(m, DOWN, buff=0.3)
                         for t, m in zip(["client", "gateway", "mock backend"], center[1:])))
        names.set_y(center[2].get_bottom()[1] - 0.45)
        run = Tex(r"LiteLLM $\cdot$ fault: close mid-stream $\cdot$ repetition 3", font_size=30, color=MUTED)
        run.next_to(center, UP, buff=0.55)
        ports = Tex(r"its own ports, gateway process and logs", font_size=30).next_to(names, DOWN, buff=0.45)
        ports.set_x(0)
        labels = VGroup(names, run, ports)

        self.add(world, mask, title)
        self.play(FadeIn(names), FadeIn(run), FadeIn(ports), run_time=0.3)
        self.wait(0.15)  # a brief hold on the single run

        # zoom out in one move, every run streaming the whole time
        grid_mid = (backs[0, 0].get_center() + backs[ROWS - 1, COLS - 1].get_center()) / 2
        offset = (anchor.get_center() - grid_mid) / S_START  # anchor relative to grid middle, at scale 1
        start, end = anchor.get_center(), np.array([0, VIEW_Y, 0]) + offset * S_END
        state = {"s": S_START}

        def zoom(m, alpha):
            a = 0.5 * alpha * alpha * (3 - 2 * alpha) + 0.5 * (1 - (1 - alpha) ** 2)  # quick start, smooth stop
            s = S_START * (S_END / S_START) ** a  # geometric, so the zoom speed feels constant
            progress = (S_START - s) / (S_START - S_END)
            here = anchor.get_center()
            m.scale(s / state["s"], about_point=here)
            m.shift(start + (end - start) * progress - here)
            state["s"] = s
            labels.set_opacity(max(0.0, 1 - 4 * alpha))

        rng = np.random.default_rng(3)
        phases = {k: rng.random() for k in flows}

        def play_streaming(*animations, run_time):
            """Every run keeps streaming; whole cycles, so each play hands off to the next without a jump"""
            dots, anims = zip(*(stream(flows[k], round(run_time / PERIOD), phases[k]) for k in flows))
            self.add(*dots)
            self.play(*animations, *anims, run_time=run_time)
            self.remove(*dots)

        world.add(labels)  # the labels shrink with their run as they fade
        play_streaming(UpdateFromAlphaFunc(world, zoom, rate_func=linear), run_time=5 * PERIOD)
        world.remove(labels)
        self.remove(labels)
        self.next_slide(loop=True)
        play_streaming(run_time=3 * PERIOD)
        self.next_slide()

        # the runs slide left and shrink; the numbers come in on the right
        k = 0.62
        edge_x = 0.9  # where the grid's right edge ends up; the rest runs off the left of the screen
        right_now = lines.get_right()[0]
        grid_mid_y = lines.get_center()[1]
        play_streaming(world.animate.scale(k, about_point=[0, grid_mid_y, 0]).shift(
            [edge_x - right_now * k, VIEW_Y - grid_mid_y, 0]), run_time=PERIOD)

        big = Tex(r"160 runs", font_size=64, color=NEURON)
        facts = VGroup(*(Tex(t, font_size=32, color=c) for t, c in [
            (r"4 gateways $\times$ 8 faults $\times$ 5 repetitions", WHITE),
            (r"6 at a time, on their own ports", MUTED),
            (r"each one replayable with the same faults", MUTED)]))
        facts.arrange(DOWN, aligned_edge=LEFT, buff=0.32)
        text = VGroup(big, facts).arrange(DOWN, aligned_edge=LEFT, buff=0.5)
        if text.width > 5.2:
            text.scale_to_fit_width(5.2)
        text.move_to([edge_x + 0.5, VIEW_Y, 0], aligned_edge=LEFT)
        play_streaming(FadeIn(big, shift=LEFT * 0.3), FadeIn(facts, shift=LEFT * 0.3), run_time=PERIOD)
        self.next_slide(loop=True)
        play_streaming(run_time=3 * PERIOD)
        self.next_slide()
