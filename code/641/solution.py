from functools import lru_cache
from math import isqrt


def solve(root):
    # root = floor(sqrt(number of dice))
    limit = min(isqrt(root), 10**6)
    mu = [1]*(limit+1)
    composite = bytearray(limit+1)
    for p in range(2, limit+1):
        if composite[p]:
            continue
        for j in range(p, limit+1, p):
            composite[j] = 1
            mu[j] = -mu[j]
        for j in range(p*p, limit+1, p*p):
            mu[j] = 0
    prefix = [0]*(limit+1)
    positive = [0]*(limit+1)
    for i in range(1, limit+1):
        prefix[i] = prefix[i-1]+mu[i]
        positive[i] = positive[i-1]+(mu[i] == 1)

    @lru_cache(None)
    def mertens(x):
        if x <= limit:
            return prefix[x]
        result = 1
        left = 2
        while left <= x:
            q = x//left
            right = x//q
            result -= (right-left+1)*mertens(q)
            left = right+1
        return result

    a, total = 1, 0
    while a**3 <= root:
        x = isqrt(root//a**3)
        if x <= limit:
            total += positive[x]
        else:
            free = sum(mu[d]*(x//(d*d)) for d in range(1, isqrt(x)+1))
            total += (free+mertens(x))//2
        a += 1
    return total


if __name__ == "__main__":
    print(solve(10**18))
