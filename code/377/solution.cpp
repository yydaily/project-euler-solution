#include <array>
#include <iomanip>
#include <iostream>
using namespace std;
constexpr long long MOD = 1000000000;
using Matrix = array<array<long long, 18>, 18>;

Matrix multiply(const Matrix& a, const Matrix& b) {
    Matrix c{};
    for (int i = 0; i < 18; ++i)
        for (int k = 0; k < 18; ++k)
            for (int j = 0; j < 18; ++j)
                c[i][j] = (c[i][j] + a[i][k]*b[k][j]) % MOD;
    return c;
}

int main() {
    // Nine counts followed by nine sums, most recent first.
    Matrix m{};
    for (int i = 0; i < 9; ++i) {
        m[0][i] = 1;
        m[9][i] = i + 1;
        m[9][i+9] = 10;
    }
    for (int i = 1; i < 9; ++i) m[i][i-1] = m[i+9][i+8] = 1;
    long long total = 0;
    for (int i = 1; i <= 17; ++i) {
        auto square = multiply(m, m);
        auto fourth = multiply(square, square);
        auto eighth = multiply(fourth, fourth);
        m = multiply(multiply(eighth, fourth), m);
        // The initial vector has only count(0) = 1.
        total += m[9][0];
    }
    cout << setfill('0') << setw(9) << total % MOD << '\n';
}
