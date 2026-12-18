#include <iostream>
#include <vector>

struct Line {
    int a, b, c;  // ax + by = c
};

int main() {
    constexpr int n = 36;
    std::vector<Line> lines;
    for (int k = 0; k <= n; ++k) {
        lines.push_back({1, 0, k});
        lines.push_back({0, 1, k});
        lines.push_back({1, 1, k});
    }
    for (int k = 1 - n; k < n; ++k) {
        lines.push_back({1, -1, k});
        lines.push_back({2, 1, n + k});
        lines.push_back({1, 2, n + k});
    }

    int size = lines.size(), total = 0;
    std::vector<std::vector<int>> cuts(size, std::vector<int>(size, -1));
    for (int i = 0; i < size; ++i) {
        auto [a, b, c] = lines[i];
        for (int j = 0; j < i; ++j) {
            auto [u, v, w] = lines[j];
            int det = a * v - b * u;
            if (!det) continue;
            // All nonzero determinants divide 6.
            int x = 6 * (c * v - b * w) / det;
            int y = 6 * (a * w - c * u) / det;
            if (x < 0 || y < 0 || x + y > 6 * n) continue;
            cuts[i][j] = x * (6 * n + 1) + y;
            for (int k = 0; k < j; ++k) {
                if (cuts[i][k] >= 0 && cuts[j][k] >= 0 && cuts[i][k] != cuts[i][j]) ++total;
            }
        }
    }
    std::cout << total << '\n';
}
