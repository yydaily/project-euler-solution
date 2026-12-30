#include <iostream>
#include <cmath>
#include <vector>

using namespace std;
using i64 = long long;

i64 visible(int n) {
    if (n < 2) return n;
    // Sieve small totients, then turn them into prefix sums.
    int bound = (int) pow(n, 2.0 / 3);
    vector<i64> small(bound + 1);
    for (int k = 1; k <= bound; ++k) small[k] = k;
    for (int p = 2; p <= bound; ++p) {
        if (small[p] == p) {
            for (int k = p; k <= bound; k += p) small[k] -= small[k] / p;
        }
    }
    for (int k = 2; k <= bound; ++k) small[k] += small[k - 1];

    // large[d] stores F(n / d). Each dependency d*left is already known.
    vector<i64> large(n / (bound + 1) + 1);
    for (int d = n / (bound + 1); d > 0; --d) {
        int m = n / d;
        i64 total = 1LL * m * (m + 1) / 2;
        for (int left = 2; left <= m; ) {
            int q = m / left, right = m / q;
            i64 value = q <= bound ? small[q] : large[d * left];
            total -= (right - left + 1) * value;
            left = right + 1;
        }
        large[d] = total;
    }
    return large[1];
}

i64 hidden(int n) {
    return 6 * (1LL * n * (n + 1) / 2 - visible(n));
}

int main() {
    cout << hidden(100000000) << '\n';
}
