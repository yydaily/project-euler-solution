from math import isqrt


def unrestricted(n):
    total = 0
    for y in range(2, isqrt(n)+1):
        limit = n//y
        x, end = y+1, min(2*y-1, limit)
        while x <= end:
            # All x in this interval allow the same range of scale factors.
            q = limit//x
            last = min(end, limit//q)
            total += y*((x+last)*(last-x+1)//2)*(q*(q+1)//2)
            x = last+1
    return total


def solve(n):
    limit = isqrt(n//6)
    mu = [0]*(limit+1)
    mu[1] = 1
    for d in range(1, limit+1):
        for j in range(2*d, limit+1, d):
            mu[j] -= mu[d]
    return sum(mu[d]*d*d*unrestricted(n//(d*d))
               for d in range(1, limit+1) if mu[d])


if __name__ == "__main__":
    print(solve(10**9))
