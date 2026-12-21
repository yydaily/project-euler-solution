import numpy as np


def rolls(n, steps=32):
    x = np.arange(n)
    five, six = 5*x % n, 6*x % n
    cost = np.zeros(n)
    for _ in range(steps):
        cost = x+np.minimum(cost[five]/5, cost[six]/6)
    return cost[1]


def solve(limit):
    return f"{sum(rolls(n) for n in range(2, limit+1)):.6f}"


if __name__ == "__main__":
    print(solve(1000))
