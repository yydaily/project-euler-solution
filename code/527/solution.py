from math import fsum, log


def harmonic(n):
    m = min(n, 128)
    total = fsum(1/i for i in range(1, m+1))

    def correction(x):
        y = 1/x
        return y/2 - y**2/12 + y**4/120 - y**6/252

    return total + log(n/m) + correction(n) - correction(m)


def difference(n):
    depth = n.bit_length()
    balanced = (depth*(n+1) - (1 << depth) + 1)/n
    randomised = 2*(n+1)*harmonic(n)/n - 3
    return randomised - balanced


if __name__ == "__main__":
    print(f"{difference(10**10):.8f}")
