#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>
#include <cmath>

long long solve(int n) {
    if (n < 2) return 0;
    int limit = std::min(n, 5*(int)std::sqrt(n)+1);
    std::vector<long long> small(limit+1), large(n/(limit+1)+1);
    for (int i = 1; i <= limit; ++i) {
        small[i] += (long long)i*i/8 - (long long)(i-1)*(i-1)/8;
        for (int j = 3*i; j <= limit; j += 2*i) small[j] -= small[i];
        small[i] += small[i-1];
    }
    for (int i = n/(limit+1); i > 0; --i) {
        int t = n/i, r = (int)std::sqrt(t);
        long long total = (long long)t*t/8;
        for (int d = 3; d <= r; d += 2) {
            int q = t/d;
            total -= q <= limit ? small[q] : large[i*d];
        }
        for (int q = 3; q <= t/(r+1); ++q)
            total -= ((t/q+1)/2 - (t/(q+1)+1)/2)*small[q];
        large[i] = total;
    }
    return 1 + 2*(n <= limit ? small[n] : large[1]);
}

int main() {
    std::cout << solve(1000000000) << '\n';
}
