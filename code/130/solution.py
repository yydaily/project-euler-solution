from math import isqrt


def is_odd_composite(n):
    return any(n % d == 0 for d in range(3, isqrt(n) + 1, 2))


total = count = 0
n = 3
while count < 25:
    if n % 3 != 0 and n % 5 != 0 and is_odd_composite(n):
        # A(n) divides n-1 exactly when 10^(n-1) is 1 modulo 9n.
        if pow(10, n - 1, 9 * n) == 1:
            total += n
            count += 1
    n += 2

print(total)
