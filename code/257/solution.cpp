#include <iostream>

long long gcd(long long a, long long b) {
    return b == 0 ? a : gcd(b, a % b);
}

long long solve(long long limit) {
    long long count = limit / 3;  // Equilateral triangles.
    for (long long k = 1; k <= 2; ++k) {
        long long bound = k * (k + 1) * limit;
        for (long long n = 1; 2 * (k + 2) * n * n <= bound; ++n) {
            for (long long m = n + 1; m * m <= (k + 1) * n * n; ++m) {
                long long p = (m + n) * (m + (k + 1) * n);
                if (p > bound) break;
                if (gcd(m, n) != 1) continue;
                long long common = gcd(m, k + 1);
                if (k == 2 && (m + n) % 2 == 0) common *= 2;
                count += limit / (p / common);
            }
        }
    }
    return count;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
