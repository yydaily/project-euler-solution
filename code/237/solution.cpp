#include <array>
#include <iostream>

constexpr long long mod = 100'000'000;
using Matrix = std::array<std::array<long long, 5>, 5>;

Matrix multiply(const Matrix& a, const Matrix& b) {
    Matrix result{};
    for (int i = 0; i < 5; ++i) {
        for (int j = 0; j < 5; ++j) {
            for (int k = 0; k < 5; ++k) result[i][j] += a[i][k] * b[k][j];
            result[i][j] %= mod;
        }
    }
    return result;
}

long long tours(long long n) {
    // Rows are destination states: 14, (12 or 34), 23, 12|34, 14|23.
    Matrix step{{
        {0, 1, 1, 1, 0},
        {2, 0, 0, 0, 2},
        {1, 0, 0, 0, 0},
        {0, 1, 0, 1, 0},
        {1, 0, 0, 0, 1},
    }};
    Matrix power{};
    for (int i = 0; i < 5; ++i) power[i][i] = 1;
    for (--n; n > 0; n >>= 1) {
        if (n & 1) power = multiply(power, step);
        step = multiply(step, step);
    }
    // Start at 14. Only 14 and 14|23 can close a single cycle.
    return (power[0][0] + power[4][0]) % mod;
}

int main() {
    std::cout << tours(1'000'000'000'000LL) << '\n';
}
