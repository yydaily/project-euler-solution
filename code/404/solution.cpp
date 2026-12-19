#include <cmath>
#include <cstdlib>
#include <iostream>
#include <numeric>

long long count(long long limit) {
    long long cap = (long long)std::sqrt(limit);
    long long total = 0;
    for (long long m = 1; m * m <= cap; ++m) {
        for (long long n = 1 + m % 2; m * m + n * n <= cap; n += 2) {
            long long u = m * m - n * n, v = 2 * m * n;
            long long a = std::abs(2 * u - v), b = std::abs(u + 2 * v);
            if (a >= 2 * b || b >= 2 * a || a * b > 2 * limit) continue;
            if (a % 5 == 0 || std::gcd(m, n) != 1) continue;
            total += limit / (a * b / 2);
        }
    }
    return total;
}

int main() {
    std::cout << count(100000000000000000LL) << '\n';
}
