#include <cmath>
#include <iostream>

constexpr long long MOD = 1000000000;

long long squares(long long n) {
    long long a = n, b = n + 1, c = 2 * n + 1;
    if (a % 2 == 0) a /= 2;
    else b /= 2;
    if (a % 3 == 0) a /= 3;
    else if (b % 3 == 0) b /= 3;
    else c /= 3;
    return (a % MOD) * (b % MOD) % MOD * (c % MOD) % MOD;
}

long long solve(long long n) {
    long long m = (long long)std::sqrt(n);
    long long overlap = squares(m), sum = 0;
    for (long long i = 1; i <= m; ++i) {
        long long q = n / i;
        sum += (i * i % MOD) * (q % MOD) % MOD + squares(q) - overlap;
    }
    return (sum % MOD + MOD) % MOD;
}

int main() {
    std::cout << solve(1000000000000000LL) << '\n';
}
