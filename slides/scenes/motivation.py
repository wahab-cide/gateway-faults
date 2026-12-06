from _diagrams import BAD, header_colors
from _helpers import bullet_points, slide_header
from scenes._settings import Slide


class MotivationSlide(Slide):
    def construct(self):
        title = header_colors(slide_header("Why it matters: failures are ", "silent"), {1: BAD})
        bullets = bullet_points(
            [
                r"A retry can duplicate or lose output",
                r"Failed attempts still burn GPU time",
                r"An unforwarded cancel leaves a GPU working for no one",
                r"An unreadable error cannot be handled",
            ],
            title, font_size=38, step=0.95,
        )
        self.add(title)
        for b in bullets:
            self.add(b)
            self.gate()
