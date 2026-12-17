from math import isqrt


def is_prime(n):
    if n % 2 == 0:
        return n == 2
    return n > 1 and all(n % d for d in range(3, isqrt(n) + 1, 2))


count = 0
k = 1
while True:
    p = 3 * k * (k + 1) + 1  # (k+1)^3 - k^3
    if p >= 1_000_000:
        break
    if is_prime(p):
        count += 1
    k += 1
print(count)
