import numpy as np


def rolls(n, steps=32):
    n = np.asarray(n)
    five, six = [1], [1]
    for _ in range(1, steps):
        five.append(five[-1]*5 % n)
        six.append(six[-1]*6 % n)
    cost = np.zeros((steps+1,) + n.shape)
    for t in reversed(range(steps)):
        for i in range(t+1):
            x = five[i]*six[t-i] % n
            cost[i] = x + np.minimum(cost[i+1]/5, cost[i]/6)
    return cost[0]


def solve(limit):
    return f"{sum(rolls(np.arange(2, limit+1))):.6f}"


if __name__ == "__main__":
    print(solve(1000))
