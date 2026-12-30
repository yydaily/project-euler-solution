from struct import Struct

ORDER = 2000
MOD = 20092010
COEFFICIENTS = Struct(f"<{ORDER}Q")
SHIFT = 64 * ORDER
MASK = (1 << SHIFT) - 1


def square(a):
    packed = int.from_bytes(COEFFICIENTS.pack(*a), "little")
    product = packed * packed
    # Fold x^ORDER into 1+x before unpacking. Even 3*ORDER*MOD**2 fits in 64 bits.
    high = product >> SHIFT
    folded = (product & MASK) + high + (high << 64)
    data = folded.to_bytes(COEFFICIENTS.size, "little")
    return [v % MOD for v in COEFFICIENTS.unpack(data)]


def solve(n):
    a = [1] + [0] * (ORDER - 1)
    for bit in bin(n)[2:]:
        a = square(a)
        if bit == '1':
            a = [a[-1]] + a[:-1]
            a[1] = (a[1] + a[0]) % MOD
    return sum(a) % MOD


if __name__ == "__main__":
    print(solve(10**18))
