from math import isqrt, prod

P = 2_000_000_011
LIMIT = 256


def solve():
    small = {}

    def build(i, cost, residue, powers):
        if i == 3:
            if residue not in small or small[residue][0] > cost:
                small[residue] = (cost, powers)
            return
        q = (2, 3, 5)[i]
        for e in range((LIMIT-cost)//(q-1)+1):
            build(i+1, cost+e*(q-1), residue, powers+(e,))
            residue = residue*q % P

    build(0, 0, 1, ())
    primes = [(q, pow(q, -1, P)) for q in range(7, LIMIT+2)
              if all(q % d for d in range(2, isqrt(q)+1))]
    best, factors = LIMIT+1, []

    def search(start, cost, need, path):
        nonlocal best, factors
        hit = small.get(need)
        if hit and cost+hit[0] < best:
            best = cost+hit[0]
            factors = [q for q, e in zip((2, 3, 5), hit[1]) for _ in range(e)] + path
        for i in range(start, len(primes)):
            q, inv = primes[i]
            if cost+q-1 >= best:
                break
            path.append(q)
            search(i, cost+q-1, need*inv % P, path)
            path.pop()

    search(0, 0, P-1, [])
    # Certify that the minimum excess cost is attained by a simple chain.
    used = set()
    value = 1
    for q in factors:
        x = pow(value, -1, P)
        value = value*q % P
        if value == x or x in used or value in used:
            raise ValueError("Repeated endpoint")
        used.update((x, value))
    if value != P-1:
        raise ValueError("No certificate within the budget")
    return prod(factors)


if __name__ == "__main__":
    print(solve())
