from math import pi, sin


def solve(n):
    total = 0.0
    for m in range(2, n+1):
        mean = derivative = 0.0
        for k in range(1, m):
            z = 4.0/3*sin(pi*k/m)**2
            inv = 1/(z*(2-z))
            mean += inv
            derivative += inv*(inv-1)
        total += mean+2*(mean*mean+derivative)
    return total


if __name__ == "__main__":
    mantissa, exponent = f"{solve(500):.8e}".split('e')
    print(f"{mantissa}e{int(exponent)}")
