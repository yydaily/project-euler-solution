#include <iostream>
#include <vector>
#include <algorithm>
using I = long long;
const I MOD = 1000000007;

I tri(I n) {
    I x = n % MOD;
    return x * (x + 1) / 2 % MOD;
}

I squares(I n) {
    return tri(n) * (2 * (n % MOD) + 1) % MOD * 333333336 % MOD;
}

// Three adjacent entries hold the weighted totient sums of degrees 0, 1, 2.
I solve(I m, I n) {
    int b = 15000000;
    int mid = b + (int)(m / (b + 1));
    int size = 3 * (mid + (int)(n / (b + 1)) + 1);
    std::vector<int> f(size);
    for (int i = 1; i <= b; ++i) f[3*i] = i;
    for (int p = 2; p <= b; ++p) {
        if (f[3*p] == p) {
            for (int j = 3*p; j <= 3*b; j += 3*p) f[j] -= f[j] / p;
        }
    }
    for (int i = 1; i <= b; ++i) {
        I term = f[3*i];
        for (int j = 3*i; j < 3*i+3; ++j) {
            f[j] = (int)((f[j-3] + term) % MOD);
            term = term * i % MOD;
        }
    }
    for (int side = 0; side < 2; ++side) {
        I base = side == 0 ? m : n;
        int offset = side == 0 ? b : mid;
        for (int i = (int)(base / (b + 1)); i > 0; --i) {
            I t = base / i;
            I a = tri(t), c = squares(t), e = a * a % MOD;
            I prev1 = 1, prev2 = 1;
            for (I l = 2; l <= t; ) {
                I q = t / l, r = t / q;
                int j = 3 * (int)(q <= b ? q : offset + i*l);
                I s1 = tri(r), s2 = squares(r);
                a = (a - (r-l+1) % MOD * f[j]) % MOD;
                c = (c - (s1-prev1) * f[j+1]) % MOD;
                e = (e - (s2-prev2) * f[j+2]) % MOD;
                l = r + 1;
                prev1 = s1;
                prev2 = s2;
            }
            int pos = 3 * (offset + i);
            f[pos] = (int)((a + MOD) % MOD);
            f[pos+1] = (int)((c + MOD) % MOD);
            f[pos+2] = (int)((e + MOD) % MOD);
        }
    }

    I x = m % MOD * tri(m-1) % MOD - squares(m-1);
    I y = n % MOD * tri(n-1) % MOD - squares(n-1);
    I ans = (x*y + x*tri(n-1) + y*tri(m-1)) % MOD;
    int prev = 0;
    for (I l = 1; l <= m && l <= n; ) {
        I u = m / l, v = n / l;
        I r = std::min(m / u, n / v);
        int j = 3 * (int)(r <= b ? r : (r == m / u ? b + u : mid + v));
        I a = m % MOD * (u % MOD) % MOD, c = n % MOD * (v % MOD) % MOD;
        I d = tri(u), e = tri(v);
        ans -= a*c % MOD * (f[j] - f[prev]);
        ans += (a*e + c*d) % MOD * (f[j+1] - f[prev+1]);
        ans -= d*e % MOD * (f[j+2] - f[prev+2]);
        ans %= MOD;
        l = r + 1;
        prev = j;
    }
    return (ans + MOD) % MOD;
}

int main() {
    std::cout << solve(123400000000, 234500000000) << '\n';
}
