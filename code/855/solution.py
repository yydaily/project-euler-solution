from math import factorial


def solve(a, b):
    area = factorial(a)**b * factorial(b)**a / factorial(a*b)**2
    return f"{area:.10e}"


if __name__ == "__main__":
    print(solve(5, 8))
