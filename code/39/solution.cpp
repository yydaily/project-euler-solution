#include <algorithm>
#include <array>
#include <iostream>
#include <numeric>

int main() {
    constexpr int limit = 1000;
    std::array<int, limit + 1> counts{};

    // Euclid's formula gives perimeter 2m(m+n). Coprime m > n of
    // opposite parity generate each primitive right triangle once.
    for (int m = 2; 2 * m * (m + 1) <= limit; ++m) {
        for (int n = 1 + m % 2; n < m; n += 2) {
            int perimeter = 2 * m * (m + n);
            if (perimeter > limit)
                break;
            if (std::gcd(m, n) != 1)
                continue;

            // Scaling all three sides scales the perimeter by the same factor.
            for (int p = perimeter; p <= limit; p += perimeter)
                ++counts[p];
        }
    }

    auto best = std::max_element(counts.begin(), counts.end());
    std::cout << best - counts.begin() << '\n';
}
