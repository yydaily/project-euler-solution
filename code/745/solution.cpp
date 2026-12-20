#include <iostream>
#include <vector>
#include <cmath>

long long solve(long long n) {
    const int bound = (int) std::sqrt(n);
    const long long mod = 1000000007;
    std::vector<long long> jordan(bound + 1);
    for (int d = 1; d <= bound; ++d) jordan[d] = (long long) d * d;
    for (int p = 2; p <= bound; ++p) {
        long long square = (long long) p * p;
        if (jordan[p] != square) continue;
        for (int j = p; j <= bound; j += p)
            jordan[j] -= jordan[j] / square;
    }
    long long total = 0;
    for (long long d = 1; d <= bound; ++d)
        total += jordan[(int) d] * (n / (d * d)) % mod;
    return total % mod;
}

int main() {
    std::cout << solve(100000000000000LL) << '\n';
}
