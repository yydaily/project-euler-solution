from math import isqrt


def losing(limit):
    squares = [i*i for i in range(1, isqrt(limit) + 1)]
    grundy = [0] * (limit + 1)
    seen = [0] * (len(squares) + 1)
    freq = [0] * len(seen)
    freq[0] = 1
    for n in range(1, limit + 1):
        for square in squares:
            if square > n:
                break
            seen[grundy[n - square]] = n
        value = 0
        while seen[value] == n:
            value += 1
        grundy[n] = value
        freq[value] += 1

    # Burnside's lemma for the six permutations of three heaps.
    ordered = sum(a * b * freq[x ^ y] for x, a in enumerate(freq) if a
                  for y, b in enumerate(freq) if b and x ^ y < len(freq))
    return (ordered + (3 * (limit + 1) + 2) * freq[0]) // 6


if __name__ == "__main__":
    print(losing(100000))
