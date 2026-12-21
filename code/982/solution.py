from itertools import combinations_with_replacement

EPS = 1e-10


def maximise(rows, costs):
    # Each row is a <= constraint with the right-hand side last.
    m, n = len(rows), len(costs)
    for i, row in enumerate(rows):
        row[n:n] = [0.0]*m
        row[n+i] = 1.0
    rows.append([-c for c in costs] + [0.0]*(m+1))
    basis = list(range(n, n+m))
    while True:
        col = next((j for j, x in enumerate(rows[-1][:-1]) if x < -EPS), None)
        if col is None:
            return rows[-1][-1]
        eligible = (i for i in range(m) if rows[i][col] > EPS)
        r = min(eligible, key=lambda i: (rows[i][-1]/rows[i][col], basis[i]))
        basis[r] = col
        pivot = [x/rows[r][col] for x in rows[r]]
        rows[r] = pivot
        for i, row in enumerate(rows):
            if i != r and abs(row[col]) > EPS:
                rows[i] = [x-row[col]*y for x, y in zip(row, pivot)]


def solve():
    faces = range(1, 7)
    pairs = {p: i for i, p in enumerate(combinations_with_replacement(faces, 2))}
    rolls = list(combinations_with_replacement(faces, 3))
    costs = [0]*len(pairs) + [1 if a == c else 3 if a == b or b == c else 6
                             for a, b, c in rolls]
    rows = []
    for j in pairs.values():
        row = [0.0]*len(costs)
        row[j] = 1.0
        rows.append(row + [1.0])
    for i, roll in enumerate(rolls):
        for k, hidden in enumerate(roll):
            visible = roll[:k] + roll[k+1:]
            row = [0.0]*len(costs)
            row[len(pairs)+i] = 1.0
            row[pairs[visible]] = visible[1]-hidden
            rows.append(row + [visible[1]])
    return maximise(rows, costs)/216


if __name__ == "__main__":
    print(f"{solve():.6f}")
