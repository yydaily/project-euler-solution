from collections import Counter

MOD = 10**9 + 7


def solve(n):
    prime = bytearray(b"\1") * (n + 1)
    counts = Counter()
    for p in range(2, n + 1):
        if not prime[p]:
            continue
        if p * p <= n:
            prime[p*p::p] = bytes((n - p*p) // p + 1)
        x = n
        e = 0
        while x >= p:
            x //= p
            e += x
        counts[e] += 1

    groups = sorted(counts.items(), reverse=True)
    start, total = 1, 0
    while start <= groups[0][0]:
        end = groups[0][0]
        ways = 1
        for e, count in groups:
            if e < start:
                break
            q = e // start
            end = min(end, e // q)
            ways = ways * pow(q + 1, count, MOD) % MOD
        total += (end - start + 1) * (ways - 1)
        start = end + 1
    return total % MOD


if __name__ == "__main__":
    print(solve(10000000))
