from decimal import Decimal, localcontext
import numpy as np

PI = 3141592653589793238


def solve(n):
    values = [0]
    with localcontext() as ctx:
        ctx.prec = 35
        while values[-1] <= PI:
            values.append(int(((Decimal(len(values))/n).exp()-1)*10**18))
    v = np.array(values, dtype=np.int64)
    # The first single term above pi already gives a feasible upper bound.
    ends = np.searchsorted(v, v[-1]-v, side="right")
    size = np.maximum(ends-np.arange(len(v)), 0).sum()
    sums = np.empty(size, dtype=np.int64)
    pos = 0
    for i, end in enumerate(ends):
        if end <= i:
            break
        sums[pos:pos+end-i] = v[i]+v[i:end]
        pos += end-i
    sums.sort()

    best = PI
    for start in range(0, sums.searchsorted(PI//2, side="right"), 250000):
        block = sums[start:start+250000]
        target = PI-block
        idx = sums.searchsorted(target).clip(1, len(sums)-1)
        for j in (idx, idx-1):
            errors = np.abs(sums[j]-target)
            k = errors.argmin()
            if errors[k] < best:
                best = errors[k]
                left, right = block[k], sums[j[k]]

    def squares(total):
        j = len(values)-1
        for i, a in enumerate(values):
            while a+values[j] > total:
                j -= 1
            if a+values[j] == total:
                return i*i+j*j

    return squares(left)+squares(right)


if __name__ == "__main__":
    print(solve(10000))
