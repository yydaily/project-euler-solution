def solve(n):
    limit = 1
    while (limit+1)**3 <= n:
        limit += 1
    sieve = bytearray([1])*(limit+1)
    primes = []
    for p in range(2, limit+1):
        if sieve[p]:
            primes.append(p)
            if p*p <= limit:
                sieve[p*p::p] = bytes((limit-p*p)//p+1)
    cubes = [p**3 for p in primes]

    def visit(start, bound):
        total = bound
        for i in range(start, len(primes)):
            if cubes[i] > bound:
                break
            q = bound//cubes[i]
            while q:
                total += visit(i+1, q)
                q //= primes[i]
        return total

    return visit(0, n)


if __name__ == "__main__":
    print(solve(10**18))
