#include <iostream>
#include <vector>
#include <cmath>

long long solve(long long m) {
    const long long mod = 1000000007;
    long long total = m * (m-1) % mod * (m-2) % mod * 166666668 % mod;
    total += 3 * (m-1) * (m-2);
    for (long long i = 1; 4*i*i <= m; ++i) {
        for (long long j = i; j <= m / (4*i); ++j) {
            long long square = 4*i*(i+1)*j*(j+1);
            long long root = (long long) std::sqrt(square);
            if (root * root > square) --root;
            long long left = m - (2*i*j + i + j + 1) - root;
            if (left < 0) break;
            long long ways = 2 * left + (root * root == square ? 1 : 0);
            total += (i == j ? 3 : 6) * ways;
        }
    }
    return total % mod;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
