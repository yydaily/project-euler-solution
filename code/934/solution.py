def solve(limit):
    primes = [p for p in range(2, 201) if all(p % q for q in range(2, p))]
    step = 1
    jumps = []
    for p in primes:
        jumps.append(pow(step, -1, p))
        step *= p

    def visit(first, step, count, i):
        p = primes[i]
        if count < p:
            total = 0
            for x in range(first, first + step*count, step):
                j = i
                while x % primes[j] % 7 == 0:
                    j += 1
                total += primes[j]
            return total

        # Charge p to everyone, then replace it only in surviving classes.
        total = count*p
        for r in range(0, p, 7):
            offset = (r - first) * jumps[i] % p
            size = (count - 1 - offset) // p + 1
            total += visit(first + step*offset, step*p, size, i+1) - p*size
        return total

    return visit(1, 1, limit, 0)


if __name__ == "__main__":
    print(solve(100000000000000000))
