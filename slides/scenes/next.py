from _diagrams import header_colors
from _helpers import AFFINE, bullet_points, slide_header
from scenes._settings import Slide


class NextSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("What's ", "next"), {1: AFFINE})
        bullets = bullet_points(
            [
                r"Confirm on real vLLM and GPUs, and price the wasted tokens",
                r"Report the findings to both projects",
                r"Test gateways that resume streams mid-way",
                r"Add tool-call retries, network faults and more gateways",
                r"Grow the spec, and run it in CI for every gateway release",
            ],
            title, font_size=34, step=0.9,
        )
        self.add(title)
        for b in bullets:
            self.add(b)
            self.gate()
