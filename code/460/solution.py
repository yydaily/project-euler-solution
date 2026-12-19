import math
import numpy as np


def time(dx, y, z):
    if y == z:
        return dx/y
    return math.hypot(dx, z-y)*math.log1p((z-y)/y)/(z-y)


def upper_bound(d):
    # A feasible path via rounded points on a semicircle.
    y = [round(math.sqrt(1+x*(d-x))) for x in range(d+1)]
    dist = [0.0]
    for x in range(1, d+1):
        best = min(dist[i]+time(x-i, y[i], y[x])
                   for i in range(max(0, x-64), x))
        if x == 1 or x == d:
            z = max(y[x-1], y[x])
            best = dist[x-1]+min(math.log(t)+time(1, t, z)
                                 for t in range(1, z+1))
        dist.append(best)
    return dist[d]+1e-9


def corridor(d):
    m = d/2
    c = math.cosh(upper_bound(d)/2)**2
    e = c-1-m*m
    u = (np.arange(d+1)-m)**2
    mid = c+e-u
    radius = 2*np.sqrt(c*e*(1-u/(c-1)))
    low = np.maximum(1, np.floor(np.sqrt(np.maximum(0, mid-radius))).astype(int))
    high = np.ceil(np.sqrt(mid+radius)).astype(int)
    return low, high


def steps(cap, d):
    # Reject primitive edges with a faster two-edge lattice detour.
    for k in range(2, min(d, math.isqrt(8*cap))+1):
        for h in range(1, cap):
            if math.gcd(k, h) != 1:
                continue
            a = (-pow(h, -1, k)) % k
            b = (a*h+1)//k
            q = k*k+h*h
            m = k*a+h*b
            if k*m*(q-m) <= q*(cap+h)**2/cap:
                yield k, h
                yield k, -h


def solve(d):
    low, high = corridor(d)
    cap = int(high.max())
    vectors = list(steps(cap, d))
    k, h = np.array(vectors, dtype=int).reshape(-1, 2).T
    width = int(max(high-low))+1
    levels = np.arange(1, cap+1)
    log = np.log(levels)
    dist = np.full((d+1, width), np.inf)
    dist[0, :high[0]] = log[:high[0]]

    # Translate a step to every possible end height just once.
    cost = np.full((len(h), cap+1), np.inf)
    for i, (dx, dy) in enumerate(vectors):
        y = levels[(levels > dy) & (levels <= cap+dy)]
        cost[i, y] = math.hypot(dx, dy)*np.log1p(dy/(y-dy))/dy

    for x in range(1, d+1):
        y = levels[low[x]-1:high[x]]
        z = levels[low[x-1]-1:high[x-1]]
        # Include all steps of width one, including the horizontal step.
        dy = y[:, None]-z
        unit = np.divide(np.log1p(dy/z), dy, out=np.broadcast_to(1/z, dy.shape).copy(),
                         where=dy != 0)
        best = (dist[x-1, :len(z)]+np.sqrt(1+dy*dy)*unit).min(axis=1)

        prev = x-k
        start = low[prev]+h
        use = np.flatnonzero((prev >= 0) & (start <= high[x]) &
                             (high[prev]+h >= low[x]))
        idx = y[:, None]-start[use]
        price = dist[prev[use], idx.clip(0, width-1)] + cost[use, y[:, None]]
        price[(idx < 0) | (idx >= width)] = np.inf
        best = np.minimum(best, price.min(axis=1, initial=np.inf))

        # Within a column vertical costs telescope.
        t = log[y-1]
        up = np.minimum.accumulate(best-t)+t
        down = np.minimum.accumulate((best+t)[::-1])[::-1]-t
        dist[x, :len(y)] = np.minimum(up, down)
    return dist[d, 0]


if __name__ == "__main__":
    print(f"{solve(10000):.9f}")
