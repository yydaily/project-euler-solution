from math import isqrt


def six_points(d):
    return d**3 + 5*d + 6


def triangle(n):
    return n * (n + 1) // 2


def solve(n):
    t = triangle(n)
    # Zero roots, then remove the two forbidden same-sign pairs (1, n).
    total = 6 + 2 * (t*t + 5*t + 6*n) - 2 * six_points(n - 1)
    for i in range(1, isqrt(n) + 1):
        end = n // i
        a, b = triangle(end), triangle(i - 1)
        total += 4 * (a*a - b*b) + (12*i*i + 20) * (a - b)
        total += 24 * (end - i + 1) - six_points(2*i)
    return total // 6 % 10**8


if __name__ == "__main__":
    print(solve(10**12))
