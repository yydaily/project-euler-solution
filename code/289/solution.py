from functools import lru_cache

MOD = 10**10


@lru_cache(None)
def matchings(points):
    if not points:
        return [()]
    result = []
    for j in range(1, len(points), 2):
        for inside in matchings(points[1:j]):
            for outside in matchings(points[j + 1:]):
                result.append(((points[0], points[j]),) + inside + outside)
    return result


def transitions(state, pos, incoming, outgoing):
    size = len(state)
    # The new external ends are in frontier order, their local ends in reverse.
    after = tuple(range(size, size + outgoing))
    local = tuple(range(size + outgoing, size + 2 * outgoing))
    remaining = tuple(range(pos)) + after + tuple(range(pos + incoming, size))
    index = {v: i for i, v in enumerate(remaining)}
    points = tuple(range(pos, pos + incoming)) + local
    result = {}
    for pairs in matchings(points):
        mate = list(state + local[::-1] + after[::-1])
        for i, (a, b) in enumerate(pairs):
            x, y = mate[a], mate[b]
            if x == b and (remaining or i + 1 < len(pairs)):
                break  # A closed loop cannot reconnect to the rest.
            mate[x], mate[y] = y, x
        else:
            key = tuple(index[mate[v]] for v in remaining)
            result[key] = result.get(key, 0) + 1
    return result


def paths(width, height):
    # Interior rows reuse the same local moves, independent of path counts.
    cached_transitions = lru_cache(None)(transitions)
    dp = {(): 1}
    for row in range(height + 1):
        pos = 0
        for col in range(width + 1):
            vertical = 1 if col in (0, width) else 2
            horizontal = 1 if row in (0, height) else 2
            incoming = (vertical if row else 0) + (horizontal if col else 0)
            down = vertical if row < height else 0
            outgoing = down + (horizontal if col < width else 0)
            nxt = {}
            for state, count in dp.items():
                for key, ways in cached_transitions(state, pos, incoming, outgoing).items():
                    nxt[key] = (nxt.get(key, 0) + count * ways) % MOD
            dp = nxt
            pos += down
    return dp[()]


if __name__ == "__main__":
    print(paths(6, 10))
