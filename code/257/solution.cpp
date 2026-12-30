#include <iostream>
#include <vector>

long long gcd(long long a, long long b) {
    return b == 0 ? a : gcd(b, a % b);
}

long long solve(long long limit) {
    long long count = limit / 3;  // Equilateral triangles.
    for (long long k = 1; k <= 2; ++k) {
        long long bound = k * (k + 1) * limit;
        for (long long n = 1; 2 * (k + 2) * n * n <= bound; ++n) {
            // Mark differences m - n sharing a prime factor with n.
            std::vector<char> blocked(n);
            long long remaining = n;
            for (long long p = 2; remaining > 1; ++p) {
                if (p * p > remaining) p = remaining;
                if (remaining % p != 0) continue;
                for (long long d = p; d < n; d += p) blocked[d] = 1;
                while (remaining % p == 0) remaining /= p;
            }
            // The reduction factor is constant within each residue class modulo 6.
            for (long long first = n + 1; first <= n + 6; ++first) {
                if (gcd(first, gcd(n, 6)) != 1) continue;
                long long common = gcd(first, k + 1);
                if (k == 2 && (first + n) % 2 == 0) common *= 2;
                long long cap = common * limit;
                for (long long m = first; m * m <= (k + 1) * n * n; m += 6) {
                    long long p = (m + n) * (m + (k + 1) * n);
                    if (p > cap) break;
                    if (!blocked[m - n]) count += cap / p;
                }
            }
        }
    }
    return count;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
