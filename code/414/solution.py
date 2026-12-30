"""Group pairs that share a successor before doubling jumps with NumPy."""
import numpy as np


def total(b):
    h, t = b // 2, b // 3
    u = np.arange(1, h + 1, dtype=np.int32)[:, None]
    z = u.T
    # For positive y, the folded pair (u,z) determines the next pair.
    a = np.minimum(u + 1, z)
    c = u + z + np.sign(u - z)
    jump = ((a - 1)*h + np.minimum(c, b-c) - 1).ravel()
    distance = np.ones_like(jump)
    distance[(t-1)*(h+1)] = 0
    while True:
        extra = distance[jump]
        if not extra.any():
            break
        distance += extra
        jump = jump[jump]

    steps = distance.reshape(h, h) + 1
    # Aggregate the original pairs with the same (u,z).
    lo, hi = np.minimum(u, z), np.maximum(u, z)
    weight = 120 * lo.astype(np.int64) * (2*hi*(b-hi) - b*lo)
    weight -= np.where(u < z, 40*u, 20*b)
    k = z.ravel()
    weight[k-1, k-1] += 60*k*(b-k) + 10*b - 20*k
    ans = sum(int(w.ravel() @ d.ravel()) for w, d in zip(
        np.array_split(weight, 32), np.array_split(steps, 32)))
    # The two diagonal pairs in the fixed class need an extra step.
    ans += 60*t*(b-t) - 10*b - 1

    # For y = 0, only (1,0) needs two jumps to enter the folded grid.
    x = np.arange(1, b, dtype=np.int64)
    y1 = np.minimum(x-1, b-x)
    y1[0] = 1
    s = steps[np.minimum(y1+1, h)-1, y1-1] + 1
    s[0] += 1
    return ans + int(((b-x)*(20*x-10)) @ s)


if __name__ == "__main__":
    print(sum(total(6*k + 3) for k in range(2, 301)) % 10**18)
