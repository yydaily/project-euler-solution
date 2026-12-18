from math import gcd


def probability(size, calls):
    prime = [False, False] + [True] * (size - 1)
    for p in range(2, size + 1):
        if prime[p]:
            for i in range(p*p, size + 1, p):
                prime[i] = False

    weights = [0] + [1] * size
    denominator = size
    for step, call in enumerate(calls):
        if step:
            moved = [0] * (size + 1)
            for i in range(1, size + 1):
                moved[i - 1 if i > 1 else 2] += weights[i]
                moved[i + 1 if i < size else size - 1] += weights[i]
            weights = moved
            denominator *= 2
        for i in range(1, size + 1):
            if prime[i] == (call == 'P'):
                weights[i] *= 2
        denominator *= 3

    numerator = sum(weights)
    g = gcd(numerator, denominator)
    return f"{numerator // g}/{denominator // g}"


if __name__ == "__main__":
    print(probability(500, "PPPPNNPPPNPPNPN"))
