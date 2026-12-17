#include <iostream>
#include <numeric>
#include <set>
#include <unordered_set>
#include <vector>

int main() {
    constexpr int limit = 120000;
    // An edge u < v requires u^2 + uv + v^2 to be a square.
    std::vector<std::unordered_set<int>> edges(limit);
    for (int m = 2; m * m < 3 * limit; ++m) {
        for (int n = 1; n < m && m * (m + 2 * n) < 3 * limit; ++n) {
            int u = m * m - n * n, v = n * (2 * m + n);
            if (u >= v || std::gcd(m, n) != 1)
                continue;
            int factor = std::gcd(u, v); // Either 1 or 3.
            u /= factor;
            v /= factor;
            for (int k = 1; k * (u + v) < limit; ++k)
                edges[k * u].insert(k * v);
        }
    }

    std::set<int> sums;
    for (int p = 1; p < limit; ++p)
        for (int q : edges[p])
            for (int r : edges[q])
                if (p + q + r <= limit && edges[p].count(r))
                    sums.insert(p + q + r);
    std::cout << std::accumulate(sums.begin(), sums.end(), 0LL) << '\n';
}
