#include <iostream>
#include <vector>
#include <cmath>
#include <algorithm>

long long triples(long long x) {
    long long total = 0, b = 1;
    for (; b * b * b <= x; ++b) {
        long long q = x / b, s = (long long) std::sqrt(q);
        for (long long a = b; a <= s; ++a)
            total += ((q / a + 1) / 2) * (a >= 2 * b ? 2 : 1);
        long long cut = std::max(s, 2 * b - 1);
        for (long long t = 1; t <= s; t += 2) {
            long long top = q / t;
            total += top - s + (top > cut ? top - cut : 0);
        }
    }
    // For larger b, the odd factor t must be small.
    for (long long t = 1; t <= x / (b * b); t += 2) {
        long long q = x / t, s = (long long) std::sqrt(q);
        for (long long j = b; j <= s; ++j) {
            long long top = q / j;
            total += top - j + 1 + (top >= 2 * j ? top - 2 * j + 1 : 0);
        }
    }
    return total;
}

long long solve(long long n) {
    int r = (int) std::sqrt(n);
    std::vector<int> mu(r + 1, 1);

    for (int p = 3; p <= r; p += 2) {
        if (mu[p] != 1) continue;
        for (int j = p; j <= r; j += 2 * p) mu[j] *= -p;
        long long square = (long long) p * p;
        for (long long j = square; j <= r; j += 2 * square) mu[(int) j] = 0;
    }
    long long total = 0;
    for (long long k = 1; k <= r; k += 2) {
        if (mu[(int) k] == 0) continue;
        long long term = triples(n / (k * k));
        total += mu[(int) k] > 0 ? term : -term;
    }
    return total;
}

int main() {
    std::cout << solve(1000000000000LL) << '\n';
}
