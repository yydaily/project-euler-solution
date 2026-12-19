MOD = 10**9
# f(1)..f(9), and x^9 reduced modulo (x^6-2x^3-x^2+1)(x-1)^2(x-2).
INITIAL = (0, 0, 0, 2, 7, 19, 47, 108, 236)
REDUCE = (2, -5, 2, 0, 6, -7, 4, -5, 4)


def multiply(a, b):
    c = [0]*17
    for i, x in enumerate(a):
        for j, y in enumerate(b):
            c[i+j] += x*y
    for i in range(16, 8, -1):
        for j, v in enumerate(REDUCE):
            c[i-9+j] += c[i]*v
    return [x % MOD for x in c[:9]]


def solve(n):
    result, power = [1]+[0]*8, [0, 1]+[0]*7
    exponent = n - 1
    while exponent:
        if exponent & 1:
            result = multiply(result, power)
        power = multiply(power, power)
        exponent >>= 1
    return sum(x*y for x, y in zip(result, INITIAL)) % MOD


if __name__ == "__main__":
    print(f"{solve(10**18):09d}")
