from math import exp


def empty_fraction(n):
    # The combined tail and endpoint correction are below 1e-20 for n >= 32.
    if n >= 32:
        return (1+exp(-2))/2
    term = total = 1.0
    for k in range(1, n-2):
        term *= -2/k
        total += term
    return (1+total)/2-term/n


if __name__ == "__main__":
    print(f"{empty_fraction(10**18):.14f}")
