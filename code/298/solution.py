from collections import defaultdict
from functools import lru_cache


@lru_cache(None)
def moves(state):
    # Larry's order, labelled by Robin's FIFO positions. Zero means Larry only.
    size = len(state)
    result = []
    for label in range(1, size + 1):
        if label in state:
            i = state.index(label)
            result.append((state[:i] + state[i + 1:] + (label,), 0, 1))
        else:
            result.append((state[1:] + (label,), -1, 1))

    # Robin misses: the oldest label disappears and every other label shifts.
    shifted = tuple(max(0, x - 1) for x in state) if size == 5 else state
    for i, label in enumerate(state):
        if label == 0:
            result.append((shifted[:i] + shifted[i + 1:] + (5,), 1, 1))
    unseen = 10 - size - state.count(0)
    if unseen:
        result.append(((shifted + (min(5, size + 1),))[-5:], 0, unseen))
    return result


def expected(turns):
    paths = 10**turns
    width = paths.bit_length()
    # At turn t, field t + diff counts the paths with this score difference.
    dp = {(): 1}
    for _ in range(turns):
        nxt = defaultdict(int)
        for state, packed in dp.items():
            for new, delta, count in moves(state):
                nxt[new] += (packed * count) << ((1 + delta) * width)
        dp = nxt

    packed = sum(dp.values())
    mask = (1 << width) - 1
    total = 0
    for diff in range(-turns, turns + 1):
        total += abs(diff) * (packed & mask)
        packed >>= width
    return total / paths


if __name__ == "__main__":
    print(f"{expected(50):.8f}")
