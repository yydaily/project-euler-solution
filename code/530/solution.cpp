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
    std::vector<int> phi(root+1);
    for (int i = 1; i <= root; ++i) phi[i] = i;
    for (int p = 2; p <= root; ++p) {
        if (phi[p] != p) continue;
        for (int i = p; i <= root; i += p) phi[i] -= phi[i]/p;
    }
    long long total = 0, last = 0, count = 0;
    for (int d = 1; d <= root; ++d) {
        long long x = n/((long long)d*d);
        if (x != last) {
            last = x;
            count = pairs(x);
        }
        total += phi[d]*count;
    }
    return total;
}

int main() {
    std::cout << solve(1000000000000000LL) << '\n';
}
