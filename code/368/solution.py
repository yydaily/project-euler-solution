from math import comb, fsum


def solve(order=10, rounds=20):
    # State d ends in one d, state 10+d ends in two copies.
    moments = [[110.0 if s < 10 else 100.0] for s in range(20)]
    for k in range(1, order + 1):
        scale = 10**(-k-1)
        base = []
        for s in range(20):
            terms = []
            for d in range(10):
                if s == 10 + d:
                    continue
                nxt = 10 + d if s == d else d
                terms.extend(comb(k, j) * d**(k-j) * moments[nxt][j]
                             for j in range(k))
            base.append(fsum(terms) * scale)
        # Only the degree-k term is unknown. The contraction factor is <= 0.1.
        values = [0.0] * 20
        for _ in range(rounds):
            total = fsum(values[:10])
            values = [base[s] + scale * (total - values[s % 10]
                      + (values[10+s] if s < 10 else 0)) for s in range(20)]
        for s in range(20):
            moments[s].append(values[s])

    terms = [1/n for n in range(1, 100)]
    for n in range(100, 1000):
        if n % 111 == 0:
            continue
        state = n % 10 + (10 if n % 10 == n//10 % 10 else 0)
        value = 0
        for moment in reversed(moments[state]):
            value = (moment - value) / n
        terms.append(value)
    return fsum(terms)


if __name__ == "__main__":
    print(f"{solve():.10f}")
