from math import isqrt

MOD = 10**9 + 7


def layer(t):
    k = isqrt(t)
    r = t-k*k
    return k*(8*k*k+3*k+1)//3 + 2*((2*k+1)*r + max(0, r-k))


def solve(n):
    area = 6
    volume = side = 1
    total = 3*n*(n+1)-area
    while volume < n:
        for phase, face in enumerate((side*side, side*(side+1), (side+1)**2)):
            t = min(n-volume, face)
            total -= area*t + layer(t)
            volume += t
            if volume == n:
                return total % MOD
            area += 4*side + 2*phase
        side += 1
    return total % MOD


if __name__ == "__main__":
    print(solve(10**16))
