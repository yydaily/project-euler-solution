from math import sqrt


def solve(n):
    a, b, u, v = 0, 1, 0, 1
    for _ in range(2, n+1):
        a, b = b, b+a
        u, v = v, v+3*u
    variance = b-1
    return (v-3*b+2)/(variance*sqrt(variance))


if __name__ == "__main__":
    print(f"{solve(50):.8f}")
