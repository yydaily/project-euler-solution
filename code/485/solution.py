import numpy as np
from numba import njit


@njit
def solve(u, k):
    block = 1 << 16
    rem = np.empty(block, dtype=np.int32)
    count = np.empty(block, dtype=np.int32)
    prime = np.ones(int(u**0.5)+1, dtype=np.bool_)
    for p in range(2, len(prime)):
        if prime[p]:
            for j in range(p*p, len(prime), p):
                prime[j] = False

    # Circular deque of candidates, with strictly decreasing divisor counts.
    capacity = min(k, 2*(len(prime)-1))
    index = np.empty(capacity, dtype=np.int32)
    value = np.empty(capacity, dtype=np.int32)
    head = size = total = baseline = 0
    for lo in range(1, u+1, block):
        length = min(block, u-lo+1)
        for i in range(length):
            rem[i], count[i] = lo+i, 1
        for p in range(2, len(prime)):
            if p*p >= lo+length:
                break
            if prime[p]:
                for i in range((-lo) % p, length, p):
                    e = 1
                    while rem[i] % p == 0:
                        rem[i] //= p
                        e += 1
                    count[i] *= e
        for i in range(length):
            v = count[i]*(2 if rem[i] > 1 else 1)
            # Every window contains a multiple of each number from 1 to k.
            if lo+i <= k:
                baseline = max(baseline, v)
            if size and index[head] <= lo+i-k:
                head = (head+1) % capacity
                size -= 1
            if v > baseline:
                while size and value[(head+size-1) % capacity] <= v:
                    size -= 1
                tail = (head+size) % capacity
                index[tail], value[tail] = lo+i, v
                size += 1
            if lo+i >= k:
                total += value[head] if size else baseline
    return total


if __name__ == "__main__":
    print(solve(10**8, 10**5))
