#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>
using namespace std;
using i64 = long long;

i64 solve(i64 limit) {
    int root = sqrt(limit);
    vector<int> mu(root + 1, 1);
    vector<bool> prime(root + 1, true);
    for (int p = 2; p <= root; ++p) {
        if (!prime[p]) continue;
        for (int i = p; i <= root; i += p) {
            mu[i] *= -1;
            if (i > p) prime[i] = false;
        }
        for (i64 i = 1LL * p * p; i <= root; i += 1LL * p * p) mu[i] = 0;
    }

    // Store the distinct floor quotients in increasing order.
    int end = root + limit / (root + 1) + 1;
    vector<i64> x(end), dp(end);
    for (int i = 1; i < end; ++i) {
        x[i] = i <= root ? i : limit / (end - i);
        for (i64 d = 1; d * d <= x[i]; ++d)
            if (mu[d]) dp[i] += mu[d] * (x[i] / (d * d));
    }

    // Append f to a nonempty tail whose factors are all at least f.
    for (int f = root; f >= 2; --f) {
        if (!mu[f]) continue;
        int start = lower_bound(x.begin(), x.end(), 1LL * f * f) - x.begin();
        for (int i = start; i < end; ++i) {
            i64 y = x[i] / f;
            int j = y <= root ? y : end - limit / y;
            dp[i] += dp[j] - dp[f - 1];
        }
    }
    return dp.back() - 1;  // Exclude the singleton 1.
}

int main() {
    cout << solve(10'000'000'000LL) << '\n';
}
