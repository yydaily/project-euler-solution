#include <cmath>
#include <iostream>
#include <numeric>
#include <set>

int main() {
    constexpr long long limit = 1000000000000LL;
    std::set<long long> squares;
    for (long long a = 2; a * a * a + 1 < limit; ++a) {
        long long cube = a * a * a;
        for (long long b = 1; b < a && cube * b + b * b < limit; ++b) {
            if (std::gcd(a, b) != 1)
                continue;
            // The progression is c*b^2, c*a*b, c*a^2.
            for (long long c = 1; ; ++c) {
                long long n = c * (cube * b * c + b * b);
                if (n >= limit)
                    break;
                long long root = std::sqrt(n);
                if (root * root == n)
                    squares.insert(n);
            }
        }
    }
    std::cout << std::accumulate(squares.begin(), squares.end(), 0LL) << '\n';
}
