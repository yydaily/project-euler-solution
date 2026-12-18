ORDER = 2000
MOD = 20092010


def square(a):
    # Each raw coefficient is below ORDER * MOD**2 < 2**64.
    packed = int.from_bytes(b''.join(x.to_bytes(8, 'little') for x in a), 'little')
    data = (packed * packed).to_bytes(16 * ORDER, 'little')
    c = [int.from_bytes(data[i:i+8], 'little') for i in range(0, len(data), 8)]
    for i in range(ORDER, 2 * ORDER - 1):
        c[i - ORDER] += c[i]
        c[i - ORDER + 1] += c[i]
    return [v % MOD for v in c[:ORDER]]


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
