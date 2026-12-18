#include <iostream>
#include <cmath>

using namespace std;
using i64 = long long;

i64 solve(int limit) {
    double threshold = limit * log(10.0);
    i64 total = 0;
    for (int p = 1; 2 * p < limit; ++p) {
        for (int k = 1; 2 * p + k <= limit && (k - 1) * (k - 1) < 4 * p; ++k) {
            int q = p + k;
            // Rationalize 1 - (sqrt(q) - sqrt(p))^2 near the boundary.
            double gap = (4 * p - (k - 1) * (k - 1)) / (2 * sqrt(p * q) + p + q - 1);
            total += (i64) ceil(threshold / -log1p(-gap));
        }
    }
    return total;
}

int main() {
    cout << solve(2011) << '\n';
}
