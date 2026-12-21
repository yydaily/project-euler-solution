from decimal import Decimal

def four_sum(n):
    mu = [2]*(n+1)
    mu[1] = 1
    for p in range(2, n+1):
        if mu[p] == 2:
            for j in range(p, n+1, p):
                mu[j] = -1 if mu[j] == 2 else -mu[j]
            for j in range(p*p, n+1, p*p):
                mu[j] = 0

    total = 0
    for d in range(1, n+1):
        if mu[d] == 0:
            continue
        q = n//d
        counts, sums = [], []
        for t in (1, 2, 5, 10):
            r = q//t
            counts.append(r)
            sums.append(d*t*r*(r+1)//2)
        for i, sign in enumerate((1, -1, -1, 1)):
            if (i & 1 and d % 2 == 0) or (i & 2 and d % 5 == 0):
                continue
            c, s = counts[0] - (d == 1), sums[0] - (d == 1)
            if i & 1:
                c -= counts[1]
                s -= sums[1]
            if i & 2:
                c -= counts[2]
                s -= sums[2]
            if i == 3:
                c += counts[3]
                s += sums[3]
            if i == 0:
                total += mu[d]*(8*s*s - 12*s*c)
            total += mu[d]*sign*(4*c*c + 6*s*c - 6*s*s)
    return total


if __name__ == "__main__":
    print(f"{Decimal(four_sum(10**6))/4:.9e}".replace("e+", "e"))
