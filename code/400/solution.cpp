#include <algorithm>
#include <iostream>
#include <vector>

long long winning(int n) {
    const long long mod = 1000000000000000000LL;
    std::vector<int> g(n + 1);
    g[1] = 1;
    int size = 2;
    for (int k = 2; k <= n; ++k) {
        g[k] = 1 + (g[k - 1] ^ g[k - 2]);
        while (size <= g[k]) size *= 2;
    }

    std::vector<long long> current(size);
    std::vector<long long> below(size);
    std::vector<long long> next(size);
    current[1] = 1;
    long long total = 0;
    for (int k = n; k >= 2; --k) {
        // Target zero means cutting the root of this subtree.
        total = (total + current[0]) % mod;
        for (int t = 1; t < size; ++t) {
            if (current[t] == 0) continue;
            int a = (t - 1) ^ g[k - 2];
            int b = (t - 1) ^ g[k - 1];
            below[a] = (below[a] + current[t]) % mod;
            next[b] = current[t];
        }
        current.swap(below);
        below.swap(next);
        std::fill(next.begin(), next.end(), 0);
    }
    return (total + current[0]) % mod;
}

int main() {
    std::cout << winning(10000) << '\n';
}
