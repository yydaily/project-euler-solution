from math import isqrt


def solve(limit):
    composite = bytearray(limit+1)
    for p in range(2, isqrt(limit)+1):
        if not composite[p]:
            composite[p*p::p] = bytes([1])*((limit-p*p)//p+1)
    scale = 10**30
    weight = scale
    total = 0
    for p in range(2, limit+1):
        if not composite[p]:
            total += weight // (p*(p-1)**2)
            weight = weight*(p-1)//p

    # Bound the neglected tail and all fixed-point truncations.
    unit = scale // 10**12
    high = total + 2*limit + (weight+limit)//(2*(limit-1)**2) + 1
    rounded = (total+unit//2)//unit
    assert rounded == (high+unit//2)//unit
    return rounded


if __name__ == "__main__":
    print(f"0.{solve(2_000_000):012d}")
