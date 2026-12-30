from bisect import bisect_left, bisect_right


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
    for row in rows:
        # Certify the monotonicity used by the two binary searches.
        if any(v - w > u - x for (w, v), (x, u) in zip(row, row[1:])):
            raise ValueError("Non-monotone profile")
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

            # Right cost rises as width grows, while left cost falls.
            widths, offsets = rows[h]
            base = h * n
            lo, hi = 0, len(widths)
            while lo < hi:
                mid = (lo + hi) // 2
                k = n - min(widths[mid], last)
                if k + base + offsets[mid] < left[k]:
                    lo = mid + 1
                else:
                    hi = mid
            if lo:
                k = n - min(widths[lo - 1], last)
                lower = min(lower, left[k])
            if lo < len(widths):
                k = n - min(widths[lo], last)
                lower = min(lower, k + base + offsets[lo])

            # The upper bound also needs the right cost to cover shorter paths.
            i = bisect_left(offsets, -n, lo)
            if i:
                k = n - min(widths[i - 1], last)
                best = min(best, max(left[k], k + base - n))
            if i < len(widths):
                k = n - min(widths[i], last)
                best = min(best, k + base + offsets[i])
        assert lower == best, (n, lower, best)
        values.append(best)
        left.append(n + 1 + best)
    return values


if __name__ == "__main__":
    print(sum(costs(200000)))
