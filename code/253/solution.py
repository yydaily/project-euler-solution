from collections import defaultdict
from math import factorial


def distribution(n):
    states = {(0, 0): 1}
    for _ in range(n):
        following = defaultdict(int)
        for (runs, peak), count in states.items():
            following[runs + 1, max(peak, runs + 1)] += (runs + 1) * count
            if runs:
                following[runs, peak] += 2 * runs * count
            if runs > 1:
                following[runs - 1, peak] += (runs - 1) * count
        states = following
    return {peak: count for (runs, peak), count in states.items() if runs == 1}


if __name__ == "__main__":
    print(f"{sum(k * v for k, v in distribution(40).items()) / factorial(40):.6f}")
