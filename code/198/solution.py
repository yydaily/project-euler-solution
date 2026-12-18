def count(limit):
    # Adjacent fractions with denominators b,d have midpoint denominator 2*b*d.
    bound = limit // 2

    def subtree(b, d):
        # b < d. Count the entire chain (b, d + k*b) in one step.
        total = (bound // b - d) // b + 1
        while d * (b + d) <= bound:
            total += subtree(d, b + d)
            d += b
        return total

    # Pairs (0/1, 1/d) give 1/(2*d), which must be strictly below 1/100.
    total = max(0, bound - 50)
    k = 100
    while k * (k + 1) <= bound:
        total += subtree(k, k + 1)
        k += 1
    return total


if __name__ == "__main__":
    print(count(10**8))
