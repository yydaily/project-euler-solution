from math import comb

import numpy as np


def solve(n, horizon=1000):
    # Remaining fair and biased counts, excluding certain guesses.
    f = np.arange(1, n+1)[:, None]
    u = np.arange(1, n+1)[None, :]
    odds = (u/f).reshape(-1, 1)
    weights = np.array([comb(n, a)*comb(n, b)/comb(2*n, a+b)
                        for a in range(1, n+1) for b in range(1, n+1)])
    scale = [1.0]
    shift = []
    for _ in range(horizon):
        r = scale[-1]/2
        shift.append(int(r < 1/3))
        scale.append(3*r if shift[-1] else r)

    grid = odds*3.0**np.arange(-10, 11)
    loss = 70*np.minimum(1, grid*scale[-1])
    for t in reversed(range(horizon)):
        r = grid*scale[t]
        stop = 70*np.minimum(1, r)
        j = 1-shift[t]
        ask = 1+r[:, 1:-1]+(loss[:, j:j+19]+loss[:, j+1:j+20])/2
        stop[:, 1:-1] = np.minimum(stop[:, 1:-1], ask)
        loss = stop

    expected = 40*n-np.sum(weights*loss[:, 10]/(1+odds[:, 0]))
    return f"{expected:.6f}"


if __name__ == "__main__":
    print(solve(50))
