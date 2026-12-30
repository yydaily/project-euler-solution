#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>
using namespace std;
using i64 = long long;

i64 root(i64 n) {
    i64 r = sqrt((double)n);
    if (r * r > n) --r;
    if ((r + 1) * (r + 1) <= n) ++r;
    return r;
}

i64 solve(i64 limit) {
    int split = min(16000LL, limit / 3), cap = min(12000000LL, limit / 3);
    vector<int> freeCount(cap + 1, 1);
    freeCount[0] = 0;
    for (int d = 2; d * d <= cap; ++d)
        for (int i = d*d; i <= cap; i += d*d) freeCount[i] = 0;
    for (int i = 1; i <= cap; ++i) freeCount[i] += freeCount[i-1];

    // For larger arguments count squarefree scales by Mobius inversion.
    int m = root(limit / 3);
    vector<signed char> mu(m + 1, 1);
    vector<bool> composite(m + 1);
    for (i64 p = 2; p <= m; ++p) {
        if (composite[p]) continue;
        for (int i = p; i <= m; i += p) {
            mu[i] = -mu[i];
            if (i > p) composite[i] = true;
        }
        for (i64 i = p*p; i <= m; i += p*p) mu[i] = 0;
    }
    vector<int> prefix(m + 1);
    for (int i = 1; i <= m; ++i) prefix[i] = prefix[i-1] + mu[i];
    auto squarefree = [&](i64 u) -> i64 {
        if (u <= cap) return freeCount[u];
        // Count pairs d^2*j <= u directly for small d and by j for the rest.
        i64 cut = (i64)cbrt((double)u);
        i64 count = 0;
        for (i64 d = 1; d <= cut; ++d)
            if (mu[d]) count += mu[d] * (u / (d*d));
        i64 last = u / ((cut + 1) * (cut + 1));
        for (i64 j = 1; j <= last; ++j)
            count += prefix[root(u / j)] - prefix[cut];
        return count;
    };

    // Sides are s*x^2, s*x*(x+h), s*(x+h)^2. Strict triangle inequality.
    vector<int> low(root(limit / 13) + 1);
    for (i64 h = 0; h < (i64)low.size(); ++h)
        low[h] = (h + root(5*h*h)) / 2 + 1;

    i64 total = 0;
    for (int s = 1; s <= split; ++s) {
        if (freeCount[s] == freeCount[s-1]) continue;
        i64 bound = limit / s;
        for (i64 h = 0; 13*h*h <= bound; ++h) {
            i64 high = (root(12*bound - 3*h*h) - 3*h) / 6;
            total += max(0LL, high - low[h] + 1);
        }
    }

    // Above the split, enumerate pairs and count all eligible scales at once.
    i64 bound = limit / (split + 1);
    for (i64 h = 0; 13*h*h <= bound; ++h) {
        i64 high = (root(12*bound - 3*h*h) - 3*h) / 6;
        for (i64 x = low[h]; x <= high; ++x) {
            i64 q = 3*x*(x+h) + h*h;
            total += squarefree(limit / q) - freeCount[split];
        }
    }
    return total;
}

int main() {
    cout << solve(25000000000000LL) << '\n';
}
