def append_vertex(hull, i, x):
    while len(hull) >= 2:
        u, a = hull[-2]
        v, b = hull[-1]
        if (b - a) * (i - v) < (x - b) * (v - u):
            break
        hull.pop()
    hull.append((i, x))


def lower_hull(prefix, suffix):
    # The first and last global minima can coincide.
    hull = []
    for i, v in prefix:
        append_vertex(hull, i, v)
    for i, v in suffix:
        if i > hull[-1][0]:
            append_vertex(hull, i, v)
    return hull


def solve(n):
    row_prefix, col_prefix = [], []
    row_suffix, col_suffix = [], []
    s, total = 102022661, 0
    for k in range(n):
        a = s
        b = a * a % 998388889
        s = b * b % 998388889
        total += a + b
        # Only strict prefix or suffix minima can be lower hull vertices.
        if not row_prefix or a < row_prefix[-1][1]:
            row_prefix.append((k, a))
        if not col_prefix or b < col_prefix[-1][1]:
            col_prefix.append((k, b))
        while row_suffix and a <= row_suffix[-1][1]:
            row_suffix.pop()
        while col_suffix and b <= col_suffix[-1][1]:
            col_suffix.pop()
        row_suffix.append((k, a))
        col_suffix.append((k, b))

    rows = lower_hull(row_prefix, row_suffix)
    cols = lower_hull(col_prefix, col_suffix)

    # Merge the two lists of edges in order of increasing slope.
    i = j = 0
    while i + 1 < len(rows) or j + 1 < len(cols):
        u, a = rows[i]
        v, b = cols[j]
        if j + 1 == len(cols) or (i + 1 < len(rows) and
                (rows[i+1][1] - a) * (cols[j+1][0] - v) <=
                (cols[j+1][1] - b) * (rows[i+1][0] - u)):
            i += 1
            total += b * (rows[i][0] - u)
        else:
            j += 1
            total += a * (cols[j][0] - v)
    return total


if __name__ == "__main__":
    print(solve(10**7))
