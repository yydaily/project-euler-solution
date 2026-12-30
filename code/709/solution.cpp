#include <iostream>
#include <vector>

const long long MOD = 1020202009;

long long inverse(long long x) {
    long long result = 1;
    for (long long e = MOD-2; e > 0; e /= 2) {
        if (e%2 != 0) result = result*x % MOD;
        x = x*x % MOD;
    }
    return result;
}

long long solve(int n) {
    long long fact = 1;
    for (int i = 2; i <= n; ++i) fact = fact*i % MOD;
    std::vector<long long> inv(n+1), coeff(n/2+1);
    inv[n] = inverse(fact);
    for (int i = n; i > 0; --i) inv[i-1] = inv[i]*i % MOD;

    // Solve cos(x) F(x) = 1 + sin(x) for the required parity.
    coeff[0] = 1;
    for (int i = 1; i <= n/2; ++i) {
        long long value = 0;
        if (n%2 != 0) value = i%2 == 0 ? inv[2*i+1] : -inv[2*i+1];
        // Eight pairs fit in a signed 64-bit accumulator.
        for (int j = 1; j < i; j += 2) {
            value += inv[2*j]*coeff[i-j] - inv[2*j+2]*coeff[i-j-1];
            if (j%16 == 15) value %= MOD;
        }
        if (i%2 != 0) value += inv[2*i];
        coeff[i] = (value%MOD+MOD)%MOD;
    }
    return fact*coeff[n/2] % MOD;
}

int main() {
    std::cout << solve(24680) << '\n';
}
