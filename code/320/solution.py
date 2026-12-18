POWER = 1234567890
MOD = 10**18


def inverse(p, target):
    # A block of p^j contributes weight = 1 + p + ... + p^(j-1).
    weight = 1
    while weight * p + 1 <= target:
        weight = weight * p + 1
    result = 0
    while target:
        blocks, target = divmod(target, weight)
        result += blocks * (weight * (p - 1) + 1)
        weight //= p
    return result


def solve(limit):
    divisor = [0] * (limit + 1)
    for p in range(2, limit + 1):
        if divisor[p] == 0:
            for j in range(p, limit + 1, p):
                divisor[j] = p

    need = [0] * (limit + 1)
    best = total = 0
    for i in range(2, limit + 1):
        x = i
        while x > 1:
            p = divisor[x]
            while x % p == 0:
                need[p] += POWER
                x //= p
            # The base-p digit sum of best is at most 64*(p-1).
            if (need[p] + 64) * (p - 1) > best:
                best = max(best, inverse(p, need[p]))
        if i >= 10:
            total = (total + best) % MOD
    return total


if __name__ == "__main__":
    print(solve(1000000))
