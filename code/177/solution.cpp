#include <algorithm>
#include <array>
#include <cmath>
#include <iostream>
#include <vector>

struct Pair {
    double value;
    int a, b;
};

bool canonical(int t, int a, int b, int c, int d) {
    int u = 180 - t;
    std::array<int, 4> angles{a, b, c, d};
    std::array<int, 4> mirror{u - a, t - d, u - c, t - b};
    // An odd rotation preserves the chosen intersection angle only at 90 degrees.
    for (int shift = 0; shift < 4; shift += (t == 90 ? 1 : 2)) {
        for (const auto& order : {angles, mirror}) {
            for (int i = 0; i < 4; ++i) {
                int other = order[(i + shift) % 4];
                if (other < angles[i]) return false;
                if (other > angles[i]) break;
            }
        }
    }
    return true;
}

int main() {
    constexpr double tolerance = 1e-13;
    double logs[180];
    for (int i = 1; i < 180; ++i) {
        logs[i] = std::log(std::sin(std::min(i, 180 - i) * std::acos(-1.0) / 180));
    }
    int total = 0;
    for (int t = 2; t <= 90; ++t) {
        int u = 180 - t;
        std::vector<Pair> pairs;
        for (int a = 1; a < u; ++a) {
            for (int b = 1; b < t; ++b) {
                double value = (logs[a] - logs[u - a]) + (logs[b] - logs[t - b]);
                pairs.push_back({value, a, b});
            }
        }
        std::sort(pairs.begin(), pairs.end(), [](const Pair& x, const Pair& y) {
            return x.value < y.value;
        });

        // Both paths from A to C must give the same log(OC/OA).
        size_t start = 0;
        for (auto [value, a, b] : pairs) {
            while (value - pairs[start].value > tolerance) ++start;
            for (size_t j = start; j < pairs.size() && pairs[j].value - value <= tolerance; ++j) {
                if (canonical(t, a, b, u - pairs[j].a, t - pairs[j].b)) ++total;
            }
        }
    }
    std::cout << total << '\n';
}
