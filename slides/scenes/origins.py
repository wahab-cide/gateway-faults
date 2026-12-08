from manim import DOWN, LEFT, FadeIn, Tex, VGroup

from _diagrams import RULE_COLORS, header_colors, node
from _helpers import AFFINE, MUTED, slide_header
from scenes._settings import Slide

# Each rule: the promise a client relies on, and evidence that gateways break it
ORIGINS = [
    (r"``The text I receive is the output, exactly once.''",
     (r"A naive retry replays the prefix;", r"ContinuityBench skips streaming")),
    (r"``The usage I'm told is what the GPU did.''",
     (r"Failed attempts still burn GPU time;", r"no prior test checks usage")),
    (r"``If I hang up, the GPU stops.''",
     (r"\textit{Cancellation Is Not Enough}", r"arXiv 2611.08684")),
    (r"``If it fails, my SDK can tell and retry.''",
     (r"openai-go \#556: the SDK crashes", r"on a gateway's stream")),
]


class OriginsSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("Each rule protects a ", "promise", " to the client"), {1: AFFINE})
        x_badge, x_promise, x_evidence = -6.2, -5.55, 1.6
        heads = VGroup(
            Tex("what the client relies on", font_size=24, color=MUTED).move_to([x_promise, 2.2, 0], aligned_edge=LEFT),
            Tex("why we think it breaks", font_size=24, color=MUTED).move_to([x_evidence, 2.2, 0], aligned_edge=LEFT),
        )
        rows = VGroup()
        for i, ((promise, evidence), color) in enumerate(zip(ORIGINS, RULE_COLORS)):
            y = 1.25 - i * 1.2
            badge = node(x_badge, y, r=0.3, color=color, label=str(i + 1), font_size=26)
            p = Tex(promise, font_size=28).move_to([x_promise, y, 0], aligned_edge=LEFT)
            e = VGroup(*(Tex(t, font_size=23, color=MUTED) for t in evidence)).arrange(DOWN, aligned_edge=LEFT, buff=0.08)
            e.move_to([x_evidence, y, 0], aligned_edge=LEFT)
            rows.add(VGroup(badge, p, e))
        self.add(title, heads)
        for r in rows:
            self.play(FadeIn(r), run_time=0.4)
            self.gate()
