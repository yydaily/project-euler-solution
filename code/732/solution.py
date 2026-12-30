from math import isqrt


def solve(n):
    if n == 0:
        return 0
    trolls = []
    state = 1
    height = 0
    for _ in range(n):
        h = state % 101 + 50
        state = state * 5 % 1_000_000_007
        arm = state % 101 + 50
        state = state * 5 % 1_000_000_007
        iq = state % 101 + 50
        state = state * 5 % 1_000_000_007
        trolls.append((h + arm, h, iq))
        height += h
    slack = height - isqrt(height * height // 2) - 1
    trolls.sort()
    first = slack + trolls[0][0]
    cap = slack + trolls[-1][0]

    # A subset fitting the earliest deadline gives a feasible lower bound.
    # Use the IQ/height ratio at the largest capacity for a suffix bound.
    lower = used = weight = 0
    for reach, h, iq in sorted(trolls, key=lambda a: -a[2]/a[1]):
        if used + h <= first:
            used += h
            lower += iq
        weight += h
        if weight > cap:
            break
    a, b = iq, h
    remaining = sum(max(0, b*q-a*t) for _, t, q in trolls)

    dp = [0] * (cap + 1)
    lo = hi = 0
    for reach, h, iq in trolls:
        hi = min(hi + h, slack + reach)
        for t in range(hi, lo + h - 1, -1):
            candidate = dp[t-h] + iq
            if candidate > dp[t]:
                dp[t] = candidate

        # No continuation from t can earn more than
        # (a*(cap-t) + remaining)/b additional IQ.
        remaining -= max(0, b*iq-a*h)
        threshold = b*lower - remaining - a*cap
        while lo <= hi and b*dp[lo]-a*lo < threshold:
            lo += 1
        while lo <= hi and b*dp[hi]-a*hi < threshold:
            hi -= 1
    return max(lower, max(dp))


if __name__ == "__main__":
    print(solve(1000))
