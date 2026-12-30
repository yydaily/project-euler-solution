#include <algorithm>
#include <iostream>
#include <numeric>
#include <utility>
#include <vector>

int main() {
    constexpr int limit = 18;
    using Fraction = std::pair<int, int>;
    std::vector<std::vector<Fraction>> layers(limit + 1);
    layers[1].emplace_back(1, 1);

    // Both components are at most Fibonacci(limit + 1).
    int prev = 0, bound = 1;
    for (int n = 1; n <= limit; ++n) {
        int next = prev + bound;
        prev = bound;
        bound = next;
    }
    std::vector<std::vector<char>> seen(bound + 1);
    for (int q = 1; q <= bound; ++q) seen[q].resize(q + 1);
    seen[1][1] = 1;
    int pairs = 1;
    for (int n = 2; n <= limit; ++n) {
        for (int i = 1; i <= n / 2; ++i) {
            for (auto [a, b] : layers[i]) {
                for (auto [c, d] : layers[n - i]) {
                    int p = a * d + b * c, q = b * d;
                    int factor = std::gcd(p, q);
                    p /= factor;
                    q /= factor;
                    if (p > q) std::swap(p, q);
                    if (seen[q][p]) continue;
                    seen[q][p] = 1;
                    ++pairs;
                    if (n < limit) {
                        layers[n].emplace_back(p, q);
                        layers[n].emplace_back(q, p);
                    }
                }
            }
        }
    }
    // Only unit capacitance is its own reciprocal.
    std::cout << 2 * pairs - 1 << '\n';
}
