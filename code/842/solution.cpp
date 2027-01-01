#include <iostream>
#include <map>
#include <vector>
using Int = long long;
constexpr Int mod = 1000000007;

bool prime(int p) {
    for (int d = 2; d*d <= p; ++d)
        if (p%d == 0) return false;
    return true;
}

Int total(int n) {
    int p = n+1;
    while (p <= 32 || !prime(p)) p += n;
    std::vector<int> inv(p);
    inv[1] = 1;
    for (int i = 2; i < p; ++i) inv[i] = p - (p/i)*inv[p%i]%p;

    std::vector<std::vector<int>> roots;
    for (int x = 2; x < p; ++x) {
        // Inverse roots give the same grouping of chords.
        if (x >= inv[x]) continue;
        std::vector<int> z(n);
        z[0] = 1;
        int order = 1, v = x;
        while (order < n && v != 1) {
            z[order++] = v;
            v = v*x%p;
        }
        if (order == n && v == 1) roots.push_back(z);
    }

    std::vector<Int> hits(n+1);
    for (int d = 2; d <= n/2; ++d) {
        int r = int(roots.size());
        std::vector<std::vector<int>> f(n, std::vector<int>(r));
        for (int t = 0; t < r; ++t) {
            const auto& z = roots[t];
            for (int i = 1; i < n; ++i)
                if (i != d) f[i][t] = (1+p-z[i])*inv[(z[d]+p-z[i])%p]%p;
        }
        std::map<std::vector<int>, int> groups;
        for (int i = 1; i < d; ++i) {
            for (int j = d+1; j < n; ++j) {
                std::vector<int> key(r);
                for (int t = 0; t < r; ++t) key[t] = f[i][t]*f[j][t]%p;
                ++groups[key];
            }
        }
        for (const auto& entry : groups) hits[entry.second+1] += 2*d == n ? n/2 : n;
    }

    std::vector<Int> fact(n);
    fact[0] = 1;
    for (int i = 1; i < n; ++i) fact[i] = fact[i-1]*i%mod;
    Int result = 0;
    for (int k = 2; k <= n/2; ++k) {
        Int choose = k, weight = 0;
        for (int s = 2; s <= k; ++s) {
            choose = choose*(k-s+1)/s;
            Int ways = (1LL << (s-1))*fact[n-s-1]%mod;
            Int term = ways*choose%mod*(s-1)%mod;
            weight += s%2 == 0 ? term : -term;
        }
        result = (result + (hits[k]/k)*(weight%mod))%mod;
    }
    return (result+mod)%mod;
}

Int solve() {
    Int answer = 0;
    for (int n = 3; n <= 60; ++n) answer += total(n);
    return answer%mod;
}

int main() {
    std::cout << solve() << '\n';
}
