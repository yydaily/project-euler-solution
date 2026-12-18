#include <iostream>
#include <unordered_map>
#include <vector>

int main() {
    constexpr int w = 9, h = 12;
    std::unordered_map<int, long long> states{{0, 1}};
    for (int pos = 0; pos < w * h; ++pos) {
        int row = pos / w, col = pos % w;
        // Bit zero is the current cell. Store the two other squares.
        std::vector<int> pieces;
        if (col + 2 < w) pieces.push_back((1 << 1) | (1 << 2));
        if (row + 2 < h) pieces.push_back((1 << w) | (1 << (2 * w)));
        if (row + 1 < h && col + 1 < w) {
            pieces.push_back((1 << 1) | (1 << w));
            pieces.push_back((1 << 1) | (1 << (w + 1)));
            pieces.push_back((1 << w) | (1 << (w + 1)));
        }
        if (row + 1 < h && col > 0) pieces.push_back((1 << (w - 1)) | (1 << w));

        std::unordered_map<int, long long> next;
        for (auto [mask, ways] : states) {
            if (mask & 1) {
                next[mask >> 1] += ways;
                continue;
            }
            for (int piece : pieces) {
                if (!(mask & piece)) next[(mask | piece) >> 1] += ways;
            }
        }
        states.swap(next);
    }
    std::cout << states.at(0) << '\n';
}
