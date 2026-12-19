from math import isqrt

import numpy as np


def triangle_counts(n):
    # tau(2^e * u) = (e+1)*tau(u), u odd. Count odd divisors in pairs.
    odd = np.full((n+2)//2, 2, dtype=np.uint16)
    odd[0] = 1
    for d in range(3, isqrt(n+1)+1, 2):
        odd[d*d//2::d] += 2
        odd[d*d//2] -= 1
    m = (n+1)//2
    tau = np.empty(m+1, dtype=np.uint16)
    step = 1
    for e in range(m.bit_length()):
        part = tau[step::2*step]
        part[:] = (e+1)*odd[:len(part)]
        step *= 2
    values = np.empty(n, dtype=np.uint16)
    values[::2] = tau[1:] * odd[:m]
    values[1::2] = tau[1:n//2+1] * odd[1:n//2+1]
    return values


def triples(values, batch=250000):
    # Counts outside each batch come from two cumulative histograms.
    freq = np.bincount(values)
    ranks = np.cumsum(freq > 0, dtype=np.int32) - 1
    after = freq[freq > 0].astype(np.int32)
    before = np.zeros_like(after)
    answer = 0
    for start in range(0, len(values), batch):
        a = ranks[values[start:start+batch]]
        size = len(a)
        counts = np.bincount(a, minlength=len(after)).astype(np.int32)
        after -= counts
        left = start - before.cumsum(dtype=np.int32)[a]
        right = (after.cumsum(dtype=np.int32) - after)[a]
        before += counts

        # Stably split each common-prefix group by the next bit.
        index = np.arange(size, dtype=np.int32)
        order = index
        for bit in range((len(after)-1).bit_length()-1, -1, -1):
            key = a >> bit
            ones = key & 1
            prefix = ones.cumsum(dtype=np.int32) - ones
            hist = np.bincount(key, minlength=2*((int(key.max())//2)+1))
            offsets = np.empty(len(hist), dtype=np.int32)
            offsets[::2] = hist[1::2].cumsum() - hist[1::2]
            offsets[1::2] = hist[::2].cumsum()
            dest = np.where(ones, prefix, index-prefix) + offsets[key]
            # Moving left crosses larger predecessors; moving right crosses smaller successors.
            delta = dest - index
            left[order] += np.maximum(-delta, 0)
            right[order] += np.maximum(delta, 0)
            if bit:
                new_order = np.empty_like(order)
                new_order[dest] = order
                order = new_order
                a = ranks[values[start:start+batch][order]]
        # Keep each dot product below the signed 64-bit limit.
        for i in range(0, size, 4096):
            answer += int(left[i:i+4096].astype(np.int64) @ right[i:i+4096])
    return answer


if __name__ == "__main__":
    print(f"{triples(triangle_counts(60_000_000)) % 10**18:018d}")
