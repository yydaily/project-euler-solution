#include <iostream>
#include <vector>
#include <cmath>

long long lattice(long long x) {
    int r = (int)std::sqrt(x/2);
    long long total = 0;
    for (int a = 1; a <= r; ++a)
        total += (long long)std::sqrt(x-(long long)a*a);
    return 2*total-(long long)r*r+(long long)std::sqrt(x);
}

long long solve(long long n) {
    int limit = (int)std::sqrt(n);
    // Each composite is built once with its least prime factor.
    std::vector<signed char> coeff(limit+1, -128);
    std::vector<int> primes;
    coeff[1] = 1;
    for (int i = 2; i <= limit; i++) {
        if (coeff[i] == -128) {
            coeff[i] = i == 2 ? -1 : (i%4 == 1 ? -2 : 0);
            if ((long long)i*i <= limit) primes.push_back(i);
        }
        for (int p : primes) {
            long long j = (long long)i*p;
            if (j > limit) break;
            if (i%p != 0) {
                coeff[j] = coeff[i]*coeff[p];
            } else {
                int t = i/p;
                int second = p == 2 ? 0 : (p%4 == 1 ? 1 : -1);
                coeff[j] = t%p == 0 ? 0 : coeff[t]*second;
                break;
            }
        }
    }
    long long total = 0, last = 0, points = 0;
    for (int d = 1; d <= limit; ++d) {
        if (coeff[d] == 0) continue;
        long long x = n/((long long)d*d);
        if (x != last) {
            last = x;
            points = lattice(x);
        }
        total += coeff[d]*points;
    }
    return total;
}

int main() {
    std::cout << solve(100000000000000LL) << '\n';
}
