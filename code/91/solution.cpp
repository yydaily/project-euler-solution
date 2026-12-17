#include <algorithm>
#include <iostream>
#include <numeric>

int main() {
    constexpr int n = 50;
    int total = 3 * n * n; // Right angle at the origin or on one of the axes.
    for (int x = 1; x <= n; ++x) {
        for (int y = 1; y <= n; ++y) {
            int g = std::gcd(x, y);
            int dx = y / g, dy = x / g;
            // Count steps to the upper left. Reflection covers the lower right.
            total += 2 * std::min(x / dx, (n - y) / dy);
        }
    }
    std::cout << total << '\n';
}
