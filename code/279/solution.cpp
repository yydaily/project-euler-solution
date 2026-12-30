#include <cmath>
#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 100000000;
    int bound = static_cast<int>(std::sqrt(limit));
    std::vector<int> factor(bound + 1), blocked(bound + 1);
    for (int p = 2; p <= bound; ++p) {
        if (factor[p]) continue;
        for (int m = p; m <= bound; m += p) factor[m] = p;
    }

    long long total = limit / 3;  // Equilateral triangles.
    for (int m = 2; m <= bound; ++m) {
        // Mark non-coprime n with this row's m, without clearing previous rows.
        for (int value = m; value > 1; ) {
            int p = factor[value];
            for (int n = p; n < m; n += p) blocked[n] = m;
            do { value /= p; } while (value % p == 0);
        }
        for (int n = 1; n < m && m * (m + n) <= limit; ++n) {
            if (blocked[n] == m) continue;
            int copies = limit / (m * (m + n));
            bool different = (m - n) % 3 != 0;
            total += different ? copies / 3 : copies;  // 60 degrees.
            if (copies < 2) continue;
            if ((m - n) % 2 != 0) total += copies / 2;  // 90 degrees.
            if (different) total += limit / ((2 * m + n) * (m + n));  // 120 degrees.
        }
    }
    std::cout << total << '\n';
}
