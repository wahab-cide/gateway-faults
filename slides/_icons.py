"""Original line-art icons for the deck: laptop (app/client), router (gateway), robot (model), chip (backend).

Each icon is a VGroup centered at the origin, about 1.4 units wide at scale 1, with an .accent
part to recolor and anchor points (.left_pt / .right_pt) for edges.
"""

import numpy as np
from manim import (BLACK, DOWN, LEFT, ORIGIN, RIGHT, UP, WHITE, Circle, Dot, Line, ParametricFunction,
                   Polygon, RegularPolygon, RoundedRectangle, Square, VGroup)

STROKE = 3


def _finish(group, accent, scale):
    group.accent = accent
    group.scale(scale)
    return group


def laptop(color=WHITE, scale=1.0):
    screen = RoundedRectangle(corner_radius=0.1, width=1.3, height=0.85, stroke_color=color, stroke_width=STROKE)
    screen.set_fill(BLACK, opacity=1).shift(UP * 0.12)
    base = Polygon([-0.8, -0.38, 0], [0.8, -0.38, 0], [0.68, -0.31, 0], [-0.68, -0.31, 0],
                   stroke_color=color, stroke_width=STROKE).set_fill(color, opacity=1)
    group = VGroup(screen, base)
    group.screen = screen
    return _finish(group, screen, scale)


def screen_line(icon, row, *, frac=1.0, color="#F2A66F"):
    """A wavy 'line of text' inside a laptop screen; row 0 is the top line"""
    s = icon.screen
    w = s.width * 0.72 * frac
    x0 = s.get_left()[0] + s.width * 0.14
    y = s.get_top()[1] - s.height * (0.28 + 0.22 * row)
    amp = s.height * 0.045
    return ParametricFunction(lambda t: np.array([x0 + t * w, y + amp * np.sin(t * 9 + row), 0]),
                              t_range=[0, 1], stroke_color=color, stroke_width=2.6)


def router(color=WHITE, scale=1.0):
    hexagon = RegularPolygon(6, start_angle=0, stroke_color=color, stroke_width=STROKE).scale(0.8)
    hexagon.set_fill(BLACK, opacity=1)
    hub = Dot(ORIGIN + LEFT * 0.12, radius=0.07, color=color)
    inlet = Line(LEFT * 0.5, LEFT * 0.12, stroke_color=color, stroke_width=STROKE)
    outs = VGroup(*(Line(LEFT * 0.12, [0.42, dy, 0], stroke_color=color, stroke_width=STROKE) for dy in (0.32, 0, -0.32)))
    tips = VGroup(*(Dot([0.42, dy, 0], radius=0.055, color=color) for dy in (0.32, 0, -0.32)))
    group = VGroup(hexagon, inlet, hub, outs, tips)
    return _finish(group, hexagon, scale)


def robot(color=WHITE, scale=1.0):
    head = RoundedRectangle(corner_radius=0.22, width=1.15, height=0.8, stroke_color=color, stroke_width=STROKE)
    head.set_fill(BLACK, opacity=1)
    eyes = VGroup(Dot([-0.24, 0.0, 0], radius=0.09, color=color), Dot([0.24, 0.0, 0], radius=0.09, color=color))
    stem = Line([0, 0.4, 0], [0, 0.58, 0], stroke_color=color, stroke_width=STROKE)
    bulb = Circle(radius=0.09, stroke_color=color, stroke_width=STROKE).set_fill(color, opacity=1).move_to([0, 0.66, 0])
    ears = VGroup(*(RoundedRectangle(corner_radius=0.04, width=0.1, height=0.26, stroke_color=color,
                                     stroke_width=STROKE).set_fill(color, opacity=1).move_to([x, 0, 0]) for x in (-0.63, 0.63)))
    group = VGroup(head, eyes, stem, bulb, ears).shift(DOWN * 0.08)
    group.eyes = eyes
    return _finish(group, head, scale)


def chip(color=WHITE, scale=1.0):
    body = Square(0.9, stroke_color=color, stroke_width=STROKE).set_fill(BLACK, opacity=1)
    core = Square(0.42, stroke_color=color, stroke_width=2)
    pins = VGroup()
    for k in (-0.27, 0, 0.27):
        pins.add(Line([-0.45, k, 0], [-0.62, k, 0], stroke_color=color, stroke_width=STROKE),
                 Line([0.45, k, 0], [0.62, k, 0], stroke_color=color, stroke_width=STROKE),
                 Line([k, 0.45, 0], [k, 0.62, 0], stroke_color=color, stroke_width=STROKE),
                 Line([k, -0.45, 0], [k, -0.62, 0], stroke_color=color, stroke_width=STROKE))
    group = VGroup(pins, body, core)
    return _finish(group, body, scale)


def wire(a, b, *, color="#687383", width=2, opacity=0.8):
    """Edge from the right side of a to the left side of b (or reversed if b is left of a)"""
    if a.get_x() < b.get_x():
        start, end = a.get_right(), b.get_left()
    else:
        start, end = a.get_left(), b.get_right()
    return Line(start, end, color=color, stroke_width=width, stroke_opacity=opacity)


def recorder(color=WHITE, scale=1.0):
    """A record button: ring with a filled center"""
    ring = Circle(radius=0.3, stroke_color=color, stroke_width=STROKE).set_fill(BLACK, opacity=1)
    dot = Dot(radius=0.12, color=color)
    group = VGroup(ring, dot)
    return _finish(group, ring, scale)


def magnifier(color=WHITE, scale=1.0):
    """The checker: a magnifying glass"""
    lens = Circle(radius=0.36, stroke_color=color, stroke_width=STROKE + 0.5).set_fill(BLACK, opacity=1)
    handle = Line([0.26, -0.26, 0], [0.58, -0.58, 0], stroke_color=color, stroke_width=STROKE + 2.5)
    group = VGroup(handle, lens).shift(LEFT * 0.1 + UP * 0.1)
    group.lens = lens
    return _finish(group, lens, scale)
