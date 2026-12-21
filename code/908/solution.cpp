#include <iostream>
#include <algorithm>
#include <vector>
using Int = long long;
constexpr Int mod = 1111211113;

Int solve(int n) {
    int bound = 160*n;
    std::vector<int> prime(bound+1);
    for (int p = 2; p <= bound; ++p)
        if (prime[p] == 0)
            for (int j = p; j <= bound; j += p) prime[j] = p;
    std::vector<Int> mu(n+1), inv(n+1), weight(n+1);
    mu[1] = inv[1] = 1;
    for (int i = 2; i <= n; ++i) {
        int p = prime[i];
        mu[i] = i/p % p == 0 ? 0 : -mu[i/p];
        inv[i] = mod - mod/i * inv[(int)(mod%i)] % mod;
    }
    for (int i = 2; i <= n; ++i) mu[i] += mu[i-1];
    for (int i = 1; i <= n; ++i) weight[i] = mu[n/i];

    Int total = 0;
    for (int s = 1; s <= bound; ++s) {
        int x = s, required = 1;
        while (x > 1) {
            int p = prime[x], power = 1;
            while (x % p == 0) {
                x /= p;
                power *= p;
            }
            if (p == 2) required *= power;
            else {
                int count = 1;
                while (power > 1) {
                    count += (power - power/p)/2;
                    power = power/p/p;
                }
                required *= count;
            }
        }
        if (required > n) continue;
        Int ways = 1, subtotal = weight[required];
        for (int i = 1; i <= std::min(s,n)-required; ++i) {
            ways = ways*(s-required-i+1) % mod * inv[i] % mod;
            subtotal += ways*weight[required+i];
        }
        total = (total + subtotal) % mod;
    }
    return (total + mod) % mod;
}

int main() {
    std::cout << solve(10000) << '\n';
}
