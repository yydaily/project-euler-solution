def first_divisible(modulus):
    partitions = [1]  # p(0) = 1
    offsets = []
    k = 1
    while True:
        n = len(partitions)
        # Store each pair when its smaller offset is first needed.
        if k * (3 * k - 1) // 2 == n:
            offsets.append((n, n + k, 1 if k % 2 else -1))
            k += 1

        total = 0
        for first, second, sign in offsets:
            pair = partitions[n - first]
            if second <= n:
                pair += partitions[n - second]
            total += sign * pair
        residue = total % modulus
        if residue == 0:
            return n
        partitions.append(residue)


if __name__ == "__main__":
    print(first_divisible(1_000_000))
