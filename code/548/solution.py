from math import comb

LIMIT = 10**16


def matches(value, shape):
    # Remove known small factors. The remaining multiplicity bounds the search.
    need = list(shape)
    degree = sum(need)
    p = 2
    while need and p**degree <= value:
        e = 0
        while value % p == 0:
            value //= p
            e += 1
        if e:
            if e not in need:
                return False
            need.remove(e)
            degree -= e
        p += 1 if p == 2 else 2
        if degree == 1:
            while p*p <= value:
                if value % p == 0:
                    return False
                p += 2
            return value > 1
    return value == 1 and not need


def search(shape, ways, bound):
    total = 0
    for e in range(1, bound+1):
        new = [0]*(len(ways)+e)
        # Insert t new pure factors and distribute the remaining copies.
        for k, count in enumerate(ways):
            if count:
                for t in range(e+1):
                    new[k+t] += count*comb(k+t, t)*comb(k+e-1, e-t)
        value = sum(new)
        if value > LIMIT:
            break
        nxt = shape + [e]
        if matches(value, nxt):
            total += value
        total += search(nxt, new, e)
    return total


if __name__ == "__main__":
    # The empty factorization gives 1, and a single prime power cannot match.
    print(1+sum(search([e], [0]+[comb(e-1, k) for k in range(e)], e)
                for e in range(1, 54)))
