from math import gcd

from numba import njit


@njit
def solve(base):
    total = 0
    for lc in range((base+2)//3, (base+2)//2+1):
        for lb in range(lc-1, lc+1):
            la = base-lc-lb
            if la < 1 or la > lb:
                continue
            ua, ub, uc = base**la, base**lb, base**lc
            m = 2
            while m*m < uc and m < ua:
                reach = min(m//2, (ua-1)//m)
                for edge in range(1, reach+1):
                    for side in range(1 if 2*edge == m else 2):
                        v = edge if side == 0 else m-edge
                        if (m-v) % 3 == 0:
                            continue
                        a, b = m*m-v*v, 2*m*v+v*v
                        if a > b:
                            a, b = b, a
                        c = m*m+m*v+v*v
                        high = min((ua-1)//a, (ub-1)//b, (uc-1)//c)
                        if not high:
                            continue
                        low = 1+max((ua//base-1)//a, (ub//base-1)//b,
                                    (uc//base-1)//c)
                        if low > high or gcd(m, v) != 1:
                            continue
                        for scale in range(low, high+1):
                            if (scale*(a+b+c)-base*(base-1)//2) % (base-1):
                                continue
                            mask = 0
                            for x in (scale*a, scale*b, scale*c):
                                while x:
                                    mask |= 1 << (x % base)
                                    x //= base
                            if mask == (1 << base)-1:
                                total += c*scale
                m += 1
    return total


if __name__ == "__main__":
    print(sum(solve(n) for n in range(9, 19)))
