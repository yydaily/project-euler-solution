def first_divisible(modulus):
    partitions = [1]  # p(0) = 1
    positive, negative = [], []
    k, first, second = 1, 1, 2
    while True:
        n = len(partitions)
        if n == first or n == second:
            # A negative index -d refers to p(n-d) as the list grows.
            offsets = positive if k % 2 else negative
            offsets.append(-n)
            if n == second:
                k += 1
                first = k * (3 * k - 1) // 2
                second = first + k

        get = partitions.__getitem__
        total = sum(map(get, positive)) - sum(map(get, negative))
        residue = total % modulus
        if residue == 0:
            return n
        partitions.append(residue)


if __name__ == "__main__":
    print(first_divisible(1_000_000))
