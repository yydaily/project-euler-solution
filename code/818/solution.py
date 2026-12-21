from math import comb


def third(a, b):
    return sum((-(a//s+b//s) % 3)*s for s in (1, 3, 9, 27))


def histogram():
    lines = []
    for a in range(81):
        for b in range(a+1, 81):
            c = third(a, b)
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
            for last in lines:
                freq[len(used | last)] += weight
    return freq


def solve(n):
    freq = histogram()
    return 1080*sum(freq[k]*comb(81-k, n-k) for k in range(3, min(n, 12)+1))


if __name__ == "__main__":
    print(solve(12))
