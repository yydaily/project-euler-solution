def append_vertex(hull, i, x):
    while len(hull) >= 2:
        u, a = hull[-2]
        v, b = hull[-1]
        if (b - a) * (i - v) < (x - b) * (v - u):
            break
        hull.pop()
    hull.append((i, x))


def solve(n):
    rows, cols = [], []
    s, total = 102022661, 0
    for k in range(n):
        a = s
        b = a * a % 998388889
        s = b * b % 998388889
        total += a + b
        append_vertex(rows, k, a)
        append_vertex(cols, k, b)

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
