from math import comb

MOD = 1000062031


def solve(t, r):
    # The binomial coefficients occupy disjoint blocks for t >= r.
    ans = factor = 1
    previous = r*t+1
    for j in range(r, -1, -1):
        block = comb(r, j)
        for k in range(block.bit_length()-1, -1, -1):
            if not (block >> k) & 1:
                continue
            pos = j*t+k
            ans = ans*pow(factor, previous-pos-1, MOD) % MOD
            factor = (3+5*factor) % MOD
            previous = pos
    return ans


if __name__ == "__main__":
    print(solve(100000000000031, 62))
