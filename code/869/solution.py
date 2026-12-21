from math import isqrt
import numpy as np


def solve(n):
    size = (n+1)//2
    prime = np.ones(size, dtype=np.bool_)
    prime[0] = False
    for p in range(3, isqrt(n)+1, 2):
        if prime[p//2]:
            prime[p*p//2::p] = False

    freq = prime.astype(np.int32)
    half = 1 << max(0, (size-1).bit_length()-1)
    score = 1  # The final bit of 2 is certain.
    while half:
        ones = freq[half:2*half]
        zeros = freq[:half]-prime[:half]
        np.maximum(zeros[:len(ones)], ones, out=zeros[:len(ones)])
        score += int(zeros.sum())
        freq[:len(ones)] += ones
        half //= 2
    odd = int(freq[0])
    return f"{(score+odd)/(odd+1):.8f}"


if __name__ == "__main__":
    print(solve(100000000))
