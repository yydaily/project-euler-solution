#include <cmath>
#include <iostream>
#include <vector>

int main() {
    constexpr long long radius = 1053779;
    int limit = static_cast<int>(std::sqrt(12 * radius * radius));
    int root = static_cast<int>(std::sqrt(limit));
    std::vector<int> mu(root + 1);
    mu[1] = 1;
    for (int d = 1; d <= root; ++d) {
        for (int k = 2 * d; k <= root; k += d) mu[k] -= mu[d];
    }

    // Apply inclusion-exclusion to the common divisor d of u = d*i, v = d*j.
    long long total = 0;
    for (int d = 1; d <= root; ++d) {
        if (!mu[d]) continue;
        int bound = limit / (d * d);
        long long subtotal = 0;
        for (int i = 1; i * i <= bound; ++i) {
            int maximum = bound / i;
            for (int lo = i + 1; lo <= maximum;) {
                // All j in this block allow the same upper bound on the scale.
                int q = maximum / lo, hi = maximum / q;
                int size = hi - lo + 1;
                int same = d % 3 == 0 ? size : (hi - i) / 3 - (lo - 1 - i) / 3;
                subtotal += same * q + (size - same) * (q / 3);
                lo = hi + 1;
            }
        }
        total += mu[d] * subtotal;
    }
    std::cout << total << '\n';
}
