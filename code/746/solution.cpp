#include <iostream>
#include <vector>

long long solve(int limit) {
    const long long mod = 1000000007;
    int size = 4 * limit;
    std::vector<long long> fact(size+1), inv(size+1), a(limit+1), b(limit+1);

    fact[0] = 1;
    for (int i = 1; i <= size; ++i) fact[i] = fact[i-1] * i % mod;
    long long base = fact[size];
    inv[size] = 1;
    for (long long e = mod - 2; e > 0; e >>= 1) {
        if ((e & 1) != 0) inv[size] = inv[size] * base % mod;
        base = base * base % mod;
    }
    for (int i = size; i > 0; --i) inv[i-1] = inv[i] * i % mod;

    long long power = 1;
    for (int j = 0; j <= limit; ++j) {
        a[j] = power * inv[j] % mod;
        b[j] = fact[2*j] * fact[2*j] % mod * inv[4*j] % mod * inv[j] % mod;
        power = power * (mod - 4) % mod;
    }
    long long total = 0;
    for (int n = 2; n <= limit; ++n) {
        long long row = 0;
        for (int j = 0; j <= n; ++j)
            row += a[n-j] * b[j] % mod * fact[n+3*j-1] % mod;
        total = (total + 8 * n * fact[n] % mod * (row % mod)) % mod;
    }
    return total;
}

int main() {
    std::cout << solve(2021) << '\n';
}
