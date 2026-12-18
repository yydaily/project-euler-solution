from math import isqrt


def solve(limit):
    pairs = []
    for p in range(5, limit, 4):
        if any(p % d == 0 for d in range(2, isqrt(p) + 1)):
            continue
        for x in range(1, isqrt(p) + 1):
            y = isqrt(p - x*x)
            if x*x + y*y == p:
                pairs.append((x, y))
                break

    def visit(start, a, b):
        total = min(abs(a), abs(b))
        for i in range(start, len(pairs)):
            x, y = pairs[i]
            total += visit(i + 1, a*x - b*y, a*y + b*x)
            total += visit(i + 1, a*x + b*y, b*x - a*y)
        return total

    # Fix the first factor to remove conjugate duplicates.
    return sum(visit(i + 1, x, y) for i, (x, y) in enumerate(pairs))


if __name__ == "__main__":
    print(solve(150))
