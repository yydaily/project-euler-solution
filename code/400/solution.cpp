#include <algorithm>
#include <iostream>
#include <vector>

long long winning(int n) {
    if (n <= 1) return 0;
    const long long mod = 1000000000000000000LL;
    std::vector<int> g(n + 1);
    g[1] = 1;
    int size = 2;
    for (int k = 2; k <= n; ++k) {
        g[k] = 1 + (g[k - 1] ^ g[k - 2]);
        while (size <= g[k]) size *= 2;
    }

    // The lowest bit on which target and Grundy value differ never changes.
    if (g[n] == 1) return 0;
    int diff = g[n] ^ 1, bit = diff & -diff;
    int stride = 2 * bit;
    size /= stride;
    std::vector<long long> current(size), below(size), next(size);
    current[0] = 1;
    long long total = 0;
    for (int k = n; k >= 2; --k) {
        // Only a zero remainder allows a root cut and borrows on subtraction.
        int skip = (g[k] % stride == bit);
        if (skip) total = (total + current[0]) % mod;
        int left = g[k - 1] / stride, right = g[k - 2] / stride;
        for (int i = skip; i < size; ++i) {
            if (current[i] == 0) continue;
            int a = (i - skip) ^ right;
            int b = (i - skip) ^ left;
            below[a] = (below[a] + current[i]) % mod;
            next[b] = current[i];
        }
        current.swap(below);
        below.swap(next);
        std::fill(next.begin(), next.end(), 0);
    }
    if (g[1] % stride == bit) total = (total + current[0]) % mod;
    return total;
}

int main() {
    std::cout << winning(10000) << '\n';
}
