#include <iostream>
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
    Int total = fact[m];
    for (int a = 1; a <= m; ++a) {
        int u = a*(a-1)/2;
        for (int b = 1; b <= m; ++b) {
            int v = b*(b-1)/2, g = std::gcd(a,b);
            std::vector<int> wins(g);
            for (int i = 0; i < a; ++i)
                for (int j = 0; j < b; ++j)
                    if (pos[u+i] > pos[v+j]) ++wins[(i+b-j)%g];

            Int subtotal = 0;
            for (int i = 0; i < a; ++i) {
                int count = 0;
                for (int j = 0; j < b; ++j)
                    if (pos[u+i] < pos[v+j]) count += wins[(i+b-j)%g];
                subtotal += fact[n-1-pos[u+i]]*count;
            }
            Int times = fact[m]*g % mod * inv[a] % mod * inv[b] % mod;
            total = (total + subtotal % mod * times) % mod;
        }
    }
    return total;
}

int main() {
    std::cout << solve(100) << '\n';
}
