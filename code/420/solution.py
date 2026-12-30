from math import gcd, isqrt


def count(limit):
    cap = 2*limit - 1
    largest = isqrt(cap // 5)
    bound = largest**2 // 4
    # Add one prime at a time. Ascending indices include higher powers of p.
    divisors = [1] * (bound + 1)
    for p in range(2, bound + 1):
        if divisors[p] == 1:
            for i in range(1, bound // p + 1):
                divisors[p*i] += divisors[i]

    total = 0
    for g in range(2, largest + 1):
        # Prefix by the absolute difference parameter.
        prefix = [0] * g
        weight = 0
        for t in range(g % 2, g, 2):
            weight += (2 if t else 1) * divisors[(g*g - t*t) // 4]
            prefix[t] = prefix[t+1] = weight
        radius = cap // (g*g)
        step = 2 if g % 2 else 1
        for a in range(1, isqrt(radius // 2) + 1, step):
            for b in range(a + step, isqrt(radius - a*a) + 1, step):
                if gcd(a, b) == 1:
                    total += prefix[(g*a - 1) // b]
    return total


if __name__ == "__main__":
    print(count(10**7))
