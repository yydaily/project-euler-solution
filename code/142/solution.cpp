#include <algorithm>
#include <cmath>
#include <iostream>
#include <numeric>
#include <vector>

bool isSquare(int n) {
    int root = std::sqrt(n);
    return root * root == n;
}

std::vector<std::vector<int>> legSquares(int low) {
    // Group both squared legs by hypotenuse in [low, 2*low).
    std::vector<std::vector<int>> groups(low);
    int high = 2 * low;
    for (int m = 2; m * m < high; ++m) {
        for (int n = 1 + m % 2; n < m; n += 2) {
            int base = m * m + n * n;
            if (base >= high)
                break;
            if (std::gcd(m, n) != 1)
                continue;
            int first = (low + base - 1) / base * base;
            for (int h = first; h < high; h += base) {
                int k = h / base;
                int u = k * (m * m - n * n), v = 2 * k * m * n;
                groups[h - low].push_back(u * u);
                groups[h - low].push_back(v * v);
            }
        }
    }
    return groups;
}

int main() {
    int best = 0;
    for (int low = 1; !best || low * low < best; low *= 2) {
        auto groups = legSquares(low);
        for (int h = low; h < 2 * low && (!best || h * h < best); ++h) {
            int a = h * h;
            auto& legs = groups[h - low];
            std::sort(legs.begin(), legs.end());
            for (std::size_t i = 0; i < legs.size(); ++i) {
                int c = legs[i];
                for (std::size_t j = 0; j < i; ++j) {
                    int d = legs[j];
                    int b = c + d - a; // x-y
                    if (b > 0 && (c - d) % 2 == 0 && isSquare(b)) {
                        int total = a + (c - d) / 2;
                        if (!best || total < best)
                            best = total;
                    }
                }
            }
        }
    }
    std::cout << best << '\n';
}
