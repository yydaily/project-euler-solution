#include <iostream>
#include <algorithm>
#include <vector>
using Int = long long;
constexpr Int mod = 1111211113;

Int visit(int n, int s, int r, int start, const std::vector<int>& primes,
          const std::vector<Int>& weight, const std::vector<Int>& inv) {
    Int ways = 1, subtotal = weight[r];
    for (int i = 1; i <= std::min(s,n)-r; ++i) {
        ways = ways*(s-r-i+1) % mod;
        subtotal += ways*inv[i] % mod * weight[r+i];
    }
    Int total = subtotal % mod;
    int limit = n/r;
    for (int j = start; j < (int)primes.size(); ++j) {
        int p = primes[j], power = p;
        int prev = 1, count = p == 2 ? 2 : (p+1)/2;
        if (count > limit) break;
        while (count <= limit) {
            total += visit(n,s*power,r*count,j+1,primes,weight,inv);
            int next = p == 2 ? 2*count : prev + power*(p-1)/2;
            prev = count;
            count = next;
            power *= p;
        }
    }
    return total % mod;
}

Int solve(int n) {
    int bound = 2*n;
    std::vector<int> primes;
    std::vector<int> prime(bound+1);
    for (int p = 2; p <= bound; ++p)
        if (prime[p] == 0) {
            primes.push_back(p);
            for (int j = p; j <= bound; j += p) prime[j] = p;
        }
    std::vector<Int> mu(n+1), inv(n+1), weight(n+1);
    mu[1] = inv[1] = 1;
    for (int i = 2; i <= n; ++i) {
        int p = prime[i];
        mu[i] = i/p % p == 0 ? 0 : -mu[i/p];
        inv[i] = mod - mod/i * inv[(int)(mod%i)] % mod;
    }
    for (int i = 2; i <= n; ++i) {
        mu[i] += mu[i-1];
        inv[i] = inv[i]*inv[i-1] % mod;
    }
    for (int i = 1; i <= n; ++i) weight[i] = mu[n/i];

    return (visit(n,1,1,0,primes,weight,inv) + mod) % mod;
}

int main() {
    std::cout << solve(10000) << '\n';
}
