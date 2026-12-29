from collections import deque


def maximum_sum(size):
    history = deque(
        (100003 - 200003 * k + 300007 * k**3) % 1_000_000 - 500_000
        for k in range(1, 56)
    )
    column = [0] * size
    diagonal = [0] * (2 * size - 1)
    anti = [0] * (2 * size - 1)
    best = -500_000
    for r in range(size):
        horizontal = 0
        for c in range(size):
            # After removing s[k], index 30 holds s[k+31]. Append s[k+55].
            value = history.popleft()
            history.append((value + history[30]) % 1_000_000 - 500_000)

            d, a = c - r + size - 1, c + r
            horizontal += value
            vertical = column[c] + value
            down_right = diagonal[d] + value
            down_left = anti[a] + value
            best = max(best, horizontal, vertical, down_right, down_left)

            # Keep only the contribution to the next cell, after scoring this one.
            horizontal = horizontal if horizontal > 0 else 0
            column[c] = vertical if vertical > 0 else 0
            diagonal[d] = down_right if down_right > 0 else 0
            anti[a] = down_left if down_left > 0 else 0
    return best


print(maximum_sum(2000))
