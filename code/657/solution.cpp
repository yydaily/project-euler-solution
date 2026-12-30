#include <iostream>

const int MOD = 1000000007;

long long power(long long a, long long e) {
    long long result = 1;
    for (; e > 0; e /= 2) {
        if (e%2 == 1) result = result*a%MOD;
        a = a*a%MOD;
    }
    return result;
}

long long solve(int k, long long n) {
    if (k == 1) return 1;
    long long exponent = (n+1)%(MOD-1);
    // Factor out (-1)^(k+1), then scale the j-th partial sum by j! (j-1)!.
    long long total = (1-k*((n+1)%MOD))%MOD;
    long long den = 1, weight = (long long)k*(k-1)%MOD;
    for (long long j = 2; j < k; ++j) {
        long long ratio = j*(j-1)%MOD;
        total = (total*ratio + weight*(power(j, exponent)-1))%MOD;
        den = den*ratio%MOD;
        weight = (MOD-weight)*(k-j)%MOD*(j-1)%MOD;
    }
    if (k%2 == 0) total = -total;
    return (total+MOD)*power(den, MOD-2)%MOD;
}

int main() {
    std::cout << solve(10000000, 1000000000000LL) << '\n';
}
