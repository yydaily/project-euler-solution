#include <iostream>
#include <vector>

constexpr int MOD = 1000000007;

long long power(long long a, int e) {
    long long r = 1;
    while (e > 0) {
        if (e%2 == 1) r = r*a % MOD;
        a = a*a % MOD;
        e /= 2;
    }
    return r;
}

long long solve(int n, int suits) {
    int size = 1;
    while (size < n) size *= 2;
    std::vector<int> f(size), inv(n+1);
    inv[1] = 1;
    for (int i = 2; i <= n; ++i) inv[i] = MOD - 1LL*(MOD/i)*inv[MOD%i] % MOD;

    // Parity-restricted tails of the one-suit distribution.
    long long even = power(2, n-1), x = 1;
    for (int m = 0; 2*m < n; ++m) {
        long long odd = (even+MOD-x) % MOD;
        long long y = x*(n-2*m-1) % MOD * inv[m+1] % MOD;
        long long nextX = y*(n-2*m-2) % MOD * inv[n-m-1] % MOD;
        long long nextEven = (odd+MOD-y+nextX) % MOD * ((MOD+1)/2) % MOD;
        f[2*m] = (even+MOD-nextEven) % MOD;
        if (2*m+1 < n) f[2*m+1] = (odd+MOD-nextEven+nextX) % MOD;
        even = nextEven;
        x = nextX;
    }
    f[0] = (f[0]+1) % MOD;  // Empty suit.
    for (int h = 1; h < size; h *= 2) {
        for (int i = 0; i < size; i += 2*h) {
            for (int j = i; j < i+h; ++j) {
                int a = f[j], b = f[j+h];
                int plus = a+b, minus = a-b;
                f[j] = plus >= MOD ? plus-MOD : plus;
                f[j+h] = minus < 0 ? minus+MOD : minus;
            }
        }
    }
    long long total = 0;
    for (int i = 0; i < size; ++i) total += power(f[i], suits);
    return total % MOD * power(size, MOD-2) % MOD;
}

int main() {
    std::cout << solve(10000000, 10000000) << '\n';
}
