#include <cmath>
#include <iostream>
#include <numeric>
#include <set>
#include <vector>

struct Fraction {
    int num, den;
};

int main() {
    constexpr int order = 35;
    long long scale = 1;
    std::vector<Fraction> fractions;
    for (int b = 2; b <= order; ++b) {
        scale = std::lcm(scale, b);
        for (int a = 1; a < b; ++a) {
            if (std::gcd(a, b) == 1) fractions.push_back({a, b});
        }
    }

    // Store scale * (x + y + z) so equality and addition are exact.
    std::set<long long> sums;
    for (size_t i = 0; i < fractions.size(); ++i) {
        auto x = fractions[i];
        for (size_t j = i; j < fractions.size(); ++j) {
            auto y = fractions[j];
            int a = x.num * y.den, b = y.num * x.den, d = x.den * y.den;
            long long xySum = x.num * (scale / x.den) + y.num * (scale / y.den);
            auto add = [&](int num, int den) {
                if (num >= den) return;
                int g = std::gcd(num, den);
                if (den / g <= order) sums.insert(xySum + (num / g) * (scale / (den / g)));
            };
            // Exponents 1, -1, 2, -2 respectively.
            add(a + b, d);
            add(a * b, d * (a + b));
            int square = a * a + b * b;
            int root = static_cast<int>(std::sqrt(square));
            if (root * root == square) {
                add(root, d);
                add(a * b, d * root);
            }
        }
    }
    long long total = std::accumulate(sums.begin(), sums.end(), 0LL);
    std::cout << (total + scale) / std::gcd(total, scale) << '\n';
}
