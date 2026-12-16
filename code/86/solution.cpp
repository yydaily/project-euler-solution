#include <algorithm>
#include <iostream>
#include <numeric>
#include <vector>

void add(std::vector<int>& counts, int longest, int pair_sum) {
    if (pair_sum > 2 * longest)
        return;
    for (int c = longest, s = pair_sum; c < static_cast<int>(counts.size()); c += longest, s += pair_sum)
        // a + b = s and 1 <= a <= b <= c.
        counts[c] += s / 2 - std::max(1, s - c) + 1;
}

int main() {
    for (int limit = 1;; limit *= 2) {
        std::vector<int> counts(limit + 1);
        // The hypotenuse is at most sqrt(5) * limit, hence m^2 < 3 * limit.
        for (int m = 2; m * m <= 3 * limit; ++m) {
            for (int n = 1 + m % 2; n < m; n += 2) {
                if (std::gcd(m, n) != 1)
                    continue;
                int x = m * m - n * n, y = 2 * m * n;
                add(counts, x, y);
                add(counts, y, x);
            }
        }
        int total = 0;
        for (int c = 1; c <= limit; ++c) {
            total += counts[c];
            if (total > 1'000'000) {
                std::cout << c << '\n';
                return 0;
            }
        }
    }
}
