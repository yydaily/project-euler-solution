import numpy as np
from numba import njit


@njit
def search(d, slots, power, total, digits, code, limit, units=0):
    # The selected digits are all at least d+1.
    if total + slots*power[d] + 1 < (d+1)*units:
        return 0
    if d == 1:
        delta = (total - digits) % 9
        if delta != 1 and delta != 8:
            return 0
        candidate = total + (1 if delta == 8 else -1)
        answer = 0
        for ones in range(slots + 1):
            n = candidate + ones
            if n >= limit:
                break
            value, mask = n, 0
            while value:
                digit = value % 10
                if digit:
                    mask += 1 << (5*digit)
                value //= 10
            if mask == code + 32*ones:
                answer += n
        return answer

    answer = 0
    for used in range(slots + 1):
        if total > limit:
            break
        answer += search(d-1, slots-used, power, total, digits, code, limit, units)
        units = 10*units+1
        total += power[d]
        digits += d
        code += 1 << (5*d)
    return answer


@njit
def solve(width):
    limit = 10**width
    power = np.ones(10, dtype=np.int64)
    answer = 0
    while True:
        for d in range(2, 10):
            power[d] = min(limit + 1, power[d] * d * d)
        if power[2] > limit:
            return answer
        answer += search(9, width, power, 0, 0, 0, limit)


if __name__ == "__main__":
    print(solve(16))
