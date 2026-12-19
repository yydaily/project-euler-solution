from math import comb, factorial, lcm
import numpy as np


def solve(n):
    # w[i] = C(n,i) * |P(i+1)|, 0 <= i <= n.
    scale = factorial(n)
    choose = [comb(n, i) for i in range(n+1)]
    product = factorial(n+2)
    common = lcm(*range(1, n+1))
    order = sorted(range(n), key=lambda i: abs(2*i-n))

    def finish(z, remaining):
        w = [choose[i]*z[i] for i in range(n)] + [remaining]
        # At a zero the root must belong to the interval on its right.
        keep = np.ones(len(remaining), dtype=bool)
        for i in range(n):
            zero = np.flatnonzero(w[i] == 0)
            if len(zero):
                derivative = sum(w[j][zero] * (common//(i-j))
                                 for j in range(n+1) if j != i)
                keep[zero] &= derivative < 0
        value = sum(w[i] * (product//(i+2)) for i in range(n+1))
        return int(keep.sum()), int((value[keep]//scale - 1).sum())

    def extend(z, remaining, depth):
        if depth == n:
            return finish(z, remaining)
        i = order[depth]
        step = factorial(depth)
        direction = 1 if i < order[0] else -1
        # The depth-th finite difference is a multiple of depth!.
        start = -sum(comb(depth, j)*z[i+direction*j]
                     for j in range(1, depth+1)) % step
        ways = np.maximum(0, ((remaining-1)//choose[i] - start)//step + 1)
        idx = np.repeat(np.arange(len(ways)), ways)
        if not len(idx):
            return 0, 0
        offsets = np.arange(len(idx)) - (ways.cumsum()-ways)[idx]
        new = start[idx] + offsets*step
        count = total = 0
        for pos in range(0, len(idx), 100_000):
            sl = slice(pos, pos+100_000)
            parent = idx[sl]
            child = {j: v[parent] for j, v in z.items()}
            child[i] = new[sl]
            c, s = extend(child, remaining[parent]-choose[i]*new[sl], depth+1)
            count += c
            total += s
        return count, total

    first = order[0]
    values = np.arange(scale//choose[first], dtype=np.int64)
    return extend({first: values}, scale-choose[first]*values, 1)


if __name__ == "__main__":
    print(solve(7)[1])
