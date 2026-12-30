from math import exp, pi, sin
import numpy as np


def solve(terms, digits):
    mean = pi*pi/12
    weights = (pi/2)/np.arange(1, digits+1, dtype=float)**2
    ans = 0.75
    for k in range(2, terms+1, 4):
        # Odd k have a zero cosine. Multiples of four cancel at the endpoints.
        t = pi*k
        product = np.cos(k*weights[:128]).prod()
        # No remaining factor can increase the magnitude.
        if abs(product) < 1e-15:
            continue
        product *= np.cos(k*weights[128:]).prod()
        product *= exp(-t*t/(24*(digits+0.5)**3))
        ans += (sin(t*(mean-0.5))-sin(t*mean))*product/t
    return ans


if __name__ == "__main__":
    print(f"{solve(4096, 16384):.8f}")
