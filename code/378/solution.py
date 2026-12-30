from math import isqrt

import numpy as np


def triangle_counts(n):
    # tau(2^e * u) = (e+1)*tau(u), u odd. Count odd divisors in pairs.
    odd = np.full((n+2)//2, 2, dtype=np.uint16)
    odd[0] = 1
    for d in range(3, isqrt(n+1)+1, 2):
        odd[d*d//2::d] += 2
        odd[d*d//2] -= 1
    # Keep tau(k) in the odd-position output slots until both products use it.
    values = np.empty(n, dtype=np.uint16)
    step, e = 1, 0
    while step <= (n + 1) // 2:
        part = values[2 * step - 2::4 * step]
        np.multiply(odd[:len(part)], e + 1, out=part)
        step *= 2
        e += 1
    for start in range(0, n, 500000):
        block = values[start:start+500000]
        a = start // 2
        tau, even = block[::2], block[1::2]
        even[:] = tau[:len(even)] * odd[a+1:a+1+len(even)]
        tau *= odd[a:a+len(tau)]
    return values


def triples(values, batch=250000):
    # Counts outside each batch come from two cumulative histograms.
    # Limit NumPy's temporary conversion to machine integers to one batch.
    if not len(values):
        return 0
    freq = np.zeros(int(np.max(values)) + 1, dtype=np.int64)
    for start in range(0, len(values), batch):
        freq += np.bincount(values[start:start+batch], minlength=len(freq))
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
        scratch = np.empty_like(a)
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
            left += np.maximum(-delta, 0)
            right += np.maximum(delta, 0)
            if bit:
                # Carry the two counts with their values in the stable partition.
                scratch[dest] = a
                a, scratch = scratch, a
                scratch[dest] = left
                left, scratch = scratch, left
                scratch[dest] = right
                right, scratch = scratch, right
        # Keep each dot product below the signed 64-bit limit.
        for i in range(0, size, 4096):
            answer += int(left[i:i+4096].astype(np.int64) @ right[i:i+4096])
    return answer


if __name__ == "__main__":
    print(f"{triples(triangle_counts(60_000_000)) % 10**18:018d}")
