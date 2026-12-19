MOD = 1_000_267_129


def solve(digits):
    allowed = [0] * 1024
    for mask in range(1, 1024):
        size = bin(mask).count("1")
        first = size - (mask & 1)
        for _ in range(digits):
            allowed[mask] = (allowed[mask]*size + first) % MOD
    exact = allowed.copy()
    for i in range(10):
        bit = 1 << i
        for mask in range(1024):
            if mask & bit:
                exact[mask] = (exact[mask] - exact[mask ^ bit]) % MOD
    disjoint = sum(v*allowed[1023 ^ mask] for mask, v in enumerate(exact))
    total = allowed[1023]
    return (total*(total-1)-disjoint) * ((MOD+1)//2) % MOD


if __name__ == "__main__":
    print(solve(18))
