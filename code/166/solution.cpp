#include <iostream>
#include <unordered_map>
#include <vector>

int grids(int s) {
    // Three columns suffice. The final two fields are the diagonals.
    std::vector<int> outer, inner;
    for (int a = 0; a <= 9; ++a) {
        for (int b = 0; b <= 9; ++b) {
            for (int c = 0; c <= 9; ++c) {
                int d = s - a - b - c;
                if (d < 0 || d > 9) continue;
                int columns = (a << 24) | (b << 18) | (c << 12);
                outer.push_back(columns | (a << 6) | d);
                inner.push_back(columns | (b << 6) | c);
            }
        }
    }

    std::unordered_map<int, int> counts;
    for (int x : outer) {
        for (int y : inner) ++counts[x + y];
    }
    int target = 0, total = 0;
    for (int i = 0; i < 5; ++i) target = target * 64 + s;
    for (auto [key, ways] : counts) {
        // Reflect the lower half vertically, swapping diagonal contributions.
        int flipped = (key & ~4095) | ((key & 63) << 6) | ((key >> 6) & 63);
        auto it = counts.find(target - flipped);
        if (it != counts.end()) total += ways * it->second;
    }
    return total;
}

int main() {
    int total = grids(18);
    for (int s = 0; s < 18; ++s) total += 2 * grids(s);
    std::cout << total << '\n';
}
