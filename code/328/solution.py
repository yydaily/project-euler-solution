from bisect import bisect_right


def profiles(limit):
    # (capacity, offset): on a longest path the cost is h*end + offset.
    rows = [[(1, 0)], [(3, -1)]]
    while 1 << len(rows) <= limit:
        h = len(rows)
        half = 1 << (h - 1)
        prev = rows[-1]
        candidates = [(s + half, v - h * half + 1) for s, v in prev]
        candidates += [(s + 2 * half, v - s) for s, v in prev]
        frontier = []
        for s, v in reversed(candidates):
            if not frontier or v < frontier[-1][1]:
                frontier.append((s, v))
        rows.append(frontier[::-1])
    return [([s for s, _ in row], [v for _, v in row]) for row in rows]


def costs(limit):
    rows = profiles(limit)
    # left[k] includes the cost of guessing k itself.
    left = [0, 1, 2]
    values = [0, 0]
    for n in range(2, limit + 1):
        first = bisect_right(left, values[-1] - n, lo=1)
        last = n - first
        best = lower = values[-1] + n - 1
        for h in range(last.bit_length() - 1, -1, -1):
            size = 1 << h
            s = min(last, 2 * size - 1)
            k = n - s
            if left[k] >= best:
                break
            # A taller subtree must pay for h+1 distinct guesses.
            extra = max((h + 1) * (h + 2) // 2, s - size)
            lower = min(lower, max(left[k], (h + 2) * k + extra))

            # Within a plateau, moving the pivot left only helps.
            widths, offsets = rows[h]
            start = bisect_right(widths, n - bisect_right(left, best - 1))
            base = h * n
            for i in range(start, len(widths)):
                right = base + offsets[i]
                if n - s + right >= best:
                    break
                k = n - min(widths[i], last)
                bound = max(left[k], k + right)
                lower = min(lower, bound)
                best = min(best, max(bound, k + base - n))
                if widths[i] >= last:
                    break
        assert lower == best, (n, lower, best)
        values.append(best)
        left.append(n + 1 + best)
    return values


if __name__ == "__main__":
    print(sum(costs(200000)))
