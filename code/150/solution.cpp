#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    constexpr int rows = 1000;
    std::vector<std::vector<int>> prefix(rows);
    long long t = 0;
    for (int r = 0; r < rows; ++r) {
        prefix[r].resize(r + 2);
        for (int c = 0; c <= r; ++c) {
            t = (615949 * t + 797807) % (1 << 20);
            prefix[r][c + 1] = prefix[r][c] + t - (1 << 19);
        }
    }

    long long best = prefix[0][1];
    for (int top = 0; top < rows; ++top) {
        // Extend every triangle with this top row by one row at a time.
        std::vector<long long> totals(top + 1);
        for (int bottom = top; bottom < rows; ++bottom) {
            const auto& row = prefix[bottom];
            int width = bottom - top + 1;
            for (int c = 0; c <= top; ++c) {
                totals[c] += row[c + width] - row[c];
                best = std::min(best, totals[c]);
            }
        }
    }
    std::cout << best << '\n';
}
