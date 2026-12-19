def root(n, e):
    lo, hi = 1, n+1
    while hi-lo > 1:
        mid = (lo+hi)//2
        if mid**e <= n:
            lo = mid
        else:
            hi = mid
    return lo


def solve(n):
    total = 0
    e = 2
    while 2**e <= n:
        a = root(n, e)
        # Every possible return point fits below the last base.
        x, weight = a-1, 1
        while x >= 2:
            total += (x-1)*weight
            x = root(x, e)
            weight += 2

        slack = n-a**e
        levels = valid = 0
        while True:
            levels += 1
            valid += a <= slack
            r = root(a, e)
            if r**e != a:
                break
            a = r
        total += levels*valid
        e += 1
    return total


if __name__ == "__main__":
    print(solve(10**18))
