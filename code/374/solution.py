MOD = 982451653


def solve(n):
    # Block k starts at 2 + ... + (k+1). fact = (k+1)!.
    total = 1
    k, start, fact, omitted = 1, 2, 2, 1
    while start + k + 1 <= n:
        omitted = ((k+2)*omitted + fact) % MOD
        special = fact * ((MOD+1)//2) % MOD * (k+3)
        total = (total + k*(omitted + special)) % MOD
        fact = fact * (k+2) % MOD
        start += k + 2
        k += 1

    if start <= n:
        # Sum products omitting one j in [cut, k+2] without any division.
        cut = k + 2 - (n - start)
        product, partial = 1, 0
        for j in range(2, k+3):
            partial = (partial*j + (product if j >= cut else 0)) % MOD
            product = product*j % MOD
        total = (total + k*partial) % MOD
    return total


if __name__ == "__main__":
    print(solve(10**14))
