from numba import njit


@njit
def count(n):
    mu = [0]*(n+1)
    mu[1] = 1
    total = 0
    for d in range(1, n//2+1):
        if not mu[d]:
            continue
        for j in range(d+d, n+1, d):
            mu[j] -= mu[d]
        limit = n//d
        bound = 3*limit//2
        ways = 0
        for q in range(2, int(bound**0.5)+1):
            for p in range(1, q):
                # Odd d requires matching parities in both pairs of products.
                step = 2 if d % 2 and (p % 2 or q % 2) else 1
                stride = 2 if d % 2 and (p+q) % 2 else 1
                for r in range(stride, bound//q+1, stride):
                    end = (limit+p*r)//q
                    # The first denominator is the smaller one (including ties).
                    lo = max(q, (q*r+p-1)//p, ((3*p-q)*r+q-p-1)//(q-p))
                    lo += (r-lo) % step
                    if lo <= end:
                        ways += (end-lo)//step+1
                    # Swapped denominators. The sign of the side difference flips.
                    lo = max(q+1, ((3*p+q)*r+q+p-1)//(q+p))
                    lo += (r-lo) % step
                    hi = min(end, q*r//p)
                    if lo <= hi:
                        ways += (hi-lo)//step+1
        total += mu[d]*ways
    return total


if __name__ == "__main__":
    print(count(100000))
