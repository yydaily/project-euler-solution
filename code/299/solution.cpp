#include <iostream>
#include <cmath>
#include <vector>

using namespace std;
using i64 = long long;

i64 countTriples(int limit) {
    int bound = limit - 1;
    int root = (int) sqrt(bound);
    vector<int> factor(root + 1), blocked(root + 1);
    for (int p = 3; p <= root; p += 2) {
        if (factor[p] != 0) continue;
        for (int m = p; m <= root; m += 2 * p) factor[m] = p;
    }
    i64 total = 0;
    for (int m = 1; m <= root; m += 2) {
        int last = (int) sqrt((bound + m * m) / 2) - m;
        // Mark non-coprime n with the current m to reuse the table.
        for (int value = m; value > 1; ) {
            int p = factor[value];
            for (int n = p; n <= last; n += p) blocked[n] = m;
            do { value /= p; } while (value % p == 0);
        }
        for (int n = 1; n <= last; ++n) {
            if (blocked[n] == m) continue;
            int base = m * m + 2 * n * n;
            int cost = base + 4 * m * n;
            // Two orders for unequal sides, one for the symmetric case.
            total += 2 * (bound / cost) + bound / (cost + base);
        }
    }
    return total;
}

int main() {
    cout << countTriples(100000000) << '\n';
}
