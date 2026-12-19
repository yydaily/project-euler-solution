#include <iostream>
#include <vector>
#include <cstdlib>

long long solve(int n) {
    // Index absolute coordinate pairs by the product.
    std::vector<std::vector<int>> left(n+2), right(n+2);
    std::vector<int> count(n+2);
    for (int u = 0; u <= n; ++u) {
        for (int v = 0; v <= n && u*v <= n+1; ++v) {
            int d = u*v;
            left[d].push_back(u);
            right[d].push_back(v);
            ++count[d];
        }
    }
    long long total = 2;  // zero and identity
    for (int a = -n; a <= 0; ++a) {
        for (int b = a; b <= (1-a)/2; ++b) {
            int c = 1-a-b;
            if (c > n+1) continue;
            int ranks = (c <= n ? 1 : 0) + (a >= 1-n ? 1 : 0);
            int ways = ranks * (a == b || b == c ? 3 : 6);
            int d = std::abs(b);
            for (int i = 0; i < count[-a]; ++i) {
                int x = left[-a][i], u = right[-a][i];
                for (int j = 0; j < count[d]; ++j) {
                    int y = left[d][j], v = right[d][j];
                    if (x*v > n || y*u > n) continue;
                    int weight = ways * (x+u == 0 ? 1 : 2) * (y+v == 0 ? 1 : 2);
                    for (int k = 0; k < count[c]; ++k) {
                        int z = left[c][k], w = right[c][k];
                        if (x*w <= n && y*w <= n && z*u <= n && z*v <= n)
                            total += weight;
                    }
                }
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(200) << '\n';
}
