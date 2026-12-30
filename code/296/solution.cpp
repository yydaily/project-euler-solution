#include <iostream>
#include <algorithm>
#include <vector>

using namespace std;
using i64 = long long;

// Sum floor((a*i + b) / m) for 0 <= i < n.
i64 floorSum(int n, int m, int a, int b) {
    i64 total = 0;
    while (true) {
        total += 1LL * n * (n - 1) / 2 * (a / m) + 1LL * n * (b / m);
        a %= m;
        b %= m;
        int y = a * n + b;
        if (y < m) return total;
        n = y / m;
        b = y % m;
        int tmp = a;
        a = m;
        m = tmp;
    }
}

i64 solve(int limit) {
    if (limit < 6) return 0;
    int bound = limit / 3;
    vector<int> mu(bound + 1);
    mu[1] = 1;
    for (int d = 1; d <= bound; ++d)
        for (int i = 2 * d; i <= bound; i += d)
            mu[i] -= mu[d];

    for (int d = 1; d <= bound; ++d) mu[d] += mu[d - 1];

    i64 total = 0;
    for (int t = 2; t <= bound; ++t) {
        int cap = limit / t;
        for (int g = 2; 3 * g <= 2 * cap; ++g) {
            // Group consecutive k with the same upper bound on d.
            for (int high = g / 2; high > 0; ) {
                int d = cap / (2 * g - high);
                if (d == 0) break;
                int low = max(1, 2 * g - cap / d);
                if (mu[d] != 0)
                    total += mu[d] * floorSum(high - low + 1, g, t, g * (t / 2 + 1) - high * t);
                high = low - 1;
            }
        }
    }
    return total;
}

int main() {
    cout << solve(100000) << '\n';
}
