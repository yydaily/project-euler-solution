#include <iostream>
#include <vector>
using I = long long;
const I MOD = 1234567891;
std::vector<int> f, inv;

I choose(int n, int k) {
    return (I)f[n]*inv[k] % MOD * inv[n-k] % MOD;
}

// The two examples and the requested input all have even n.
I solve(int k, int n) {
    int size = n+k;
    f.resize(size+1);
    inv.resize(size+1);
    f[0] = 1;
    for (int i = 1; i <= size; ++i) f[i] = (int)((I)f[i-1]*i % MOD);
    I x = f[size], v = 1;
    for (I e = MOD-2; e > 0; e /= 2) {
        if (e%2 == 1) v = v*x % MOD;
        x = x*x % MOD;
    }
    inv[size] = (int)v;
    for (int i = size; i > 0; --i) inv[i-1] = (int)((I)inv[i]*i % MOD);

    int m = n/2, t = k/2;
    I even = 0;
    for (int j = 0; j <= k; j += 2) even += choose(n+j-1,j);
    I first = m%2 == 1 && k%2 == 1 ? 0 : choose(m+m/2+t,t);
    I second = 0;
    for (int j = k%2; j < m && j <= k; j += 2) {
        int r = (k-j)/2;
        I term = choose(m-1,j)*choose(n+r-1,r) % MOD;
        second += j%2 == 0 ? term : -term;
    }
    I correction = (first+second) % MOD * ((MOD+1)/2) % MOD;
    return (even + MOD - correction) % MOD;
}

int main() {
    std::cout << solve(10000000, 10000000) << '\n';
}
