from numba import njit
import numpy as np

MOD = 100000007


@njit
def factorials(indices):
    out = np.zeros(len(indices), dtype=np.int64)
    x, value = 0, 1
    for i, end in enumerate(indices):
        while x < end:
            x += 1
            value = value*x % MOD
        out[i] = value
    return out


def solve(last):
    fib = [1, 1]
    while len(fib) < last:
        fib.append(fib[-1]+fib[-2])
    wanted = {0}
    for x in fib[1:]:
        while x:
            x, digit = divmod(x, MOD)
            if 2*digit >= MOD:
                break
            wanted.update((digit, min(2*digit, MOD-1-2*digit)))
    indices = sorted(wanted)
    fact = dict(zip(indices, map(int, factorials(np.array(indices)))))

    def count(n):
        x, central = n, 1
        while x:
            x, digit = divmod(x, MOD)
            if 2*digit >= MOD:
                central = 0
                break
            den = fact[digit]**2 % MOD
            if 4*digit < MOD:
                central = central*fact[2*digit]*pow(den, -1, MOD) % MOD
            else:
                # Wilson: (2d)! * (MOD-1-2d)! = -1 modulo MOD.
                den = den*fact[MOD-1-2*digit] % MOD
                central = -central*pow(den, -1, MOD) % MOD
        return (8*central-3*n*n-2*n-7) % MOD

    return sum(map(count, fib[1:])) % MOD


if __name__ == "__main__":
    print(solve(90))
