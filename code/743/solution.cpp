#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long power(long long a, long long e) {
    long long result = 1;
    for (; e > 0; e >>= 1) {
        if ((e & 1) != 0) result = result * a % MOD;
        a = a * a % MOD;
    }
    return result;
}

long long solve(long long k, long long n) {
    long long ratio = power(500000004, 2 * (n / k));
    long long term = power(2, n), total = term, fact = 1;
    for (long long i = 1; i <= k / 2; ++i) {
        long long j = k - 2 * i + 1;
        term = term * (j * (j + 1) % MOD) % MOD * ratio % MOD;
        total = (total * (i * i % MOD) + term) % MOD;
        fact = fact * i % MOD;
    }
    return total * power(fact * fact % MOD, MOD - 2) % MOD;
}

int main() {
    std::cout << solve(100000000, 10000000000000000LL) << '\n';
}
