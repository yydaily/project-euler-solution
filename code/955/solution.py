def divisors(n):
    factors = [1]
    p = 2
    while p*p <= n:
        base = len(factors)
        power = 1
        while n % p == 0:
            power *= p
            n //= p
            factors.extend(factors[i]*power for i in range(base))
        p += 1 if p == 2 else 2
    if n > 1:
        factors += [x*n for x in factors]
    return sorted(factors)


def solve(target):
    k, index = 2, 0
    for step in range(1, target):
        best = 1
        other = divisors(k+1)
        for x in divisors(k):
            for y in other:
                d = x*y
                if d >= k:
                    break
                if d > best and (d % 2 or (k//x)*((k+1)//y) % 2):
                    best = d
        b = (k*(k+1))//best
        k = (b+best-1)//2
        index += k-best
    return index


if __name__ == "__main__":
    print(solve(70))
