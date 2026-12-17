#include <algorithm>
#include <iostream>
#include <numeric>
#include <unordered_set>
#include <utility>
#include <vector>

int main() {
    constexpr int limit = 18;
    using Fraction = std::pair<int, int>;
    std::vector<std::vector<Fraction>> layers(limit + 1);
    layers[1].emplace_back(1, 1);

    // Each component for n capacitors is at most 2^(n-1).
    auto key = [](int p, int q) { return (static_cast<long long>(p) << limit) | q; };
    std::unordered_set<long long> seen{key(1, 1)};
    for (int n = 2; n <= limit; ++n) {
        for (int i = 1; i <= n / 2; ++i) {
            for (auto [a, b] : layers[i]) {
                for (auto [c, d] : layers[n - i]) {
                    int p = a * d + b * c, q = b * d;
                    int factor = std::gcd(p, q);
                    p /= factor;
                    q /= factor;
                    if (p > q) std::swap(p, q);
                    if (seen.insert(key(p, q)).second && n < limit) {
                        layers[n].emplace_back(p, q);
                        layers[n].emplace_back(q, p);
                    }
                }
            }
        }
    }
    // Only unit capacitance is its own reciprocal.
    std::cout << 2 * seen.size() - 1 << '\n';
}
