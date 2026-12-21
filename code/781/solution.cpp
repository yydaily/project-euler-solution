#include <iostream>
#include <vector>
#include <iomanip>

long long solve(int n) {
    if (n % 2 != 0) return 0;
    const long long mod = 1000000007;
    int m = n/2;
    std::vector<long long> a(m+1), f(m+1), inv(m+1);
    a[0] = f[0] = 1;
    long long even = 1, odd = 0, scale = 1;
    for (int i = 1; i <= m; ++i) {
        inv[i] = i == 1 ? 1 : mod - mod/i * inv[(int)(mod%i)] % mod;
        even = (2*i-1)*(even+odd) % mod;
        odd = 2*i*(even+odd) % mod;
        scale = scale*inv[i] % mod * ((mod+1)/2) % mod;
        a[i] = even*scale % mod;
        long long sum = 0;
        for (int j = 1; j <= i; ++j) {
            sum += a[j]*f[i-j];
            if (j % 8 == 0) sum %= mod;
        }
        f[i] = ((even+odd)*scale % mod + mod - sum%mod) % mod;
    }
    return f[m];
}

int main() {
    std::cout << solve(50000) << '\n';
}
