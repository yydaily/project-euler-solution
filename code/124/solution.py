from math import isqrt


def group(value, limit):
    primes = []
    rest = value
    for p in range(2, isqrt(value) + 1):
        if p * p > rest:
            break
        if rest % p:
            continue
        rest //= p
        if rest % p == 0:
            return []  # A radical cannot contain a squared prime.
        primes.append(p)
    if rest > 1:
        primes.append(rest)

    members = [value]
    for p in primes:
        # Include entries appended during this pass to generate higher powers.
        bound = limit // p
        for n in members:
            if n <= bound:
                members.append(n * p)
    return members


limit, target = 100_000, 10_000
rank = target
for value in range(1, target + 1):
    members = group(value, limit)
    if rank <= len(members):
        members.sort()
        print(members[rank - 1])
        break
    rank -= len(members)
