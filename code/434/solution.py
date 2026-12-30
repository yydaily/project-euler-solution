def solve(n):
    mod = 1_000_000_033
    # Divide out factorials so the binomial sums become convolutions.
    fact = [1]
    for k in range(1, n + 1):
        fact.append(fact[-1] * k % mod)
    inv = [pow(f, -1, mod) for f in fact]

    # Up to n(n+1) products of two residues can reach any coefficient.
    bits = (n * (n + 1) * mod**2).bit_length()
    mask = (1 << bits) - 1

    def pack(row):
        value = 0
        for x in reversed(row):
            value = (value << bits) + x
        return value

    all_rows, connected = [0], [0]
    answer = 0
    for m in range(1, n + 1):
        # Each column has at least one edge, so all rows in the
        # first component force all columns to be in it as well.
        choices = (pow(2, m, mod) - 1) % mod
        row = [pow(choices, k, mod) * inv[k] * inv[m] % mod
               for k in range(n + 1)]
        all_rows.append(pack(row))
        bad = sum(connected[i] * all_rows[m-i] for i in range(1, m))
        for k in range(n + 1):
            row[k] = (m * row[k] - (bad & mask)) % mod
            bad >>= bits
            if k:
                answer += row[k] * fact[m-1] * fact[k]
        connected.append(pack(row))
    return answer % mod


if __name__ == "__main__":
    print(solve(100))
