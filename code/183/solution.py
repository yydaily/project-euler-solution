from math import e, gcd, log, log1p


def contribution(n):
    k = int(n / e)
    # Compare P(k+1) / P(k) with 1 using logarithms.
    if log(n / (k + 1)) > k * log1p(1 / k):
        k += 1

    denominator = k // gcd(n, k)
    for p in (2, 5):
        while denominator % p == 0:
            denominator //= p
    return -n if denominator == 1 else n


if __name__ == "__main__":
    print(sum(contribution(n) for n in range(5, 10001)))
