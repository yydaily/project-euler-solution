from functools import lru_cache

NEIGHBORS = [[j for j in range(25) if abs(i // 5 - j // 5) + abs(i % 5 - j % 5) == 1]
             for i in range(25)]


def solve_system(rows):
    # Eliminate positions in row-major order. Only five diagonals on each side.
    for i, pivot in enumerate(rows):
        for j in range(i + 1, min(i + 6, 25)):
            if rows[j][i]:
                factor = rows[j][i] / pivot[i]
                for k in range(i + 1, min(i + 6, 25)):
                    rows[j][k] -= factor * pivot[k]
                rows[j][25] -= factor * pivot[25]
    values = [0.0] * 25
    for i in range(24, -1, -1):
        tail = sum(rows[i][j] * values[j] for j in range(i + 1, min(i + 6, 25)))
        values[i] = (rows[i][25] - tail) / rows[i][i]
    return values


@lru_cache(None)
def expected(bottom, top):
    if top == 31:
        return [0.0] * 25
    carrying = bin(bottom).count('1') + bin(top).count('1') == 4
    rows = [[0.0] * 26 for _ in range(25)]
    for i, neighbors in enumerate(NEIGHBORS):
        row = rows[i]
        bit = 1 << (i % 5)
        # Values refer to arrival before automatically picking up or dropping.
        if not carrying and i >= 20 and bottom & bit:
            row[i] = 1
            row[25] = expected(bottom ^ bit, top)[i]
        elif carrying and i < 5 and not top & bit:
            row[i] = 1
            row[25] = expected(bottom, top | bit)[i]
        else:
            row[i] = row[25] = len(neighbors)
            for j in neighbors:
                row[j] = -1
    return solve_system(rows)


if __name__ == "__main__":
    print(f"{expected(31, 0)[12]:.6f}")
