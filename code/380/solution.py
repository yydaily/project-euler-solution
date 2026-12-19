from math import asinh, exp, floor, fsum, log, log1p, pi, sin


def log_twice_sinh(x):
    return x + log1p(-exp(-2*x))


def mazes(m, n):
    m, n = sorted((m, n))
    # Collapse the product over the longer side using a Chebyshev polynomial.
    angles = (2*asinh(sin(pi*i/(2*m))) for i in range(1, m))
    power = fsum(log_twice_sinh(n*t) - log_twice_sinh(t) for t in angles) / log(10)
    exponent = floor(power)
    return f"{10**(power-exponent):.4f}e{exponent}"


if __name__ == "__main__":
    print(mazes(100, 500))
