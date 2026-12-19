from math import hypot, log, pi


def probability(a, b):
    c = hypot(a, b)
    mean_a = (a/b) * log(c/a)
    mean_b = (b/a) * log(c/b)
    return (pi - mean_a - mean_b) / (2*pi)


if __name__ == "__main__":
    print(f"{probability(30, 40):.10f}")
