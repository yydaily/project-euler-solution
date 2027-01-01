import numpy as np
from numba import njit


@njit
def layer(w, height, pairs):
    bound = pairs.shape[1] - 1
    start = np.empty(w//2+1, dtype=np.int32)
    for i in range(1, w//2+1):
        t = bound
        while t > 1 and pairs[i, t] == pairs[i, t-1]:
            t -= 1
        start[i] = t

    g = np.zeros(bound+1, dtype=np.int32)
    seen = np.zeros(w*bound+1, dtype=np.int32)
    subtotal = wins = fixed_wins = 0
    for h in range(2, bound+1):
        wins = 0
        for i in range(1, w//2+1):
            mult = 1 if 2*i == w else 2
            t = start[i]
            if h >= 2*t:
                seen[0] = bound
                fixed_wins += mult
                continue
            if h > t:
                x = pairs[i, h-t] ^ pairs[i, t]
                if x < len(seen):
                    seen[x] = bound
                if x == 0:
                    fixed_wins += 2*mult
            for j in range(max(1, h-t+1), h//2+1):
                x = pairs[i, j] ^ pairs[i, h-j]
                if x < len(seen):
                    seen[x] = max(seen[x], h)
                if x == 0:
                    wins += mult * (1 if 2*j == h else 2)
        wins += fixed_wins
        while seen[g[h]] >= h:
            g[h] += 1
        subtotal += wins
    rest = height - bound
    subtotal += rest*wins + (w-1)*rest*(rest+1)//2
    while bound > 1 and g[bound] == g[bound-1]:
        bound -= 1
    return g[:bound+1], subtotal


def solve(width, height):
    grundy = [None, np.zeros(2, dtype=np.int32)]
    total, stable = 0, 1
    for w in range(2, width+1):
        bound = min(height, 2*stable)
        pairs = np.zeros((w//2+1, bound+1), dtype=np.int32)
        for i in range(1, w//2+1):
            for a in (grundy[i], grundy[w-i]):
                pairs[i, :len(a)] ^= a
                pairs[i, len(a):] ^= a[-1]
        g, subtotal = layer(w, height, pairs)
        grundy.append(g)
        stable = max(stable, len(g)-1)
        total += subtotal
    return total


if __name__ == "__main__":
    print(solve(123, 1234567))
