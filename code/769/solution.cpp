#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

long long root(long long n) {
    long long r = (long long)std::sqrt((double)n);
    if (r*r > n) return r-1;
    return (r+1)*(r+1) <= n ? r+1 : r;
}

long long count(long long bound, bool special, const std::vector<signed char>& mu) {
    long long total = 0;
    int first = special ? 9 : 1;
    int end = (int)root(50*bound/(133*first*first));
    long long next = first, prefix = 0;
    for (int d = end; d > 0; --d) {
        if (mu[d] == 0 || (special && d%13 == 0)) continue;
        long long limit = bound/((long long)d*d), last = root(50*limit/133);
        // Rows with 13*q*q <= 4*limit remain complete as d decreases.
        long long full = root(4*limit/13);
        for (; next <= full; ++next) {
            if (special && next%13 == 0) continue;
            long long lo = root(3*next*next), hi = (5*next-1)/2;
            if (special) prefix += (hi+4*next)/13 - (lo+4*next)/13;
            else prefix += hi-lo;
        }
        long long subtotal = prefix;
        for (long long q = next; q <= last; ++q) {
            if (special && q%13 == 0) continue;
            long long lo = root(3*q*q);
            long long gap = 1 + root(13*q*q - 4*limit - 1);
            long long hi = (5*q-gap)/2;
            if (hi <= lo) continue;
            if (special) subtotal += (hi+4*q)/13 - (lo+4*q)/13;
            else subtotal += hi-lo;
        }
        total += mu[d]*subtotal;
    }
    return total;
}

long long solve(long long n) {
    if (n < 3) return 0;
    int size = (int)root(n/2);
    std::vector<signed char> mu(size+1, 2);

    mu[1] = 1;
    for (int p = 2; p <= size; ++p) {
        if (mu[p] != 2) continue;
        for (int j = p; j <= size; j += p)
            mu[j] = (mu[j] == 2 ? -1 : -mu[j]);
        if ((long long)p*p <= size)
            for (int j = p*p; j <= size; j += p*p) mu[j] = 0;
    }
    return count(n, false, mu) - count(n, true, mu) + count(13*n, true, mu);
}

int main() {
    std::cout << solve(100000000000000LL) << '\n';
}
