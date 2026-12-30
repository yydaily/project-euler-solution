from math import gcd

from numba import njit


@njit
def unique(a, b, c, base):
    mask = 0
    for x in (a, b, c):
        while x:
            bit = 1 << (x % base)
            if mask & bit:
                return False
            mask |= bit
            x //= base
    return True


@njit
def solve(base):
    q = base-1
    steps = [q//gcd(r, q) for r in range(q)]
    total = 0
    for lc in range((base+2)//3, (base+2)//2+1):
        for lb in range(lc-1, lc+1):
            la = base-lc-lb
            if la < 1 or la > lb:
                continue
            ua, ub, uc = base**la, base**lb, base**lc
            m = 2
            while m*m < uc and m < ua:
                for edge in range(1, m//2+1):
                    if edge*(2*m-edge) >= ua:
                        break
                    for side in range(1 if 2*edge == m else 2):
                        v = edge if side == 0 else m-edge
                        if (m-v) % 3 == 0:
                            continue
                        a, b = m*m-v*v, 2*m*v+v*v
                        if a > b:
                            a, b = b, a
                        c = m*m+m*v+v*v
                        if a >= ua or b >= ub or c >= uc:
                            continue
                        high = min((ua-1)//a, (ub-1)//b, (uc-1)//c)
                        low = 1+max((ua//base-1)//a, (ub//base-1)//b,
                                    (uc//base-1)//c)
                        if low > high:
                            continue
                        r = (a+b+c) % q
                        step = steps[r]
                        if base % 2 and step % 2:
                            continue
                        offset = step//2 if base % 2 else 0
                        low += (offset-low) % step
                        if low > high or gcd(m, v) != 1:
                            continue
                        for scale in range(low, high+1, step):
                            if unique(scale*a, scale*b, scale*c, base):
                                total += c*scale
                m += 1
    return total


if __name__ == "__main__":
    print(sum(solve(n) for n in range(9, 19)))
