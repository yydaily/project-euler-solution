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
                # Write each lower bound as s >= max(base, u*r/v).
                small = 3*p*p <= q*q
                for swap in range(2 if small else 1):
                    base = q+swap
                    if swap:
                        u, v = 3*p+q, q+p
                    elif small:
                        u, v = q, p
                    else:
                        u, v = 3*p-q, q-p
                    first = max(p+1 if swap else 1, (q*base-limit+p-1)//p)
                    first += (-first) % stride
                    last = limit*v//(q*u-p*v)
                    for r in range(first, last+1, stride):
                        end = (limit+p*r)//q
                        if swap:
                            end = min(end, q*r//p)
                        lo = max(base, (u*r+v-1)//v)
                        lo += (r-lo) % step
                        if lo <= end:
                            ways += (end-lo)//step+1
        total += mu[d]*ways
    return total


if __name__ == "__main__":
    print(count(100000))
