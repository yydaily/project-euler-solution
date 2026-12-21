from heapq import heapreplace

MOD = 1234567891


def solve(n, rounds):
    heap = list(range(2, n+1))
    while rounds and heap[0]**2 < n:
        heapreplace(heap, heap[0]**2)
        rounds -= 1
    cycles, extra = divmod(rounds, n-1)
    exponent = pow(2, cycles, MOD-1)
    total = 0
    for i, x in enumerate(sorted(heap)):
        v = pow(x, exponent, MOD)
        total += v*v if i < extra else v
    return total % MOD


if __name__ == "__main__":
    print(solve(10000, 10000000000000000))
