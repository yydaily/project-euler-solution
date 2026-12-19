#include <iostream>

constexpr long long MOD = 1000000007;

long long power(long long x, long long n) {
    long long v = 1;
    for (; n > 0; n >>= 1) {
        if ((n & 1) != 0) v = v * x % MOD;
        x = x * x % MOD;
    }
    return v;
}

long long winning(int n) {
    long long q = power(2, n);
    long long common = 1, positive = 1, weighted = 1;
    for (int i = 2; i <= n; i += 2) {
        common = common * (q + MOD - i) % MOD;
        positive = positive * (q + MOD - i + 1) % MOD;
        weighted = weighted * (MOD + 1 - i) % MOD;
    }
    if (n % 2 != 0) {
        positive = positive * (q + MOD - n) % MOD;
        weighted = (MOD - weighted) * n % MOD;
    }
    long long factor = (q - 1) * power(q, MOD - 2) % MOD;
    return factor * common % MOD * (positive + MOD - weighted) % MOD;
}

int main() {
    std::cout << winning(10000000) << '\n';
}
