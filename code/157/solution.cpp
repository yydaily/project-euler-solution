#include <iostream>

using i64 = long long;

int divisor_count(i64 value) {
    int result = 1;
    for (i64 p = 2; p * p <= value; p = (p == 2 ? 3 : p + 2)) {
        int exponent = 0;
        while (value % p == 0) {
            value /= p;
            ++exponent;
        }
        result *= exponent + 1;
    }
    return value > 1 ? 2 * result : result;
}

int main() {
    int total = 0;
    i64 scale = 1;
    for (int n = 1; n <= 9; ++n) {
        scale *= 10;
        i64 two = 1;
        for (int i = 0; i <= n; ++i, two *= 2) {
            i64 five = 1;
            for (int j = 0; j <= n; ++j, five *= 5) {
                i64 rest = scale / (two * five);
                // Coprime parts are {1, 2^i * 5^j} or {2^i, 5^j}.
                total += divisor_count(rest * (1 + two * five));
                if (i && j) total += divisor_count(rest * (two + five));
            }
        }
    }
    std::cout << total << '\n';
}
