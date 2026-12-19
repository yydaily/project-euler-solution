#include <iostream>
#include <vector>

long long solve(int root) {
    long long n = (long long)root*root;
    std::vector<long long> small(root+1), large(root+1);
    for (int i = 1; i <= root; ++i) {
        small[i] = i-1;
        large[i] = n/i-1;
    }
    for (int p = 2; p <= root; ++p) {
        if (small[p] == small[p-1]) continue;
        long long before = small[p-1], square = (long long)p*p;
        for (int i = 1; i <= root && i <= n/square; ++i) {
            long long j = (long long)i*p;
            large[i] -= (j <= root ? large[(int)j] : small[(int)(n/j)])-before;
        }
        for (int i = root; i >= square; --i) small[i] -= small[i/p]-before;
    }
    long long total = n;
    for (int i = 1; i <= root; ++i) total -= large[i]-small[i-1];
    return total;
}

int main() {
    std::cout << solve(100000) << '\n';
}
