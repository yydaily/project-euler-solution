#include <iostream>
#include <algorithm>
#include <vector>

using namespace std;
using i64 = long long;

i64 solve(int limit) {
    int bound = limit / 3;
    vector<int> mu(bound + 1);
    mu[1] = 1;
    for (int d = 1; d <= bound; ++d)
        for (int i = 2 * d; i <= bound; i += d)
            mu[i] -= mu[d];

    i64 total = 0;
    for (int t = 2; t <= bound; ++t) {
        for (int d = 1; d * t <= bound; ++d) {
            if (mu[d] == 0)
                continue;
            int budget = limit / (t * d);
            i64 ways = 0;
            for (int g = 2; 3 * g <= 2 * budget; ++g) {
                int low = max(1, 2 * g - budget);
                // Count pairs k*t <= g*x by scanning the shorter axis.
                if (t < g) {
                    for (int x = 1; x <= t / 2; ++x)
                        ways += max(0, g * x / t - low + 1);
                } else {
                    for (int k = low; k <= g / 2; ++k)
                        ways += t / 2 + 1 - (k * t + g - 1) / g;
                }
            }
            total += mu[d] * ways;
        }
    }
    return total;
}

int main() {
    cout << solve(100000) << '\n';
}
