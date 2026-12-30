#include <iostream>
#include <vector>

int grids(int s) {
    if (s > 18) return grids(36 - s);
    constexpr int base = 19, stride = base * base;
    // Three columns suffice. The final two fields are the diagonals.
    std::vector<int> outer, inner;
    for (int a = 0; a <= 9; ++a) {
        for (int b = 0; b <= 9; ++b) {
            for (int c = 0; c <= 9; ++c) {
                int d = s - a - b - c;
                if (d < 0 || d > 9) continue;
                int columns = ((a * base + b) * base + c) * stride;
                outer.push_back(columns + a * base + d);
                inner.push_back(columns + b * base + c);
            }
        }
    }

    // Fixing the five sums and the top-left cell determines both rows.
    std::vector<unsigned char> counts(stride * stride * base);
    for (int x : outer) {
        for (int y : inner) ++counts[x + y];
    }
    int target = 0, total = 0;
    for (int i = 0; i < 5; ++i) target = target * base + s;
    // Only query fields in [0, s] so subtraction cannot borrow.
    for (int x = 0; x <= s; ++x) {
        for (int y = 0; y <= s; ++y) {
            for (int z = 0; z <= s; ++z) {
                int col = ((x * base + y) * base + z) * stride;
                for (int p = 0; p <= s; ++p) {
                    for (int q = 0; q <= s; ++q) {
                        total += counts[col + p * base + q] * counts[target - col - q * base - p];
                    }
                }
            }
        }
    }
    return total;
}

int main() {
    int total = grids(18);
    for (int s = 0; s < 18; ++s) total += 2 * grids(s);
    std::cout << total << '\n';
}
