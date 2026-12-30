from math import isqrt


def pi(n):
    if n < 2:
        return 0
    root = isqrt(n)
    small = [i-1 for i in range(root+1)]
    large = [0] + [n//i-1 for i in range(1, root+1)]
    for p in range(2, root+1):
        before = small[p-1]
        if small[p] == before:
            continue
        for i in range(1, min(root, n//(p*p))+1):
            d = i*p
            large[i] -= (large[d] if d <= root else small[n//d])-before
        for j in range(root, p*p-1, -1):
            small[j] -= small[j//p]-before
    return large[1]


def count(n):
    # One prime, two primes (even and odd sums), then three or more.
    primes = pi(n)
    if n < 4:
        return primes
    # For n >= 4 only the odd endpoint can contribute to pi(n)-pi(n-2).
    odd = (n-1) | 1
    extra = all(odd % d for d in range(3, isqrt(odd)+1, 2))
    pairs = (n//2-1) + (primes-extra-1)
    length = max(0, n//2-2)
    return primes + pairs + length*(n-4-length)


def solve():
    a, b = 1, 1
    total = 0
    for _ in range(3, 45):
        a, b = b, a+b
        total += count(b)
    return total


if __name__ == "__main__":
    print(solve())
