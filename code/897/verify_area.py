"""Verify polygon area bounds with outward rounding on a fixed-point grid."""

S = 1 << 90

def up(x, y=S):
    return (x + y - 1) // y

def root(z, t=4 * S ** 3):
    # The two inequalities below certify the floor independently of Newton iteration.
    y = 2 * S
    while True:
        d = ((y + z) * (y * y + z * z) - t) // ((y + z) ** 2 + 2 * y * y)
        if d == 0:
            break
        y -= d
    while (y + z) * (y * y + z * z) > t:
        y -= 1
    assert (y + z) * (y * y + z * z) <= t < (y + 1 + z) * ((y + 1) ** 2 + z * z)
    return y

def chain(r, n):

    def extend(a, b):
        # Bound consecutive ratios, then accumulate products along each side.
        lo = [a, b]
        hi = [a, b + 1]
        (u, v) = (a * S // (b + 1), up(a * S, b))
        for i in range(2, n):
            (l, h) = (root(v), root(u) + 1)
            lo.append(lo[-1] * l // S)
            hi.append(up(hi[-1] * h))
            (u, v) = (S * S // h, up(S * S, l))
        return (lo, hi)
    return (extend(r, root(-S, 4 * r ** 3)), extend(S, root(-r)))

def solve(n):
    best = 0
    bound = 0
    leaves = 0

    def check(a, b, x, y):
        nonlocal best, bound, leaves
        ((la, ha), (ra, ta)) = x
        ((lb, hb), (rb, tb)) = y
        valid = [i for i in range(1, n - 1) if lb[i] * la[1] <= tb[n - 2 - i] * hb[1] and ha[i] * hb[1] >= ra[n - 2 - i] * la[1]]
        if not valid:
            return
        if b - a > S >> 46:
            m = (a + b) // 2
            z = chain(m, n)
            check(a, m, x, z)
            check(m, b, z, y)
            return
        for i in valid:
            j = n - 2 - i
            # Negative coordinates on the left, positive ones on the right.
            lower = [-up(ha[k] * hb[1], la[1]) for k in range(i, 0, -1)] + [-b] + ra[:j + 1]
            upper = [-(lb[k] * la[1] // hb[1]) for k in range(i, 0, -1)] + [-a] + tb[:j + 1]
            L = [-up(-u * S, -upper[0]) if u < 0 else u * S // upper[-1] for u in lower]
            H = [-(-u * S // -lower[0]) if u < 0 else up(u * S, lower[-1]) for u in upper]
            L[0] = H[0] = -S
            L[-1] = H[-1] = S
            assert all((L[k] <= H[k] < L[k + 1] for k in range(n - 1)))
            poly = lambda p: 4 * S ** 5 - sum(((v - u) * (u ** 4 + v ** 4) for (u, v) in zip(p, p[1:])))
            # A feasible polygon supplies a lower bound. Bound each trapezoid separately.
            best = max(best, poly(L))
            bound = max(bound, 4 * S ** 5 - sum(((L[k + 1] - H[k]) * (min(L[k] ** 4, H[k] ** 4) + min(L[k + 1] ** 4, H[k + 1] ** 4)) for k in range(n - 1))))
            leaves += 1
    check(0, S, chain(0, n), chain(S, n))
    print(n, leaves, best / (2 * S ** 5), bound / (2 * S ** 5), flush=True)
    assert (best * 10 ** 9 + S ** 5) // (2 * S ** 5) == (bound * 10 ** 9 + S ** 5) // (2 * S ** 5)
solve(5)
solve(101)
