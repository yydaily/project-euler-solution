from math import pi


def density(limit, k):
    composite = bytearray(limit+1)
    d = [6/(pi*pi)] + [0.0]*k
    for p in range(2, limit+1):
        if composite[p]:
            continue
        if p*p <= limit:
            composite[p*p::p] = bytes([1])*((limit-p*p)//p+1)
        w = 1/(p*p-1)
        for j in range(k, 0, -1):
            d[j] += d[j-1]*w
    return d[k]


if __name__ == "__main__":
    print(f"{density(250000, 7):.4e}")
