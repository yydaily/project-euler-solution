#include <iostream>
#include <vector>
#include <algorithm>
#include <string>
#include <map>

const int MOD = 1000000007;
const int weights[] = {2,2,3,3,3,4,4,4,4};
int sums[10], sizes[10];
std::map<std::string, int> patterns;

void visit(int i, int groups, int coefficient) {
    if (i == 9) {
        std::string key(1, 1);

        for (int j = 0; j < groups; ++j) key.push_back((char)sums[j]);
        std::sort(key.begin(), key.end());
        patterns[key] += coefficient;
        return;
    }
    for (int j = 0; j < groups; ++j) {
        sums[j] += weights[i];
        int old = sizes[j]++;
        visit(i+1, groups, -coefficient*old);
        --sizes[j];
        sums[j] -= weights[i];
    }
    sums[groups] = weights[i];
    sizes[groups] = 1;
    visit(i+1, groups+1, coefficient);
}

int gcd(int a, int b) {
    return b == 0 ? a : gcd(b, a%b);
}

long long power(long long x, int e) {
    long long v = 1;
    for (; e > 0; e /= 2) {
        if (e%2 == 1) v = v*x%MOD;
        x = x*x%MOD;
    }
    return v;
}

long long solve(int n) {
    patterns.clear();
    visit(0, 0, 1);
    std::map<int, int> freq;
    std::vector<bool> composite(n+1);
    for (int p = 2; p <= n; ++p) {
        if (composite[p]) continue;
        if (p <= n/p)
            for (int i = p*p; i <= n; i += p) composite[i] = true;
        int e = 0;
        for (int x = n/p; x > 0; x /= p) e += x;
        ++freq[e];
    }
    long long inverse[11];
    for (int i = 1; i <= 10; ++i) inverse[i] = power(i, MOD-2);
    long long total = 0;
    for (const auto& [weightsKey, coefficient] : patterns) {
        const auto& key = weightsKey;
        long long ways = coefficient;
        int period = 1;
        for (int w : key) period = period/gcd(period, w)*w;
        int length = period*key.size();
        std::vector<long long> dp(length);
        dp[0] = 1;
        for (int w : key)
            for (int i = w; i < length; ++i) dp[i] = (dp[i]+dp[i-w])%MOD;
        // Forward differences within each residue class.
        for (int start = period; start < length; start += period)
            for (int i = length-1; i >= start; --i)
                dp[i] = (dp[i]+MOD-dp[i-period])%MOD;
        for (const auto& [e, count] : freq) {

            int t = e/period;
            long long value = 0, choose = 1;
            for (int i = e%period, j = 0; i < length && j <= t; i += period, ++j) {
                value = (value+choose*dp[i])%MOD;
                choose = choose*(t-j)%MOD*inverse[j+1]%MOD;
            }
            ways = ways*power(value, count)%MOD;
        }
        total = (total+ways+MOD)%MOD;
    }
    return total*power(2*6*24, MOD-2)%MOD;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
