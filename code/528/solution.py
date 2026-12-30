from math import comb

MOD = 10**9 + 7


def count(n, k, b):
    caps, power = [], b
    while len(caps) < k and power < n:
        caps.append(power+1)
        power *= b

    # Each effective bound removes one degree from the target.
    r = k-len(caps)
    top = n+k-sum(caps)
    if top >= r:
        coeff = [comb(top, j) % MOD for j in range(r+1)]
        for cap in caps:
            row = [comb(cap, j+1) % MOD for j in range(r+1)]
            for j in range(r, -1, -1):
                coeff[j] = sum(coeff[j-h]*row[h] for h in range(j+1)) % MOD
        return coeff[r]

    terms = [(n, 1)]
    for cap in caps:
        terms += [(x-cap, -sign) for x, sign in terms if x >= cap]
    return sum(sign*comb(x+k, k) for x, sign in terms) % MOD


if __name__ == "__main__":
    print(sum(count(10**k, k, k) for k in range(10, 16)) % MOD)
