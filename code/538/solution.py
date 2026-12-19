from bisect import bisect_left
from math import prod


def solve(limit):
    pop = getattr(int, "bit_count", lambda x: bin(x).count("1"))
    powers = [3**i for i in range(limit.bit_length()+1)]
    sides = []
    best = perimeter = total = 0
    for n in range(1, limit+1):
        x = (1 << pop(3*n)) + powers[pop(n)] + pop(n+1)
        i = bisect_left(sides, x)
        if i+3 >= len(sides) or sides[i+3] != x:
            sides.insert(i, x)
            # Only new blocks of four containing x can improve the maximum.
            for j in range(max(i-3, 0), min(i+1, len(sides)-3)):
                block = sides[j:j+4]
                p = sum(block)
                if p <= 2*block[-1]:
                    continue
                score = prod(p-2*y for y in block)
                if (score, p) > (best, perimeter):
                    best, perimeter = score, p
        total += perimeter
    return total


if __name__ == "__main__":
    print(solve(3000000))
