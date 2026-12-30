#include <iostream>
#include <vector>

int main() {
    constexpr int w = 9, h = 12;
    std::vector<long long> states(1 << (2 * w));
    states[0] = 1;
    std::vector<int> active{0}, next;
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

        next.clear();
        auto add = [&](int target, long long ways) {
            if (states[target] == 0) next.push_back(target);
            states[target] += ways;
        };
        for (int mask : active) {
            // pos + popcount(mask) is a multiple of 3, so adjacent layers are disjoint.
            long long ways = states[mask];
            states[mask] = 0;
            if (mask & 1) {
                add(mask >> 1, ways);
                continue;
            }
            for (int piece : pieces) {
                if (!(mask & piece)) add((mask | piece) >> 1, ways);
            }
        }
        active.swap(next);
    }
    std::cout << states.at(0) << '\n';
}
