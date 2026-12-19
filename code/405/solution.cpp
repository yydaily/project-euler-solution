#include <iostream>

long long power(long long x, long long n, long long mod) {
    long long result = 1;
    while (n > 0) {
        if ((n & 1) != 0) result = result * x % mod;
        x = x * x % mod;
        n >>= 1;
    }
    return result;
}

long long solve(long long k) {
    long long mod = 1;
    for (int i = 0; i < 7; ++i) mod *= 17;
    long long phi = mod / 17 * 16;
    long long n = power(10, k, phi);
    long long x = power(2, n, mod);
    long long numerator = (6 * x * x - 20 * x + 14) % mod;
    return (numerator + mod) * power(15, phi - 1, mod) % mod;
}

int main() {
    std::cout << solve(1000000000000000000LL) << '\n';
}
