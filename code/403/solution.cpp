#include <iostream>

constexpr long long MOD = 600000000;

long long triangle(long long n) {
    n %= 2 * MOD;
    return n * (n + 1) / 2 % MOD;
}

long long sixPoints(long long d) {
    d %= MOD;
    return (d * d % MOD * d + 5 * d + 6) % MOD;
}

long long solve(long long n) {
    long long t = triangle(n);
    long long total = (6 + 2 * (t * t + 5 * t + 6 * n) - 2 * sixPoints(n - 1)) % MOD;
    for (long long i = 1; i * i <= n; ++i) {
        long long end = n / i;
        long long a = triangle(end), b = triangle(i - 1);
        long long sum = (a - b + MOD) % MOD;
        long long factor = (4 * (a + b) + 12 * i * i + 20) % MOD;
        total = (total + sum * factor + 24 * (end - i + 1) - sixPoints(2 * i)) % MOD;
    }
    return (total + MOD) % MOD / 6;
}

int main() {
    std::cout << solve(1000000000000LL) << '\n';
}
