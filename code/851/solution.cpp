#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 1000000007;

// Coefficients for sigma_1 through sigma_11, in ascending powers of M.
const Int coeff[6][6] = {
    {24185, -725550, 5804400, -17413200, 20895840, -8358336},
    {604625, -7255500, 26119800, -34826400, 14925600},
    {1692950, -10157700, 17413200, -8706600},
    {1209250, -3627750, 2418500},
    {266035, -319242},
    {15925}
};

Int power(Int x, int e) {
    Int v = 1;
    for (; e > 0; e /= 2) {
        if (e%2 == 1) v = v*x%mod;
        x = x*x%mod;
    }
    return v;
}

Int solve(int n) {
    std::vector<Int> tau(n+1);
    std::vector<int> factor(n+1);
    tau[1] = 1;
    for (int r = 1; r < n; ++r) {
        int k = r+1, p = factor[k];
        if (p != 0) {
            int m = k/p;
            Int value = tau[p]*tau[m];
            if (m%p == 0) value -= power(p,11)*tau[m/p];
            tau[k] = (value%mod+mod)%mod;
            continue;
        }
        for (int j = k*k; j <= n; j += k) factor[j] = k;
        Int total = 0;
        for (int j = 1, t = 1; t <= r; ++j, t += j) {
            Int term = (9*t-r)*(2*j+1)*tau[r+1-t];
            total += j%2 == 1 ? -term : term;
        }
        tau[r+1] = (total%mod+mod)%mod*power(r,1000000005)%mod;
    }
    Int sigma[] = {1,1,1,1,1,1};
    Int m = 1, delta = 1;
    for (int p = 2; p <= n; ++p) {
        if (factor[p] != 0) continue;
        int e = 0;
        for (int q = n/p; q > 0; q /= p) e += q;
        m = m*power(p,e)%mod;
        for (int i = 0; i < 6; ++i) {
            Int base = power(p,2*i+1), s = 1;
            for (int j = 0; j < e; ++j) s = (s*base+1)%mod;
            sigma[i] = sigma[i]*s%mod;
        }
        Int a = 0, b = 1, p11 = power(p,11);
        for (int j = 0; j < e; ++j) {
            Int next = ((tau[p]*b-p11*a)%mod+mod)%mod;
            a = b;
            b = next;
        }
        delta = delta*b%mod;
    }
    Int total = -32*delta;
    for (int i = 0; i < 6; ++i) {
        Int v = 0;
        for (int j = 5-i; j >= 0; --j) v = (v*m+coeff[i][j])%mod;
        total += sigma[i]*v%mod;
    }
    return (total%mod+mod)%mod*power(501500160,1000000005)%mod;
}

int main() {
    std::cout << solve(10000) << '\n';
}
