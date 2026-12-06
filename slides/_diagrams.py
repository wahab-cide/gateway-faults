"""Nodes, edges and pulses for the gateway-faults deck, in the style of the mathcqm network slides.

Palette meaning (shared by every slide)
    client AFFINE · gateway NEURON · backend OUTPUT · recorders NONLINEARITY
    checker CHECK · pass OK · violation BAD
"""

import numpy as np
from manim import (BLACK, DOWN, LEFT, RIGHT, UP, WHITE, Circle, DashedLine, Line, MathTex, Tex,
                   VGroup)

from _helpers import AFFINE, EDGE, MUTED, NEURON, NONLINEARITY, OUTPUT, send_data

CHECK = "#C39BD3"
OK = "#7FD49B"
BAD = "#E8737A"
RULE_COLORS = [AFFINE, NONLINEARITY, NEURON, OUTPUT]


def node(x, y, *, r=0.4, color=WHITE, label=None, font_size=26, stroke_width=2.5):
    """A black-filled circle with a colored stroke and an optional centered label"""
    circle = Circle(radius=r, stroke_color=color, stroke_width=stroke_width)
    circle.set_fill(BLACK, opacity=1).move_to([x, y, 0]).set_z_index(2)
    group = VGroup(circle)
    if label is not None:
        group.add(Tex(label, font_size=font_size).move_to(circle).set_z_index(3))
    group.r = r
    return group


def tag(n, text, *, side=UP, font_size=26, color=MUTED, buff=0.22):
    """Muted label beside a node, like the column labels in the network slides"""
    return Tex(text, font_size=font_size, color=color).next_to(n[0], side, buff=buff)


def edge(a, b, *, color=EDGE, opacity=0.7, width=2, dashed=False):
    """Line between two nodes' boundaries, directed from a to b"""
    pa, pb = a[0].get_center(), b[0].get_center()
    u = (pb - pa) / np.linalg.norm(pb - pa)
    start, end = pa + u * a.r, pb - u * b.r
    if dashed:
        return DashedLine(start, end, color=color, stroke_width=width, stroke_opacity=opacity, dash_length=0.1)
    return Line(start, end, color=color, stroke_width=width, stroke_opacity=opacity)


def chain(nodes, **kwargs):
    return VGroup(*(edge(a, b, **kwargs) for a, b in zip(nodes, nodes[1:])))


def flow(scene, edges, color, *, each=0.35):
    """Send one pulse along a sequence of edges"""
    for e in edges:
        send_data(scene, VGroup(e), color, run_time=each)


def header_colors(header, colors):
    """Color parts of a slide_header by index: {1: NEURON, 3: OUTPUT}"""
    for index, color in colors.items():
        header[index].set_color(color)
    return header


def token(nonce, attempt, index, *, color=WHITE, font_size=28):
    return Tex(r"\texttt{<" + f"{nonce}:{attempt}:{index}" + r">}", font_size=font_size, color=color)


def token_row(nonce, attempt, indices, *, color=WHITE, font_size=28, buff=0.2):
    return VGroup(*(token(nonce, attempt, i, color=color, font_size=font_size) for i in indices)).arrange(RIGHT, buff=buff)
