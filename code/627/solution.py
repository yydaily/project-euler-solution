from math import comb

MOD = 10**9 + 7


def samples():
    core = [x for x in range(1, 31)
            if all(x % p for p in (11, 13, 17, 19, 23, 29))]
    products = {1}
    values = [0]*11
    for i in range(11):
        full = len(products)
        odd = sum(x % 2 for x in products)
        for j in range(11-i):
            for k in range(11-i-j):
                values[i+j+k] += (full+j*odd)*(j+1)*comb(k+3, 3)
        if i < 10:
            products = {x*y for x in products for y in core}
    return values


def solve(n):
    row = samples()
    total = 0
    for k in range(11):
        total += row[0]*comb(n, k)
        row = [b-a for a, b in zip(row, row[1:])]
    return total % MOD


if __name__ == "__main__":
    print(solve(10001))
