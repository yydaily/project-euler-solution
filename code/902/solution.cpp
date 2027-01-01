#include <iostream>
#include <algorithm>
#include <numeric>
#include <vector>
using Int = long long;
constexpr Int mod = 1000000007;

Int solve(int m) {
    int n = m*(m+1)/2;
    std::vector<int> pos(n);
    std::vector<Int> fact(n+1, 1), inv(n+1, 1);
    for (int i = 1; i <= n; ++i) {
        pos[(int)(mod*i % n)] = i-1;
        fact[i] = fact[i-1]*i % mod;
        if (i > 1) inv[i] = mod - mod/i * inv[(int)(mod%i)] % mod;
    }
    std::vector<std::vector<int>> order(m+1);
    for (int a = 1; a <= m; ++a) {
        int u = a*(a-1)/2;
        for (int i = 0; i < a; ++i) order[a].push_back(i);
        std::sort(order[a].begin(), order[a].end(),
                  [&](int i, int j) { return pos[u+i] < pos[u+j]; });
    }
    Int total = fact[m];
    for (int a = 1; a <= m; ++a) {
        int u = a*(a-1)/2;
        for (int b = 1; b <= m; ++b) {
            int v = b*(b-1)/2, g = std::gcd(a,b);
            std::vector<int> seen(g), wins(g);
            std::vector<Int> weights(g);
            int j = 0;
            for (int i : order[a]) {
                int x = pos[u+i];
                // Count strictly smaller labels in each right index class.
                while (j < b && pos[v+order[b][j]] < x) {
                    ++seen[order[b][j]%g];
                    ++j;
                }
                for (int r = 0; r < g; ++r) {
                    int d = (i+g-r)%g;
                    if (a == b && d == 0) continue;
                    wins[d] += seen[r];
                    weights[d] += (b/g-seen[r])*fact[n-1-x];
                }
            }
            Int subtotal = 0;
            for (int d = 0; d < g; ++d) subtotal += wins[d]*weights[d];
            Int times = fact[m]*g % mod * inv[a] % mod * inv[b] % mod;
            total = (total + subtotal % mod * times) % mod;
        }
    }
    return total;
}

int main() {
    std::cout << solve(100) << '\n';
}
