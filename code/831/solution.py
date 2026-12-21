from math import comb


def scaled(m):
    # Weights from [x^5] (1+x)^5 (3x+5x^2+5x^3+3x^4+x^5)^j.
    weights = (1, 131, 733, 1305, 945, 243)
    return sum(w*comb(m, j) for j, w in enumerate(weights))


def solve(m):
    value = scaled(m)
    digits = []
    while value:
        value, d = divmod(value, 7)
        digits.append(str(d))
    return ''.join(reversed(digits))[:10]


if __name__ == "__main__":
    print(solve(142857))
