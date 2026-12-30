#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>

int main() {
    constexpr double tolerance = 1e-13;
    double logs[180];
    for (int i = 1; i < 180; ++i) {
        logs[i] = std::log(std::sin(std::min(i, 180 - i) * std::acos(-1.0) / 180));
    }
    int total = 0;
    for (int t = 2; t <= 90; ++t) {
        int u = 180 - t;
        std::vector<double> values;
        values.reserve((u - 1) * (t - 1));
        for (int a = 1; a < u; ++a) {
            for (int b = 1; b < t; ++b) {
                values.push_back((logs[a] - logs[u - a]) + (logs[b] - logs[t - b]));
            }
        }
        std::sort(values.begin(), values.end());

        // Count fixed labelings under the identity and half-turn.
        int fixed = 0, start = 0;
        int size = values.size();
        for (int i = 0; i < size; ++i) {
            while (values[i] - values[start] > tolerance) ++start;
            fixed += 1 + 2 * (i - start);
            if (std::abs(2 * values[i]) <= tolerance) ++fixed;
        }

        // Reflections and the extra symmetries at a right angle.
        if (t % 2 == 0) fixed += (u - 1) + (t - 1);
        if (t == 90) {
            fixed += 2 + 2 * size;
            total += fixed / 8;
        } else {
            total += fixed / 4;
        }
    }
    std::cout << total << '\n';
}
