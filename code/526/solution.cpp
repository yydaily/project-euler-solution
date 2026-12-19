#include <iostream>
#include <vector>
#include <algorithm>
#include <stdexcept>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


long long mul(long long a, long long b, long long m) {
    return (long long)((__int128)a*b%m);
}

bool prime(long long n) {
    long long d = n-1;
    while (d%2 == 0) d /= 2;
    // Deterministic Miller-Rabin for our large 64-bit candidates.
    for (long long a : {2, 325, 9375, 28178, 450775, 9780504, 1795265022}) {
        long long x = 1;
        for (long long e = d; e > 0; e >>= 1) {
            if ((e&1) != 0) x = mul(x, a, n);
            a = mul(a, a, n);
        }
        if (x == 1) continue;
        for (long long e = d; e < (n-1)/2 && x != n-1; e *= 2)
            x = mul(x, x, n);
        if (x != n-1) return false;
    }
    return true;
}

long long search(long long n, int residue) {
    long long start = n-(n-residue)%2520;
    std::vector<int> step(9);
    for (int i = 0; i < 9; ++i) step[i] = (int)gcd(residue+i, 2520);
    std::vector<int> offsets{0}, primes;
    int period = 1;
    // Extend the wheel of admissible offsets, preserving their order.
    for (int p : {2, 3, 5, 7, 11, 13, 17, 19}) {
        std::vector<int> next;
        for (int t = 0; t < p; ++t) {
            for (int r : offsets) {
                int j = t*period+r;
                long long x = start-2520L*j;
                int i = 0;
                while (i < 9 && (x+i)/step[i]%p != 0) ++i;
                if (i == 9) next.push_back(j);
            }
        }
        period *= p;
        offsets = next;
    }
    for (int p = 23; p <= 2000; ++p) {
        int d = 2;
        while (d*d <= p && p%d != 0) ++d;
        if (d*d > p) primes.push_back(p);
    }
    for (long long b = 0; b < n/5040; b += period) {
        for (int j : offsets) {
            long long x = start-2520*(b+j);
            if (x <= n/2) return 0;
            bool ok = true;
            for (int p : primes) {
                if ((x+8)%p <= 8) {
                    ok = false;
                    break;
                }
            }
            if (!ok) continue;
            long long total = 0;
            for (int i = 0; i < 9; ++i) {
                long long q = (x+i)/step[i];
                if (!prime(q)) {
                    ok = false;
                    break;
                }
                total += q;
            }
            if (ok) return total;
        }
    }
    return 0;
}

long long solve(long long n) {
    long long best = std::max(search(n, 311), search(n, 2201));
    // Certify that every excluded case is strictly worse.
    if (best <= 12499*((n+8)/2520+1)) throw std::logic_error("bound insufficient");
    return best;
}

int main() {
    std::cout << solve(10000000000000000LL) << '\n';
}
