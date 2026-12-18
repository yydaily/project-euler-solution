#include <cmath>
#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 100000000 - 1;
    const int root = static_cast<int>(std::sqrt(limit));
    // small[v] counts up to v, large[i] counts up to floor(limit/i).
    std::vector<int> small(root + 1), large(root + 1);
    for (int i = 1; i <= root; ++i) {
        small[i] = i - 1;
        large[i] = limit / i - 1;
    }
    for (int p = 2; p <= root; ++p) {
        if (small[p] == small[p - 1]) continue;
        int before = small[p - 1];
        // Update in descending order of the bound to read the previous counts.
        for (int i = 1; i <= root && limit / i >= p * p; ++i) {
            int v = limit / (i * p);
            large[i] -= (v <= root ? small[v] : large[i * p]) - before;
        }
        for (int v = root; v >= p * p; --v) small[v] -= small[v / p] - before;
    }

    int total = 0;
    for (int p = 2; p <= root; ++p) {
        // Count prime partners q with p <= q <= floor(limit/p).
        if (small[p] > small[p - 1]) total += large[p] - small[p - 1];
    }
    std::cout << total << '\n';
}
