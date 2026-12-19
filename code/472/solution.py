MOD = 10**8


def triangle(t):
    return (t+1)*(t+2)//2 if t >= 0 else 0


def rectangle(x, y, t):
    a, b, _, _ = x
    c, d, _, _ = y
    return (triangle(t-a-c) - triangle(t-b-1-c)
            - triangle(t-a-d-1) + triangle(t-b-d-2))


def solve(n):
    # Each piece (lo, hi, slope, bias) describes the extra seats on one side.
    pieces = [(0, 1, 0, 0)]
    p = 1
    total = 0
    while 2*p < n:
        pieces.extend([(2*p, 3*p-1, 0, p), (3*p, 4*p-1, 1, -2*p)])
        p *= 2
    for x in pieces:
        for y in pieces:
            a, b, sx, bx = x
            c, d, sy, by = y
            p = 1
            while 2*p < n:
                if 2*p > b+d:
                    break
                if 4*p > a+c:
                    for lo, hi, s, bias in pieces:
                        if lo >= 2*p:
                            break
                        low, high = 2*p+lo, min(n-1, 2*p+hi)
                        if low > min(high, b+d):
                            break
                        if high < a+c:
                            continue
                        # Match the optimum p + h(x+y-2p).
                        delta = (p+bias-2*p*s-bx-by)*(1-2*s)
                        if sx == sy == s:
                            if delta == 0:
                                total += rectangle(x, y, high)-rectangle(x, y, low-1)
                        elif sx == sy:
                            if low <= delta <= high:
                                total += max(0, min(b, delta-c)-max(a, delta-d)+1)
                        elif sx != s and a <= delta <= b:
                            total += max(0, min(d, high-delta)-max(c, low-delta)+1)
                        elif sy != s and c <= delta <= d:
                            total += max(0, min(b, high-delta)-max(a, low-delta)+1)
                p *= 2
    # Lengths one and two are outside the dyadic blocks.
    return (total + (1 if n == 1 else 3)) % MOD


if __name__ == "__main__":
    print(f"{solve(10**12):08d}")
