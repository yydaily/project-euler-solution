#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>

constexpr long long MOD = 1000000007;

long long power(long long a, long long e) {
    a %= MOD;
    if (a == 0) return 0;  // Actual exponent is positive.
    long long result = 1;
    for (; e > 0; e >>= 1) {
        if ((e & 1) != 0) result = result*a%MOD;
        a = a*a%MOD;
    }
    return result;
}

long long solve(long long n) {
    int bound = (int)std::min(n, 5000000LL);
    std::vector<long long> small(bound+1);
    for (int i = 1; i <= bound; i++) small[i] = i;
    for (int p = 2; p <= bound; p++)
        if (small[p] == p)
            for (int j = p; j <= bound; j += p) small[j] -= (int)small[j]/p;
    // Only the hyperbola split needs individual totients, up to sqrt(n).
    std::vector<int> phi(small.begin(), small.begin()+(int)std::sqrt(n)+1);
    for (int i = 1; i <= bound; i++) small[i] += small[i-1];

    // Totient prefix sums at floor(n/i), modulo MOD and MOD-1.
    int limit = (int)(n/(bound+1));
    std::vector<long long> count(limit+1);
    std::vector<long long> exponent(limit+1);
    for (int i = limit; i >= 1; i--) {
        long long x = n/i;
        int s = (int)std::sqrt(x), cut = (int)(x/(bound+1));
        long long common = 0, a = 0, b = 0;
        for (int d = 1; d <= s; d++) {
            long long q = x/d;
            common += phi[d]*(q-s);
            if (d == 1) continue;
            if (d <= cut) {
                a += count[i*d];
                b += exponent[i*d];
            } else common += small[(int)q];
        }
        long long u = x, v = x+1;
        if (x%2 == 0) u /= 2;
        else v /= 2;
        long long m = MOD-1;
        count[i] = ((u%MOD)*(v%MOD)-common-a)%MOD;
        exponent[i] = ((u%m)*(v%m)-common-b)%m;
    }

    long long product = 1, singles = 0, opposite = 0, prev = 0, prevExp = 0;
    for (long long left = 1; left <= n; ) {
        long long r = n/left, right = n/r;
        long long now = right <= bound ? small[(int)right] : count[(int)r];
        long long exp = right <= bound ? now : exponent[(int)r];
        long long pairs = (4*(now-prev)%MOD+MOD)%MOD;
        long long e = (4*(exp-prevExp)%(MOD-1)+MOD-1)%(MOD-1);
        product = product*power(r+1, e)%MOD;
        long long term = pairs*(r%MOD)%MOD;
        singles = (singles+term)%MOD;
        opposite = (opposite+term*(r%MOD))%MOD;
        prev = now;
        prevExp = exp;
        left = right+1;
    }
    return ((product*product-1-2*singles*product+opposite)%MOD+MOD)%MOD;
}

int main() {
    std::cout << solve(96889010407L) << '\n';
}
