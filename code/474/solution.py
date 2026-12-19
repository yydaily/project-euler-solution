import numpy as np

MOD = 10**16+61


def solve(n, digits):
    # The requested suffixes are not divisible by five.
    twos = min(len(str(digits)), (digits & -digits).bit_length()-1)
    factor = 1 << twos
    m = 10**len(str(digits))//factor
    units = np.arange(1, m, 1 if m%2 else 2, dtype=np.int32)
    units = units[units % 5 != 0]
    dp = np.zeros(m, dtype=np.int64)
    dp[digits//factor] = 1
    prime = np.ones(n+1, dtype=bool)
    for p in range(2, n+1):
        if not prime[p]:
            continue
        if p*p <= n:
            prime[p*p::p] = False
        if p == 5:
            continue
        terms, q = 1, n
        while q:
            q //= p
            terms += q

        if p == 2:
            terms -= twos
            if terms <= 0:
                return 0
            if m % 2 == 0:
                continue

        # Double the exponent range, appending one more term for a set bit.
        shift = p % m
        row = dp
        for bit in bin(terms)[3:]:
            result = np.zeros_like(dp)
            values = row[units]+row[units*shift % m]
            shift = shift*shift % m
            if bit == "1":
                values += dp[units*shift % m]
                shift = shift*(p % m) % m
            result[units] = values % MOD
            row = result
        dp = row
    return int(dp[1])


if __name__ == "__main__":
    print(solve(10**6, 65432))
