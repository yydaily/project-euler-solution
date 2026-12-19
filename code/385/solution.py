from math import gcd, isqrt


def solve(limit):
    total = 0
    # Sort the primitive x-coordinates, with w determined by the centroid.
    for u in range(-7, 8):
        for v in range(u, 8):
            w = -u-v
            if v > w or gcd(u, v) != 1:
                continue
            q = u*u + u*v + v*v
            if 39 % q:
                continue
            d = 39 // q
            width = max(-u, w)
            height = w-u
            copies = 1 if u == v or v == w else 2
            # Each orbit of k^2 - 3*m^2 = d has one seed with k > 2*m.
            for seed in range(isqrt(d) + 1):
                m = seed
                k = isqrt(d + 3*m*m)
                if k <= 2*m or k*k - 3*m*m != d:
                    continue
                while k*width <= limit and m*height <= limit:
                    total += copies * 3*q*k*m
                    k, m = 2*k + 3*m, k + 2*m
    return total


if __name__ == "__main__":
    print(solve(10**9))
