#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>

std::vector<bool> sieve(int start, int length) {
    std::vector<bool> composite(length);
    for (int d = 2; d*d < start+length; d++) {
        int first = std::max(d*d, (start+d-1)/d*d);
        for (int i = first-start; i < length; i += d) composite[i] = true;
    }
    return composite;
}

const int MOD = 1000000007;

int power(long long base, int e) {
    long long result = 1;
    while (e > 0) {
        if ((e&1) != 0) result = result*base%MOD;
        base = base*base%MOD;
        e >>= 1;
    }
    return (int)result;
}

int ceilRoot(long long x) {
    int y = (int)std::sqrt(x);
    return (long long)y*y < x ? y+1 : y;
}

long long solve(int start, int end) {
    std::vector<int> fact(end);
    fact[0] = 1;
    for (int i = 1; i < end; i++)
        fact[i] = (int)((long long)fact[i-1]*i%MOD);

    auto composite = sieve(start+1, end-start-1);
    // Accumulate each binomial as a fraction and invert the denominator only once.
    long long num = 0, den = 1;
    for (int p = start+1; p < end; p++) {
        if (composite[p-start-1]) continue;
        num = (num+den)%MOD;
        for (int j = 1; j*j <= p; ++j) {
            int i = p-ceilRoot((long long)p*j*j);
            long long divisor = (long long)fact[i]*fact[j]%MOD;
            num = (num*divisor+den*fact[i+j])%MOD;
            den = den*divisor%MOD;
        }
    }
    return num*power(den, MOD-2)%MOD;
}

int main() {
    std::cout << solve(10000000, 10010000) << '\n';
}
