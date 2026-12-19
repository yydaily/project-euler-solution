#include <iostream>
#include <vector>

const long long MOD = 1000000007;
using Poly = std::vector<long long>;
Poly factor(int d) {
    Poly p(d+1);
    p[0] = 1;
    p[d] = MOD-1;
    return p;
}

Poly multiply(Poly a, Poly b) {
    int m = a.size(), n = b.size();
    Poly c(m+n-1);
    for (int i = 0; i < m; ++i)
        for (int j = 0; j < n; ++j)
            c[i+j] = (c[i+j]+a[i]*b[j]) % MOD;
    return c;
}

Poly parity(Poly a, int bit) {
    int n = a.size();
    Poly b((n+1-bit)/2);
    for (int i = bit; i < n; i += 2) b[i/2] = a[i];
    return b;
}

long long coefficient(Poly p, Poly q, int n) {
    while (n > 0) {
        Poly neg = q;
        for (int i = 1; i < int(q.size()); i += 2) neg[i] = MOD-q[i];
        p = parity(multiply(p, neg), n%2);
        q = parity(multiply(q, neg), 0);
        n /= 2;
    }
    return p[0];
}

long long solve(int n) {
    int terms[][4] = {{0,0,2,1}, {1,1,3,-1}, {3,5,1,1}};
    Poly base = multiply(factor(1), multiply(factor(2), factor(3)));
    base = multiply(base, base);
    long long ans = 0;
    for (auto &a : terms)
        for (auto &b : terms) {
            int index = n-a[1]-b[1];
            if (index < 0) continue;
            Poly p = multiply(factor(a[2]), factor(b[2]));
            Poly q = multiply(base, factor(4+a[0]+b[0]));
            ans += a[3]*b[3]*coefficient(p, q, index);
        }
    return (ans % MOD + MOD) % MOD;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
