def count_paths(reflections):
    side_sum = (reflections + 3) // 2
    if side_sum % 3 == 0:
        return 0  # Equal residues would make both coordinates multiples of 3.
    remaining = side_sum
    factors = []
    p = 2
    while p * p <= remaining:
        if remaining % p == 0:
            factors.append(p)
            while remaining % p == 0:
                remaining //= p
        p += 1
    if remaining > 1:
        factors.append(remaining)

    def count(i, m):
        if i == len(factors):
            # Here 3 does not divide side_sum. Count 0 < x < m with x = -m mod 3.
            return (m + 1) // 3
        return count(i + 1, m) - count(i + 1, m // factors[i])

    return count(0, side_sum)


if __name__ == "__main__":
    print(count_paths(12017639147))
