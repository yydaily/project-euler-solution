#include <iostream>
#include <vector>
#include <algorithm>
const long long mod = 1000000007;

long long power(long long x, int e) {
    long long result = 1;
    while (e > 0) {
        if (e % 2 == 1) result = result*x % mod;
        x = x*x % mod;
        e /= 2;
    }
    return result;
}

long long solve(int n) {
    std::vector<bool> composite(n+1);
    std::vector<int> exps, counts;
    for (int p = 2; p <= n; ++p) {
        if (composite[p]) continue;
        if (p <= n/p)
            for (int j = p*p; j <= n; j += p) composite[j] = true;
        int e = 0;
        for (int x = n/p; x > 0; x /= p) e += x;
        if (exps.empty() || exps.back() != e) {
            exps.push_back(e);
            counts.push_back(0);
        }
        ++counts.back();
    }

    long long total = 0;
    for (int start = 1; start <= exps[0]; ) {
        int end = exps[0];
        long long ways = 1;
        for (int i = 0; i < int(exps.size()) && exps[i] >= start; ++i) {
            int q = exps[i] / start;
            end = std::min(end, exps[i] / q);
            ways = ways * power(q+1, counts[i]) % mod;
        }
        total = (total + (end-start+1)*(ways-1)) % mod;
        start = end + 1;
    }
    return (total + mod) % mod;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
