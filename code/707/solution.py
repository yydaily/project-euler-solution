MOD = 1_000_000_007


# Bit i is the coefficient of x^i over the field with two elements.
def remainder(a, b):
    while a.bit_length() >= b.bit_length():
        a ^= b << (a.bit_length()-b.bit_length())
    return a


def multiply(a, b, modulus):
    product = 0
    while b:
        if b & 1:
            product ^= a
        a <<= 1
        b >>= 1
    return remainder(product, modulus)


def solve(w, n):
    # Characteristic polynomial of the horizontal toggle matrix.
    prev, modulus = 0, 1
    for _ in range(w):
        prev, modulus = modulus, (modulus << 1) ^ modulus ^ prev

    def mul(a, b):
        return multiply(a, b, modulus)

    # Pair (P_h, P_{h+1}) for two consecutive Fibonacci heights.
    a, b = 0, 1
    c, d = 1, remainder(2, modulus)
    u, v = 1, pow(2, w, MOD)
    answer = 0
    for _ in range(n):
        x, y = modulus, d
        while y:
            x, y = y, remainder(x, y)
        nullity = x.bit_length()-1
        answer += v*pow((MOD+1)//2, nullity, MOD) % MOD

        p = mul(a, d) ^ mul(b ^ (a << 1), c)
        q = mul(b, d) ^ mul(a, c)
        a, b, c, d = c, d, p, q
        u, v = v, u*v % MOD
    return answer % MOD


if __name__ == "__main__":
    print(solve(199, 199))
