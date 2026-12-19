#include <array>
#include <iostream>
using Matrix = std::array<std::array<long long, 6>, 6>;

constexpr long long mod = 1000000000;

template <std::size_t Rows>
std::array<Matrix::value_type, Rows> multiply(
    const std::array<Matrix::value_type, Rows>& a, const Matrix& b) {
    std::array<std::array<long long, 6>, Rows> c{};
    for (std::size_t i = 0; i < Rows; i++)
        for (int j = 0; j < 6; j++)
            for (int k = 0; k < 6; k++)
                c[i][j] = (c[i][j] + a[i][k] * b[k][j]) % mod;
    return c;
}

long long solve(long long n) {
    if (n == 0) return 1;
    std::array<std::array<long long, 6>, 1> state = {{{7, 0, 0, 0, 0, 0}}};
    Matrix step{};
    for (int i = 0; i < 6; i++) {
        // The longest distinct suffix currently has length i+1.
        for (int j = 0; j <= i; j++) step[i][j] = 1;
        if (i < 5) step[i][i + 1] = 6 - i;
    }
    for (n--; n > 0; n >>= 1) {
        if ((n & 1) != 0) state = multiply(state, step);
        step = multiply(step, step);
    }
    long long total = 0;
    for (long long count : state[0]) total += count;
    return total % mod;
}

int main() {
    std::cout << (solve(1000000000000L)) << '\n';
}
