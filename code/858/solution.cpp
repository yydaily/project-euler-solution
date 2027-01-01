#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 1000000007;

Int solve(int n) {
    std::vector<Int> need(n+1), masks{0}, weights{1};
    std::vector<int> smooth(n+1,1), large;
    std::vector<bool> composite(n+1);
    std::vector<int> positions(n+1), strides{1};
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
            for (int j = power; j <= n; j += power) {
                need[j] |= bit;
                positions[j] += size;
            }
            for (int i = start; i < start+size; ++i) {
                masks.push_back(masks[i] | bit);
                weights.push_back(weights[i]*p%mod);
                weights[i] = weights[i]*(mod+1-p)%mod;
            }
            start += size;
            bit *= 2;
        }
        strides.push_back(masks.size());
    }

    std::vector<Int> two(n+1,1);
    for (int i = 1; i <= n; ++i) two[i] = two[i-1]*2%mod;

    // Prefix sums over exponent vectors give the smooth counts.
    int size = masks.size();
    std::vector<int> counts(size);
    for (int i = 1; i <= n; ++i) counts[positions[i]] += smooth[i];
    for (int j = 1; j < (int)strides.size(); ++j) {
        int step = strides[j-1], block = strides[j];
        for (int base = 0; base < size; base += block)
            for (int i = base+step; i < base+block; ++i)
                counts[i] += counts[i-step];
    }

    int limit = large.empty() ? 0 : n/large[0];
    std::vector<std::vector<Int>> factors(limit+1, std::vector<Int>(limit+1, 1));
    for (int p : large) {
        int q = n/p;
        for (int k = 1; k <= q; ++k) {
            Int factor = (1+p*(two[k]-1))%mod;
            factors[q][k] = factors[q][k]*factor%mod;
        }
    }
    Int total = 0;
    for (int t = 0; t < size; ++t) {
        Int value = weights[t]*two[counts[t]]%mod;
        int seen = 0;
        for (int q = 1; q <= limit; ++q) {
            if ((need[q] & ~masks[t]) == 0) ++seen;
            value = value*factors[q][seen]%mod;
        }
        total = (total+value)%mod;
    }
    return total;
}

int main() {
    std::cout << solve(800) << '\n';
}
