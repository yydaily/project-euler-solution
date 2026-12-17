def maximum_sum(size):
    history = [0] * 55
    column = [0] * size
    diagonal = [0] * (2 * size - 1)
    anti = [0] * (2 * size - 1)
    best = -500_000
    for r in range(size):
        horizontal = 0
        for c in range(size):
            k = r * size + c + 1
            slot = (k - 1) % 55
            if k <= 55:
                value = (100003 - 200003 * k + 300007 * k**3) % 1_000_000 - 500_000
            else:
                # The slot holds s[k-55], 31 slots ahead is s[k-24].
                value = (history[slot] + history[(slot + 31) % 55]) % 1_000_000 - 500_000
            history[slot] = value

            d, a = c - r + size - 1, c + r
            horizontal = max(0, horizontal) + value
            column[c] = max(0, column[c]) + value
            diagonal[d] = max(0, diagonal[d]) + value
            anti[a] = max(0, anti[a]) + value
            best = max(best, horizontal, column[c], diagonal[d], anti[a])
    return best


print(maximum_sum(2000))
