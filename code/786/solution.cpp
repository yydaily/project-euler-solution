#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

long long triangle(long long t, int b) {
    long long total = 0;
    for (int x = 1; x <= 5 && 9*x <= t; ++x) {
        long long count = (t-9*x)/45+1;
        total += count*((t-9*x)/b) - (45/b)*(count*(count-1)/2);
    }
    return total;
}

long long sector(long long t, long long bound, const std::vector<long long>& small, const std::vector<long long>& large) {
    long long total = triangle(t,5) - triangle(t,15);
    int r = (int)std::sqrt((double)t);
    for (int d = 2; d <= r; ++d) {
        if (d%3 == 0) continue;
        int q = (int)(t/d);
        total -= q < (int)small.size() ? small[q] : large[(int)(bound/q)];
    }
    for (int q = 14; q <= t/(r+1); ++q) {
        long long hi = t/q, lo = t/(q+1);
        total -= (hi-hi/3-lo+lo/3)*small[q];
    }
    return total;
}

long long solve(long long n) {
    long long bound = 3*(n+2)/2;
    int r = (int)std::sqrt((double)bound);
    std::vector<long long> small(r+1), large(r+1);
    // Sieve exact values of 9*x + 5*y, then form prefix counts.
    long long previous = 0;
    for (int t = 14; t <= r; ++t) {
        if (t % 3 == 0) continue;
        long long count = triangle(t,5) - triangle(t,15);
        small[t] += count - previous;
        previous = count;
        for (int d = 2; d*t <= r; ++d)
            if (d % 3 != 0) small[d*t] -= small[t];
    }
    for (int t = 14; t <= r; ++t) small[t] += small[t-1];
    for (int i = r; i >= 1; --i)
        if (i % 3 != 0) large[i] = sector(bound/i,bound,small,large);
    return 4*large[1]+2;
}

int main() {
    std::cout << solve(1000000000) << '\n';
}
