from fractions import Fraction


def average(n):
    stride = 2 * n + 1
    steps = (1, -1, stride, -stride)
    board = [-1] * (stride * stride)
    start = len(board) // 2
    board[start] = 0
    contacts = []
    patterns = set()

    def walk(pos, index):
        if index == n:
            patterns.add(tuple(sorted(contacts)))
            return
        for step in steps:
            dest = pos + step
            if board[dest] >= 0:
                continue
            old = len(contacts)
            for delta in steps:
                j = board[dest + delta]
                if 0 <= j < index - 1:
                    contacts.append((1 << j) | (1 << index))
            board[dest] = index
            walk(dest, index + 1)
            board[dest] = -1
            del contacts[old:]

    # Choose the first turn. Its mirror gives the same edges.
    for i in range(2, n):
        board[start + i - 1] = i - 1
        turn = start + i - 1 + stride
        board[turn] = i
        walk(turn, i + 1)
        board[turn] = -1
    best = [0] * (1 << n)
    for pattern in patterns:
        # Record the minimum set of H positions required by each edge subset.
        subsets = [(0, 0)]
        for edge in pattern:
            subsets += [(mask | edge, k + 1) for mask, k in subsets]
        for mask, k in subsets:
            if k > best[mask]:
                best[mask] = k

    # A superset of H positions can realize every contact of a subset.
    for i in range(n):
        bit = 1 << i
        for mask in range(1 << n):
            if mask & bit and best[mask ^ bit] > best[mask]:
                best[mask] = best[mask ^ bit]
    # Each consecutive pair contributes 1/4 in expectation.
    return Fraction(n - 1, 4) + Fraction(sum(best), 1 << n)


if __name__ == "__main__":
    print(float(average(15)))
