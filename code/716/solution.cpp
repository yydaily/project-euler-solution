#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long power(int n) {
    long long x = 2, y = 1;
    for (; n > 0; n >>= 1) {
        if ((n & 1) != 0) y = y * x % MOD;
        x = x * x % MOD;
    }
    return y;
}

// Counts for one orientation and both, then the respective length sums.
std::vector<long long> stats(int n) {
    long long x = power(n);
    return {x - n - 1, x - 2 * n, (n * x - 2 * (x - 1)) % MOD,
            (n * (x + 2) - 4 * (x - 1)) % MOD};
}

long long solve(int h, int w) {
    auto r = stats(h), c = stats(w);
    long long nodes = (long long) h * w * power(h + w) % MOD;
    long long covered = (2 * r[2] * c[2] - r[3] * c[3]) % MOD;
    long long components = (2 * r[0] * c[0] - r[1] * c[1]) % MOD;
    return (nodes - covered + components + 2 * MOD) % MOD;
}

int main() {
    std::cout << solve(10000, 20000) << '\n';
}
