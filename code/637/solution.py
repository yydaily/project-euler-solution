import numpy as np
from numba import njit


@njit
def search(x, offset, base, steps):
    best = steps[x+offset] + 1
    power = base
    while power <= x and best > 2:
        best = min(best, search(x//power, offset+x%power, base, steps))
        power *= base
    return best


@njit
def distances(n, base):
    accept = digit_sum = 0
    steps = np.zeros(n+1, np.int8)
    masks = np.zeros(n//base+1, np.int64)
    for x in range(1, n+1):
        digit_sum += 1
        bits = 0
        power = base
        while power <= x:
            tail = x%power
            if tail >= 63:
                break
            # Each trailing zero of x corresponds to one carry from x-1.
            if tail == 0:
                digit_sum -= base-1
            bits |= masks[x//power] << tail
            power *= base
        if x <= n//base:
            masks[x] = bits | ((1 << x) if x < 63 else 0)

        if x < 63 and digit_sum < base:
            accept |= 1 << x
        if x < base:
            continue
        if digit_sum < base:
            steps[x] = 1
        elif bits & accept:
            steps[x] = 2
        else:
            best = steps[digit_sum]+1
            power = base
            while power <= x and best > 2:
                best = min(best, search(x//power, x%power, base, steps))
                power *= base
            steps[x] = best
    return steps


@njit
def solve(n):
    a, b = distances(n, 10), distances(n, 3)
    total = 0
    for i in range(1, n+1):
        if a[i] == b[i]:
            total += i
    return total


if __name__ == "__main__":
    print(solve(10**7))
