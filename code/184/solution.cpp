#include <cmath>
#include <iostream>
#include <numeric>

int main() {
    constexpr int radius = 105, limit = radius * radius - 1;
    // The vertical line contributes radius - 1 points on each ray.
    long long singles = radius - 1, pairs = 0, triples = 0;
    for (int x = 1; x < radius; ++x) {
        for (int y = 1 - radius; y < radius; ++y) {
            int norm = x * x + y * y;
            if (norm > limit || std::gcd(x, y) != 1) continue;
            int weight = static_cast<int>(std::sqrt(limit / norm));
            triples += weight * pairs;
            pairs += weight * singles;
            singles += weight;
        }
    }
    // Exactly two choices of ray signs surround the origin.
    std::cout << 2 * triples << '\n';
}
