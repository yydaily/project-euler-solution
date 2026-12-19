#include <algorithm>
#include <iostream>

constexpr long long MOD = 76543217;

long long power(long long x, long long e) {
    long long result = 1;
    for (; e > 0; e >>= 1) {
        if ((e & 1) != 0) result = result * x % MOD;
        x = x * x % MOD;
    }
    return result;
}

long long hooks(int rows, int cols, int shift) {
    long long result = 1;
    for (int d = 1; d < rows + cols; ++d) {
        int count = std::min(std::min(rows, cols), std::min(d, rows + cols - d));
        result = result * power(d + shift, count) % MOD;
    }
    return result;
}

long long solve(int m, int n) {
    int side = m - n;
    long long arm = hooks(side, n, 0);
    long long denominator = hooks(side, side, 2 * n) * arm % MOD * arm % MOD;
    int cells = m * m - n * n;
    long long numerator = 1;
    if (cells < MOD / 2) {
        for (int i = 2; i <= cells; ++i) numerator = numerator * i % MOD;
    } else {
        numerator = MOD - 1;
        for (int i = cells + 1; i < MOD; ++i) denominator = denominator * i % MOD;
    }
    return numerator * power(denominator, MOD - 2) % MOD;
}

int main() {
    std::cout << solve(10000, 5000) << '\n';
}
