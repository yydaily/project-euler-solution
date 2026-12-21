from math import isqrt, prod

MOD = 1234567891


def factors(v):
    out = []
    p = 2
    while v > 1:
        if p*p > v:
            p = v
        if v % p:
            p += 1
        else:
            out.append(p)
            v //= p
    return out


def solve(n, rounds):
    piles = [(0, factors(x)) for x in range(2, n+1)]
    total = sum(len(row) for _, row in piles)
    cap = isqrt(2*total)+1
    for t in range(1, rounds+1):
        row = sorted(v[a] for a, v in piles)
        piles = [(a+1, v) for a, v in piles if a+1 < len(v)]
        piles.append((0, row))
        if t == rounds:
            return sum(prod(v[a:]) for a, v in piles) % MOD
        if t < n or t % 2048 or any(len(v) > cap for a, v in piles):
            continue

        # Position k in a new row is extracted k rounds later.
        slots = [[n+1]*k for k in range(1, cap+1)]
        for age, v in piles:
            for k in range(age+1, len(v)+1):
                slots[k-1][age] = v[k-1]
        if any(max(x) > min(y) for x, y in zip(slots, slots[1:])):
            continue
        answer = 0
        for age in range(cap):
            value = 1
            for k in range(age+1, cap+1):
                p = slots[k-1][(t+age-rounds) % k]
                if p > n:
                    break
                value = value*p % MOD
            if slots[age][(t+age-rounds) % (age+1)] <= n:
                answer += value
        return answer % MOD
    return sum(range(2, n+1)) % MOD


if __name__ == "__main__":
    print(solve(10000, 10000000000000000))
