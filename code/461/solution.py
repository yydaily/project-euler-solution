from decimal import Decimal, localcontext
import numpy as np

PI = 3141592653589793238


def pairs(v, lo, hi):
    starts = np.maximum(np.arange(len(v)), np.searchsorted(v, lo-v))
    ends = np.searchsorted(v, hi-v, side="right")
    counts = np.maximum(ends-starts, 0)
    sums = np.empty(counts.sum(), dtype=np.int64)
    pos = 0
    for i in np.flatnonzero(counts):
        size = counts[i]
        sums[pos:pos+size] = v[i]+v[starts[i]:ends[i]]
        pos += size
    sums.sort()
    return sums


def solve(n):
    values = [0]
    with localcontext() as ctx:
        ctx.prec = 35
        while values[-1] <= PI:
            values.append(int(((Decimal(len(values))/n).exp()-1)*10**18))
    v = np.array(values, dtype=np.int64)
    limit = values[-1]
    best, left, right = limit-PI, 0, limit
    # Only the smaller pair needs to be partitioned.
    step = limit//2//(1+n//160)+1
    for lo in range(0, limit//2+1, step):
        hi = min(limit//2, lo+step-1)
        a = pairs(v, lo, hi)
        b = pairs(v, PI-hi-best, PI-lo+best)
        if not len(a) or not len(b):
            continue
        target = PI-a
        idx = b.searchsorted(target)
        for j in (idx.clip(max=len(b)-1), (idx-1).clip(min=0)):
            errors = np.abs(b[j]-target)
            k = errors.argmin()
            if errors[k] < best:
                best = int(errors[k])
                left, right = int(a[k]), int(b[j[k]])
        if not best:
            break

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
