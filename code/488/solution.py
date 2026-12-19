MOD = 10**9


def solve(n):
    total, h = 0, 2
    while h <= n:
        m = min(h, n-h+1)
        pairs = m*(m-1)//2
        total += pairs*(2*h-3)+(m-1)*pairs
        # Each bit contributes once per pair with different bits.
        bit = 1
        while bit < m:
            ones = m//(2*bit)*bit+max(0, m % (2*bit)-bit)
            total += bit*ones*(m-ones)
            bit *= 2
        # Remove (2j, 2j+1), whose XOR would give an empty first heap.
        q = m//2
        total -= q*(2*h-1)+2*q*(q-1)
        h *= 2
    return total % MOD


if __name__ == "__main__":
    print(f"{solve(10**18):09d}")
