from math import isqrt
import numpy as np


def solve(n):
    size = (n+1)//2
    prime = np.ones(size, dtype=np.uint8)
    prime[0] = False
    for p in range(3, isqrt(n)+1, 2):
        if prime[p//2]:
            prime[p*p//2::p] = False

    # Store 2*frequency - original prime flag, initially the flag itself.
    freq = prime
    half = 1 << max(0, (size-1).bit_length()-1)
    score = 1  # The final bit of 2 is certain.
    level = 0
    while half:
        if level == 5:
            freq = freq[:2*half].astype(np.int32)
        for start in range(0, half, 1 << 18):
            end = min(half, start+(1 << 18))
            left = freq[start:end]
            ones = (freq[start+half:end+half]+1) >> 1
            zeros = left >> 1
            np.maximum(zeros[:len(ones)], ones, out=zeros[:len(ones)])
            score += int(zeros.sum())
            left[:len(ones)] += 2*ones
        level += 1
        half //= 2
    odd = int(freq[0])//2
    return f"{(score+odd)/(odd+1):.8f}"


if __name__ == "__main__":
    print(solve(100000000))
