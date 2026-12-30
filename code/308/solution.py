from math import isqrt


def iterations(target):
    limit = 128
    while True:
        spf = list(range(limit + 1))
        for p in range(2, isqrt(limit) + 1):
            if spf[p] == p:
                for i in range(p*p, limit + 1, p):
                    if spf[i] == i:
                        spf[i] = p
        if sum(spf[i] == i for i in range(2, limit + 1)) >= target:
            break
        limit *= 2

    tau = [0] * (limit + 1)
    tau[1] = divisor_sum = 1
    total = 0
    for n in range(2, limit + 1):
        p = spf[n]
        last = n // p
        # Sum of floor(n/d) for d=1..n equals the prefix sum of divisor counts.
        m, choices = last, 2
        while m % p == 0:
            m //= p
            choices += 1
        tau[n] = choices * tau[m]
        divisor_sum += tau[n]
        # Setup, failed divisors, successful divisor, leftover factors of 7.
        total += 3*n - 1 + (n - 1 - last) * (6*n + 2) + 4*n + 2 + last - 1
        if last == 1:
            total += 2 * (divisor_sum - 1)
            target -= 1
            if not target:
                return total
        else:
            # Count the layers of floor(n/d), whose maximum is p.
            total += 2 * (p - 1 + sum(n // j for j in range(2, p + 1)))


if __name__ == "__main__":
    print(iterations(10001))
