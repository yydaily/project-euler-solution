def solve(limit):
    primes = [p for p in range(2, 201) if all(p % q for q in range(2, p))]
    offsets = []
    step, bound = 1, limit
    for p in primes:
        jump = step % p
        offsets.append([[j for j in range(p) if (a+j*jump) % p % 7 == 0]
                        for a in range(p)])
        if bound < p:
            break
        step *= p
        bound = (bound+p-1)//p

    def visit(first, step, count, i):
        p = primes[i]
        total = count*p
        for offset in offsets[i][first % p]:
            if offset >= count:
                break
            x = first + step*offset
            if count < p:
                # At most one survivor at each offset.
                j = i+1
                while x % primes[j] % 7 == 0:
                    j += 1
                total += primes[j]-p
            else:
                size = (count-1-offset)//p + 1
                total += visit(x, step*p, size, i+1) - p*size
        return total

    return visit(1, 1, limit, 0)


if __name__ == "__main__":
    print(solve(100000000000000000))
