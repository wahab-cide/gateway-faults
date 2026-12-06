from manim import DOWN, LEFT, RIGHT, Brace, FadeIn, FadeOut, Tex, VGroup

from _diagrams import BAD, header_colors, token_row
from _helpers import AFFINE, MUTED, OUTPUT, caption, slide_header
from scenes._settings import Slide


class TokensSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("Labeled tokens make ", "duplicates", " visible"), {1: BAD})

        parts = Tex(r"\texttt{<}", r"\texttt{r7}", r"\texttt{:}", r"\texttt{1}", r"\texttt{:}", r"\texttt{12}", r"\texttt{>}", font_size=84)
        parts.move_to([0, 0.9, 0])
        parts[3].set_color(AFFINE)
        braces = VGroup()
        for part, name in ((parts[1], "request"), (parts[3], "attempt"), (parts[5], "position")):
            b = Brace(part, DOWN, buff=0.12, color=MUTED)
            braces.add(VGroup(b, Tex(name, font_size=30, color=MUTED).next_to(b, DOWN, buff=0.12)))
        self.add(title, parts, braces)
        self.gate()
        self.play(FadeOut(parts), FadeOut(braces), run_time=0.4)

        lab = lambda t: Tex(t, font_size=28, color=MUTED)
        rows = VGroup(
            VGroup(lab("attempt 1"), VGroup(token_row("r7", 1, [0, 1, 2], color=AFFINE),
                                            Tex("cut", font_size=28, color=BAD)).arrange(RIGHT, buff=0.35)),
            VGroup(lab("retry"), token_row("r7", 2, [0, 1, 2, 3], color=OUTPUT)),
            VGroup(lab("client sees"), VGroup(token_row("r7", 1, [0, 1, 2], color=AFFINE),
                                              token_row("r7", 2, [0, 1, 2], color=BAD),
                                              token_row("r7", 2, [3], color=OUTPUT)).arrange(RIGHT, buff=0.2)),
        )
        for r in rows:
            r[1].move_to([r[1].width / 2 - 4.3, 0, 0])
            r[0].move_to([-4.6, 0, 0], aligned_edge=RIGHT)
        rows.arrange(DOWN, buff=0.75, aligned_edge=LEFT).move_to([0.2, 0.5, 0])
        verdict = caption(r"Positions 0--2 arrive twice, so rule 1 is broken.", -2.4, font_size=34)
        for r in rows:
            self.play(FadeIn(r), run_time=0.5)
            self.gate()
        self.play(FadeIn(verdict), run_time=0.4)
        self.gate()
