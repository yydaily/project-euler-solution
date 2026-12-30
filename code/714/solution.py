import numpy as np
from numba import njit

HALF = 11


@njit
def search(limit):
    mask = np.zeros(1 << HALF, dtype=np.int64)
    for i in range(1, len(mask)):
        mask[i] = 10 * mask[i // 2] + i % 2
    seen = np.zeros(limit, dtype=np.int64)
    tail = np.zeros(limit, dtype=np.int64)
    result = np.zeros((limit + 1, 3), dtype=np.int64)
    min_length = np.ones(limit+1, dtype=np.int32)
    digits, scale = 1, 10
    stamp = 0
    for n in range(1, limit + 1):
        if n == scale:
            digits += 1
            scale *= 10
        if result[n, 1]:
            continue
        for length in range(max(digits, min_length[n]), 2 * HALF + 1):
            k = length // 2
            h = length - k
            width = 10**k
            shift = width % n
            best, last = 10**h, 0
            for a in range(9):
                if a*mask[(1 << h)-1] > best:
                    break
                for b in range(a + 1, 10):
                    if n % 2 == 0 and a % 2 and b % 2:
                        continue
                    if n % 5 == 0 and a % 5 and b % 5:
                        continue
                    if n % 10 == 0 and a:
                        continue
                    stamp += 1
                    for j in range((1 << k) - 1, -1, -1):
                        y = a * mask[(1 << k) - 1] + (b - a) * mask[j]
                        r = y % n
                        seen[r], tail[r] = stamp, y
                    for i in range(0 if a else 1 << (h - 1), 1 << h):
                        x = a * mask[(1 << h) - 1] + (b - a) * mask[i]
                        if x > best:
                            break
                        r = (-x * shift) % n
                        if seen[r] == stamp:
                            if x < best or tail[r] < last:
                                best, last = x, tail[r]
                            break
            if best < 10**h:
                result[n, 0], result[n, 1], result[n, 2] = best, width, last
                # Multiples of n cannot have a smaller duodigit multiple.
                for m in range(2*n, limit+1, n):
                    min_length[m] = max(min_length[m], length)
                    if (best*(width % m)+last) % m == 0:
                        result[m, 0], result[m, 1], result[m, 2] = best, width, last
                break
        else:
            raise ValueError("Increase HALF")
    return result


def solve(limit):
    return sum(int(x) * int(w) + int(y) for x, w, y in search(limit))


if __name__ == "__main__":
    digits = str(solve(50_000))
    rounded = str(int(digits[:13]) + (digits[13] >= "5"))
    print(f"{rounded[0]}.{rounded[1:]}e{len(digits) - 1}")
