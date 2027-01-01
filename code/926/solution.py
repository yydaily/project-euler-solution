from collections import Counter
from math import isqrt

MOD = 10**9 + 7


def solve(n):
    if n < 2:
        return 0
    r = isqrt(n)
    small = [i-1 for i in range(r+1)]
    large = [0] + [n//i-1 for i in range(1, r+1)]
    counts = Counter()
    for p in range(2, r+1):
        if small[p] == small[p-1]:
            continue
        prev = small[p-1]
        for i in range(1, min(r, n//(p*p))+1):
            q = i*p
            large[i] -= (large[q] if q <= r else small[n//q]) - prev
        for i in range(r, p*p-1, -1):
            small[i] -= small[i//p]-prev
        x = n
        e = 0
        while x >= p:
            x //= p
            e += x
        counts[e] += 1

    # For p > r, the exponent in n! is exactly floor(n/p).
    last = small[r]
    for e in range(r, 0, -1):
        if large[e] > last:
            counts[e] = large[e] - last
            last = large[e]

    # Each factor is constant on [left, right). Remove it at right.
    starts, stops = {}, {}
    for e, count in counts.items():
        left = 1
        while left <= e:
            q = e // left
            right = e // q + 1
            factor = pow(q + 1, count, MOD)
            starts[left] = starts.get(left, 1) * factor % MOD
            stops[right] = stops.get(right, 1) * factor % MOD
            left = right

    ways, previous, total = starts[1], 1, 0
    for right in sorted(stops):
        total += (right - previous) * (ways - 1)
        ways = ways * starts.get(right, 1) * pow(stops[right], -1, MOD) % MOD
        previous = right
    return total % MOD


if __name__ == "__main__":
    print(solve(10000000))
