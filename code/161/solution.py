from collections import defaultdict


def tilings(width, height):
    states = {0: 1}
    for pos in range(width * height):
        row, col = divmod(pos, width)
        # Bit zero is the current cell. Store the two other squares.
        masks = []
        if col + 2 < width:
            masks.append((1 << 1) | (1 << 2))
        if row + 2 < height:
            masks.append((1 << width) | (1 << (2 * width)))
        if row + 1 < height and col + 1 < width:
            masks.append((1 << 1) | (1 << width))
            masks.append((1 << 1) | (1 << (width + 1)))
            masks.append((1 << width) | (1 << (width + 1)))
        if row + 1 < height and col > 0:
            masks.append((1 << (width - 1)) | (1 << width))

        following = defaultdict(int)
        for mask, ways in states.items():
            if mask & 1:
                following[mask >> 1] += ways
                continue
            for piece in masks:
                if not mask & piece:
                    following[(mask | piece) >> 1] += ways
        states = following
    return states[0]


if __name__ == "__main__":
    print(tilings(9, 12))
