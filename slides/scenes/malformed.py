from manim import DOWN, UP, Create, FadeIn, Flash, Square, Tex, UpdateFromAlphaFunc, VGroup, linear

from _diagrams import BAD, OK, header_colors, node, tag
from _icons import chip, laptop, router, wire
from _helpers import AFFINE, MUTED, NEURON, OUTPUT, caption, send_data, slide_header
from scenes._settings import Slide


def lane(y, gateway_name):
    backend = chip(OUTPUT, scale=0.7).move_to([4.6, y, 0])
    gateway = router(NEURON, scale=0.8).move_to([0, y, 0])
    sdk = laptop(AFFINE, scale=0.7).move_to([-4.6, y, 0])
    edges = VGroup(wire(backend, gateway), wire(gateway, sdk))
    names = VGroup(tag(backend, "backend", side=DOWN), tag(gateway, gateway_name, side=DOWN, color="#FFFFFF"),
                   tag(sdk, "OpenAI SDK", side=DOWN))
    for n in names:
        n.set_y(y - 0.9)
    return backend, gateway, sdk, edges, names


def carry(scene, edge, mob, run_time):
    def move(m, a, path=edge):
        m.move_to(path.point_from_proportion(a))
    scene.play(UpdateFromAlphaFunc(mob, move, rate_func=linear), run_time=run_time)


class MalformedSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("vLLM Router ", "forwards", " malformed chunks"), {1: BAD})
        b1, g1, s1, e1, n1 = lane(1.0, "vLLM Router")
        self.add(title)
        self.play(Create(e1), FadeIn(VGroup(b1, g1, s1, n1)), run_time=0.8)
        for _ in range(2):
            send_data(self, VGroup(e1[0]), OUTPUT, run_time=0.4)
            send_data(self, VGroup(e1[1]), OUTPUT, run_time=0.4)
        junk = Square(0.22, color=BAD, fill_opacity=1).set_z_index(4).move_to(e1[0].get_start())
        self.add(junk)
        carry(self, e1[0], junk, 0.6)
        carry(self, e1[1], junk, 0.6)
        self.remove(junk)
        crash = Tex(r"\texttt{JSONDecodeError}", font_size=30, color=BAD).next_to(s1, UP, buff=0.25)
        self.play(s1.animate.set_stroke(BAD), s1.screen.animate.set_fill(BAD, opacity=0.25),
                  Flash(s1.screen, color=BAD, line_length=0.25, flash_radius=0.7), FadeIn(crash), run_time=0.6)
        self.gate()

        b2, g2, s2, e2, n2 = lane(-1.8, "LiteLLM")
        self.play(Create(e2), FadeIn(VGroup(b2, g2, s2, n2)), run_time=0.8)
        junk = Square(0.22, color=BAD, fill_opacity=1).set_z_index(4).move_to(e2[0].get_start())
        self.add(junk)
        carry(self, e2[0], junk, 0.6)
        self.remove(junk)
        error = Square(0.22, color=OK, fill_opacity=1).set_z_index(4).move_to(e2[1].get_start())
        self.add(error)
        carry(self, e2[1], error, 0.6)
        self.remove(error)
        handled = Tex(r"\texttt{APIError}, handled", font_size=30, color=OK).next_to(s2, UP, buff=0.25)
        self.play(s2.animate.set_stroke(OK), FadeIn(handled), run_time=0.5)
        self.gate()
