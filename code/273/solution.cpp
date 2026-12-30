#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>

using Int = long long;
struct Pair { Int x, y; };

std::vector<Pair> products(const std::vector<Pair>& factors, int start) {
    // Keep each first factor fixed. Later factors can use either conjugate.
    std::vector<Pair> values;
    for (int j = start; j < int(factors.size()); j += 2) {
        auto [x, y] = factors[j];
        int size = values.size();
        for (int i = 0; i < size; ++i) {
            auto [a, b] = values[i];
            values.push_back({a*x - b*y, a*y + b*x});
            values.push_back({a*x + b*y, b*x - a*y});
        }
        values.push_back({x, y});
    }
    for (auto& [x, y] : values) {
        x = std::abs(x);
        y = std::abs(y);
        if (x < y) std::swap(x, y);
    }
    return values;
}

bool slope_less(Pair a, Pair b) {
    return a.y * b.x < b.y * a.x;
}

int main() {
    std::vector<Pair> factors;
    for (int p = 5; p < 150; p += 4) {
        bool prime = true;
        for (int d = 2; d * d <= p; ++d)
            if (p % d == 0) prime = false;
        if (!prime) continue;
        for (int x = 1; x * x < p; ++x) {
            int y = (int) std::sqrt(p - x * x);
            if (x * x + y * y == p) {
                factors.push_back({x, y});
                break;
            }
        }
    }

    auto right = products(factors, 1);
    std::sort(right.begin(), right.end(), slope_less);
    std::vector<Pair> sums(1, {0, 0});
    for (auto [x, y] : right)
        sums.push_back({sums.back().x + x, sums.back().y + y});
    auto prefix = [&](Pair ratio) {
        auto it = std::lower_bound(right.begin(), right.end(), ratio, slope_less);
        return sums[it - right.begin()];
    };

    auto [sx, sy] = sums.back();
    Int total = sy;
    for (auto [a, b] : products(factors, 0)) {
        total += b;
        // Sum |ay-bx| and min(ay+bx, ax-by) across all right products.
        auto [lx, ly] = prefix({a, b});
        auto [hx, hy] = prefix({a + b, a - b});
        total += 2*a*sy;
        total += 2*(b*lx - a*ly);
        total += (a - b)*(sx - hx) - (a + b)*(sy - hy);
    }
    std::cout << total << '\n';
}
