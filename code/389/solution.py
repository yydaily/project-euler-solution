from fractions import Fraction


def variance(sides):
    mean, var = 1, 0
    for d in sides:
        # Condition on the previous sum, which is the new number of dice.
        face = Fraction(d+1, 2)
        var = mean * Fraction(d*d-1, 12) + var * face**2
        mean *= face
    return var


if __name__ == "__main__":
    print(f"{float(variance([4, 6, 8, 12, 20])):.4f}")
