from math import fsum


def solve(n):
    rows = []
    for a in range(n):
        disjoint = 1.0
        row = 0.0
        for b in range(n - a):
            row += disjoint / (a + b + 1)
            if disjoint < 1e-22 or b + 1 == n - a:
                break
            disjoint *= (n - 1 - a - b) / (n - 1 - b)
        rows.append(row)
    return fsum(rows) / n


if __name__ == "__main__":
    print(f"{solve(20000):.10f}")
