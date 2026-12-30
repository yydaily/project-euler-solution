def cube_root(n):
    x = int(n**(1/3))
    while (x+1)**3 <= n:
        x += 1
    while x**3 > n:
        x -= 1
    return x


def cube_sum(n):
    # Count a^3*t <= n by fixing each coordinate up to the fourth root.
    total = 0
    i = 1
    while i**4 <= n:
        total += n//i**3 + cube_root(n//i)
        i += 1
    return total - (i-1)**2


def solve(n):
    limit = 1
    while (limit+1)**4 <= n:
        limit += 1
    sieve = bytearray([1])*(limit+1)
    primes = []
    for p in range(2, limit+1):
        if sieve[p]:
            primes.append(p)
            if p*p <= limit:
                sieve[p*p::p] = bytes((limit-p*p)//p+1)
    fourth = [p**4 for p in primes]

    def visit(start, bound):
        total = cube_sum(bound)
        for i in range(start, len(primes)):
            if fourth[i] > bound:
                break
            q = bound//fourth[i]
            total += visit(i+1, q)
            if q >= primes[i]:
                total += visit(i+1, q//primes[i])
        return total

    return visit(0, n)


if __name__ == "__main__":
    print(solve(10**18))
