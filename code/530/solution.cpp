#include <algorithm>
#include <iostream>
#include <vector>
#include <cmath>

long long pairs(long long x) {
    int root = (int)std::sqrt(x);
    long long total = 0;
    for (int i = 1; i <= root; ++i) total += x/i;
    return 2*total-(long long)root*root;
}

long long solve(long long n) {
    int root = (int)std::sqrt(n);
    int bound = std::min(root, (int)(4*std::cbrt(n)+0.5));
    std::vector<long long> small(bound+1);
    for (int i = 1; i <= bound; ++i) small[i] = i;
    for (int p = 2; p <= bound; ++p) {
        if (small[p] != p) continue;
        for (int j = p; j <= bound; j += p) small[j] -= small[j]/p;
    }
    for (int i = 1; i <= bound; ++i) small[i] += small[i-1];

    // large[x] is the totient prefix sum at floor(sqrt(n/x)).
    int limit = (int)(n/((long long)(bound+1)*(bound+1)));
    std::vector<long long> large(limit+1);
    for (int x = limit; x >= 1; --x) {
        int y = (int)std::sqrt(n/x);
        long long value = (long long)y*(y+1)/2;
        for (int i = 2; i <= y; ) {
            int q = y/i, end = y/q;
            long long prefix = q <= bound ? small[q] : large[x*i*i];
            value -= (end-i+1)*prefix;
            i = end+1;
        }
        large[x] = value;
    }

    long long total = 0, previous = 0;
    for (long long d = 1; d <= root; ) {
        long long x = n/(d*d);
        int right = (int)std::sqrt(n/x);
        long long current = right <= bound ? small[right] : large[(int)x];
        total += (current-previous)*pairs(x);
        previous = current;
        d = right+1;
    }
    return total;
}

int main() {
    std::cout << solve(1000000000000000LL) << '\n';
}
