#include <cmath>
#include <iostream>
#include <numeric>
#include <vector>

int square_count(int root) {
    std::vector<bool> valid(root + 1, true);
    for (int k : {1, 2, 3, 7}) {
        // Reduced denominators of rational points on X^2 + kY^2 = 1.
        std::vector<bool> seen(root + 1);
        int bound = 2 * k * root;
        for (int v = 1; k * v * v <= bound; ++v) {
            int kvv = k * v * v;
            for (int u = 1; u * u + kvv <= bound; ++u) {
                if (u * u == kvv || std::gcd(u, v) != 1) continue;
                int den = u * u + kvv;
                int step = den / std::gcd(den, std::gcd(u * u - kvv, 2 * u * v));
                if (step <= root && !seen[step]) {
                    for (int i = step; i <= root; i += step) seen[i] = true;
                }
            }
        }
        for (int i = 1; i <= root; ++i) valid[i] = valid[i] && seen[i];
    }
    int count = 0;
    for (int i = 1; i <= root; ++i) count += valid[i];
    return count;
}

int solve(int limit) {
    int root = std::sqrt(limit);
    int total = square_count(root);
    std::vector<bool> composite(root + 1);
    std::vector<int> factors;
    for (int p = 2; p <= root; ++p) {
        if (composite[p]) continue;
        for (int i = p * p; i <= root; i += p) composite[i] = true;
        if (168 % p == 0) continue;
        int r = p % 168;
        factors.push_back(r == 1 || r == 25 || r == 121 ? p * p : p);
    }
    for (int r : {1, 25, 121}) {
        if (r > limit) continue;
        int size = (limit - r) / 168 + 1;
        std::vector<bool> keep(size, true);
        for (long long step : factors) {
            // Find the first multiple in this residue class, then cross off every step-th index.
            long long first = step;
            while (first % 168 != r) first += step;
            for (long long i = first / 168; i < size; i += step) keep[i] = false;
        }
        if (r == 1) keep[0] = false;
        // Count entire intervals where floor(sqrt(limit / d)) equals t.
        int end = size;
        for (int t = 1; end > 0; ++t) {
            int cutoff = limit / (t + 1) / (t + 1);
            int start = (cutoff + 168 - r) / 168;
            int count = 0;
            for (int i = start; i < end; ++i) count += keep[i];
            total += t * count;
            end = start;
        }
    }
    return total;
}

int main() {
    std::cout << solve(2'000'000'000) << '\n';
}
