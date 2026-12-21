#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 1000000007;

Int solve(int n) {
    std::vector<Int> need(n+1), masks{0}, weights{1};
    std::vector<int> smooth(n+1,1), large;
    std::vector<bool> composite(n+1);
    Int bit = 1;
    for (int p = 2; p <= n; ++p) {
        if (composite[p]) continue;
        for (int j = p*p; j <= n; j += p) composite[j] = true;
        if (p*p > n) {
            large.push_back(p);
            for (int j = p; j <= n; j += p) smooth[j] = 0;
            continue;
        }
        int size = masks.size(), start = 0;
        for (int power = p; power <= n; power *= p) {
            for (int j = power; j <= n; j += power) need[j] |= bit;
            for (int i = start; i < start+size; ++i) {
                masks.push_back(masks[i] | bit);
                weights.push_back(weights[i]*p%mod);
                weights[i] = weights[i]*(mod+1-p)%mod;
            }
            start += size;
            bit *= 2;
        }
    }

    std::vector<Int> two(n+1,1);
    std::vector<int> prefix(n+1);
    for (int i = 1; i <= n; ++i) two[i] = two[i-1]*2%mod;
    Int total = 0;
    for (int t = 0; t < (int)masks.size(); ++t) {
        for (int i = 1; i <= n; ++i)
            prefix[i] = prefix[i-1] + ((need[i] & ~masks[t]) == 0 ? smooth[i] : 0);
        Int value = weights[t]*two[prefix[n]]%mod;
        for (int p : large) {
            Int factor = (1+p*(two[prefix[n/p]]-1))%mod;
            value = value*factor%mod;
        }
        total = (total+value)%mod;
    }
    return total;
}

int main() {
    std::cout << solve(800) << '\n';
}
