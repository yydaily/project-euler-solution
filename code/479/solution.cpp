#include <iostream>

constexpr long long MOD = 1000000007;

long long power(long long a, int n) {
    long long result = 1;
    while (n > 0) {
        if ((n & 1) != 0) result = result*a%MOD;
        a = a*a%MOD;
        n >>= 1;
    }
    return result;
}

long long solve(int n) {
    long long numerator = 0, denominator = 1;
    for (int k = 2; k <= n; k++) {
        long long square = (long long)k*k % MOD;
        long long a = (MOD+1-square) % MOD;
        long long term = a*(MOD+1-power(a,n)) % MOD;
        // Add term / square using a running common denominator.
        numerator = (numerator*square + denominator*term) % MOD;
        denominator = denominator*square % MOD;
    }
    return numerator*power(denominator, (int)(MOD-2)) % MOD;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
