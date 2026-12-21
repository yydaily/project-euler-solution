from math import exp, fsum, log


def log_mean(n):
    if n == 0:
        return log(192) / 4
    t = 1 << n.bit_length()
    b, q = 1 << n, 1 << (t - n)
    product = q * (q - 1)**3 * (b - 1)**3
    if q == 2:
        return log(product * 2 * (b - 1)) / 10
    return log(product // (q - 1) * (b - 1) * (q - 2)) / 12


def solve():
    return exp(fsum(log_mean(n) for n in range(51)) / 51)


if __name__ == "__main__":
    print(f"{solve():.6f}")
