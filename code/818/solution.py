from itertools import combinations
from math import comb


def third(a, b):
    return sum((-(a//s+b//s) % 3)*s for s in (1, 3, 9, 27))


def histogram():
    lines = []
    completion = [[0]*81 for _ in range(81)]
    for a in range(81):
        for b in range(a+1, 81):
            c = third(a, b)
            completion[a][b] = c
            if c > b:
                lines.append({a, b, c})

    # Equal, intersecting, parallel, skew.
    first = {0, 1, 2}
    cases = [(first, 1), ({0, 3, 6}, 117), ({3, 4, 5}, 26), ({9, 12, 15}, 936)]
    freq = [0]*13
    for second, weight in cases:
        prefix = first | second
        for line in lines:
            used = prefix | line
            k = len(used)
            three = 0
            for a, b in combinations(sorted(used), 2):
                c = completion[a][b]
                if c > b and c in used:
                    three += 1
            two = comb(k, 2) - 3*three
            one = 40*k - 2*two - 3*three
            zero = len(lines) - one - two - three
            for overlap, count in enumerate((zero, one, two, three)):
                freq[k+3-overlap] += weight*count
    return freq


def solve(n):
    freq = histogram()
    return 1080*sum(freq[k]*comb(81-k, n-k) for k in range(3, min(n, 12)+1))


if __name__ == "__main__":
    print(solve(12))
