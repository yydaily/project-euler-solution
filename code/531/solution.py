from math import gcd


def main():
    limit = 1005000
    phi = list(range(limit))
    for p in range(2, limit):
        if phi[p] == p:
            for j in range(p, limit, p):
                phi[j] -= phi[j] // p
    total = 0
    for n in range(1000000, limit):
        for m in range(n + 1, limit):
            common = gcd(n, m)
            difference = phi[m] - phi[n]
            if difference % common == 0:
                period = m // common
                inverse = pow(n // common, -1, period)
                k = (difference // common) * inverse % period
                total += phi[n] + n * k
    print(total)


if __name__ == "__main__":
    main()
