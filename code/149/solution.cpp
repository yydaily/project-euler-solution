#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    constexpr int size = 2000;
    int history[55] = {};
    std::vector<int> column(size), diagonal(2 * size - 1), anti(2 * size - 1);
    int best = -500000;
    for (int r = 0; r < size; ++r) {
        int horizontal = 0;
        for (int c = 0; c < size; ++c) {
            long long k = 1LL * r * size + c + 1;
            int slot = (k - 1) % 55;
            // Before replacement this slot holds s[k-55], 31 slots ahead is s[k-24].
            int value = k <= 55
                ? (100003 - 200003 * k + 300007 * k * k * k) % 1000000 - 500000
                : (history[slot] + history[(slot + 31) % 55] + 1000000) % 1000000 - 500000;
            history[slot] = value;

            int d = c - r + size - 1, a = c + r;
            horizontal = std::max(0, horizontal) + value;
            column[c] = std::max(0, column[c]) + value;
            diagonal[d] = std::max(0, diagonal[d]) + value;
            anti[a] = std::max(0, anti[a]) + value;
            best = std::max({best, horizontal, column[c], diagonal[d], anti[a]});
        }
    }
    std::cout << best << '\n';
}
