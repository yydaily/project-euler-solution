def longest_chain(limit):
    # Add divisors containing p, reusing smaller multiples of p already updated.
    sigma = [1] * (limit + 1)
    for p in range(2, limit + 1):
        if sigma[p] == 1:
            for m in range(1, limit // p + 1):
                sigma[p * m] += p * sigma[m]

    # Positive = divisor sum, negative = negated 1-based position, zero = finished.
    best_length = best_member = 0
    for start in range(1, limit + 1):
        if sigma[start] == 0:
            continue
        path = []
        value = start
        while 0 < value <= limit and sigma[value] > 0:
            path.append(value)
            successor = sigma[value] - value
            sigma[value] = -len(path)
            value = successor

        if 0 < value <= limit and sigma[value] < 0:
            cycle = path[-sigma[value] - 1:]
            length, member = len(cycle), min(cycle)
            if length > best_length or (length == best_length and member < best_member):
                best_length, best_member = length, member
        for node in path:
            sigma[node] = 0
    return best_member


if __name__ == "__main__":
    print(longest_chain(1_000_000))
