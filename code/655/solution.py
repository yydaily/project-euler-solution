import numpy as np


def histogram(weights, modulus):
    # Generate the first six digits before switching to dense updates.
    residues = np.zeros(1, dtype=np.int32)
    digits = np.arange(10, dtype=np.int32)[:, None]
    for weight in weights[:6]:
        residues = ((residues + digits * weight) % modulus).ravel()
    count = np.zeros(modulus, dtype=np.int32)
    np.add.at(count, residues, 1)
    for weight in weights[6:]:
        pairs = count + np.roll(count, weight)
        five = pairs + np.roll(pairs, 2*weight) + np.roll(count, 4*weight)
        count = five + np.roll(five, 5*weight)
    return count


def divisible(length, modulus):
    weights = []
    for i in range((length + 1) // 2):
        j = length - 1 - i
        weight = pow(10, i, modulus)
        if i != j:
            weight = (weight + pow(10, j, modulus)) % modulus
        weights.append(weight)

    mid = len(weights) // 2
    left = histogram(weights[:mid], modulus)
    right = histogram([(-w) % modulus for w in weights[mid:]], modulus)
    return int(np.einsum('i,i->', left, right, dtype=np.int64))


# 需要 NumPy；两端补零覆盖较短回文，全零串在每种奇偶性中各出现一次。
print(divisible(31, 10000019) + divisible(32, 10000019) - 2)
