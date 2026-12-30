def solve(n):
    if n < 2:
        return 0.0
    limit = n // 2
    # Byte codes 0, 1, 2 denote 0, +1, -1. Code 3 has no prime factor yet.
    mu = bytearray([3]) * (limit + 1)
    mu[1] = 1
    flip = bytes.maketrans(bytes((1, 2, 3)), bytes((2, 1, 2)))
    for p in range(2, limit + 1):
        if mu[p] == 3:
            mu[p::p] = mu[p::p].translate(flip)
            if p*p <= limit:
                mu[p*p::p*p] = bytes(limit // (p*p))

    # Adding pairs with larger coordinate j increases A by H(j-1)/j.
    last = 0
    h = a = total = 0.0
    for d in range(limit, 0, -1):
        if not mu[d]:
            continue
        t = n // d
        while last < t:
            last += 1
            u = 1 / last
            a += h * u
            h += u
        total += (a if mu[d] == 1 else -a) / (d*d)
    return n/2 - 1 + total


if __name__ == "__main__":
    print(f"{solve(10**7):.4f}")
