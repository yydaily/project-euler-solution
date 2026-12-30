from math import isqrt

MOD = 10**9 + 7


def layer(t):
    k = isqrt(t)
    r = t-k*k
    return k*(8*k*k+3*k+1)//3 + 2*((2*k+1)*r + max(0, r-k))


def solve(n):
    side, high = 0, n+1
    while high-side > 1:
        mid = (side+high)//2
        if mid**3 <= n:
            side = mid
        else:
            high = mid

    # Sum of minimum areas for all volumes through side^3.
    complete = side*(108*side**4+15*side**3+40*side**2+15*side+2)//30
    total = 3*n*(n+1)-complete
    volume, area = side**3, 6*side**2
    for phase, face in enumerate((side*side, side*(side+1), (side+1)**2)):
        if volume == n:
            break
        t = min(n-volume, face)
        total -= area*t + layer(t)
        volume += t
        area += 4*side + 2*phase
    return total % MOD


if __name__ == "__main__":
    print(solve(10**16))
