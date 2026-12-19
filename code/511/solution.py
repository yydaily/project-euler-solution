from math import isqrt

MOD = 10**9


def solve(n, k):
    # Each ordinary coefficient is below k*MOD**2. Pack without carries.
    width = ((k*MOD**2).bit_length()+7)//8

    def multiply(a, b):
        data = (a*b).to_bytes(2*k*width, "little")
        low, high = data[:k*width], data[k*width:]
        return int.from_bytes(b"".join(
            ((int.from_bytes(low[i:i+width], "little")
              + int.from_bytes(high[i:i+width], "little")) % MOD).to_bytes(width, "little")
            for i in range(0, k*width, width)), "little")

    base = 0
    for d in range(1, isqrt(n)+1):
        if n % d == 0:
            base += 1 << (8*width*(d % k))
            if d*d != n:
                base += 1 << (8*width*((n//d) % k))

    result, exponent = 1, n
    while exponent:
        if exponent & 1:
            result = multiply(result, base)
        exponent //= 2
        if exponent:
            base = multiply(base, base)
    return (result >> (8*width*((-n) % k))) % (1 << (8*width))


if __name__ == "__main__":
    print(f"{solve(1234567898765, 4321):09d}")
