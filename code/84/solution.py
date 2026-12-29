from random import Random


def simulate():
    rng = Random(84)
    rolls = [(a + b, a == b) for a in range(1, 5) for b in range(1, 5)]

    # Precompute only the movement that precedes a possible card draw.
    def move(pos, doubles, steps, double):
        doubles = doubles + 1 if double else 0
        pos = (pos + steps) % 40
        if doubles == 3 or pos == 30:
            return 10, 0, False
        return pos, doubles, pos in (2, 7, 17, 22, 33, 36)

    moves = [
        [[move(pos, doubles, *roll) for roll in rolls] for doubles in range(3)]
        for pos in range(40)
    ]
    next_railway = {7: 15, 22: 25, 36: 5}
    visits = [0] * 40
    for _ in range(128):
        chest = [0, 10] + [None] * 14
        chance = [0, 10, 11, 24, 39, 5, "R", "R", "U", "back"] + [None] * 6
        rng.shuffle(chest)
        rng.shuffle(chance)
        pos = doubles = cc = ch = 0
        for _ in range(100_000):
            pos, doubles, draw = moves[pos][doubles][rng.getrandbits(4)]
            if not draw:
                visits[pos] += 1
                continue
            if pos in (7, 22, 36):
                card = chance[ch]
                ch = (ch + 1) % 16
                if card == "R":
                    pos = next_railway[pos]
                elif card == "U":
                    pos = 28 if pos == 22 else 12
                elif card == "back":
                    pos -= 3
                elif card is not None:
                    pos = card
                    if pos == 10:
                        doubles = 0
            # CH3 can send us back three squares to CC3.
            if pos in (2, 17, 33):
                card = chest[cc]
                cc = (cc + 1) % 16
                if card is not None:
                    pos = card
                    if pos == 10:
                        doubles = 0
            visits[pos] += 1
    return visits


if __name__ == "__main__":
    visits = simulate()
    order = sorted(range(40), key=visits.__getitem__, reverse=True)
    print("".join(f"{square:02d}" for square in order[:3]))
