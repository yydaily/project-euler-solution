from math import isqrt


def is_prime(n):
    if n < 2 or n % 2 == 0:
        return n == 2
    return all(n % d for d in range(3, isqrt(n) + 1, 2))


def sum_extensions(prefix):
    total = 0
    # Every prefix is prime, so removing digits from the right always works.
    for digit in (1, 3, 7, 9):
        n = prefix * 10 + digit
        if not is_prime(n):
            continue
        digits = str(n)
        if all(is_prime(int(digits[i:])) for i in range(1, len(digits))):
            total += n
        # A failed left truncation can still lead to a solution, e.g. 31 -> 313.
        total += sum_extensions(n)
    return total


print(sum(sum_extensions(p) for p in (2, 3, 5, 7)))
