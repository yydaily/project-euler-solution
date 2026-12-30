from heapq import merge

MOD = 10**9+7


def solve(n, low, high):
    # Negative signs encode the Liouville weight.
    a, b = [1], [1]
    fa, fb = [1], [1]
    for p in range(2, n+1):
        if any(p % d == 0 for d in range(2, p)):
            continue
        e, q = 0, n
        while q:
            q //= p
            e += q
        if len(a)*len(fa) > len(b)*len(fb):
            a, b = b, a
            fa, fb = fb, fa
        target = fa if p >= 37 else a
        size = len(target)
        for i in range(size*e):
            target.append(-p*target[i])

    a.sort(key=abs)
    b.sort(key=abs)

    def stream(values, factors, reverse):
        def row(factor):
            for x in (reversed(values) if reverse else values):
                yield factor*x
        return merge(*(row(f) for f in factors), key=abs, reverse=reverse)

    # Both right-hand prefixes grow as x decreases.
    upper = stream(b, fb, False)
    lower = stream(b, fb, False)
    y, z = next(upper, None), next(lower, None)
    total = subtotal = 0
    for x in stream(a, fa, True):
        while y is not None and abs(x*y) <= high:
            subtotal += y
            y = next(upper, None)
        while z is not None and abs(x*z) < low:
            subtotal -= z
            z = next(lower, None)
        total += x*subtotal
    return total % MOD


if __name__ == "__main__":
    print(solve(70, 10**20, 10**60))
