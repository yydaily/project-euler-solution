#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>

std::vector<bool> sieve(int start, int length) {
    std::vector<bool> composite(length);
    for (int d = 2; d*d < start+length; d++) {
        int first = std::max(d*d, (start+d-1)/d*d);
        for (int i = first-start; i < length; i += d) composite[i] = true;
    }
    return composite;
}

const int MOD = 1000000007;

int power(long long base, int e) {
    long long result = 1;
    while (e > 0) {
        if ((e&1) != 0) result = result*base%MOD;
        base = base*base%MOD;
        e >>= 1;
    }
    return (int)result;
}

int ceilRoot(long long x) {
    int y = (int)std::sqrt(x);
    return (long long)y*y < x ? y+1 : y;
}

long long solve(int start, int end) {
    std::vector<int> fact(end), inv(end);
    fact[0] = 1;
    for (int i = 1; i < end; i++)
        fact[i] = (int)((long long)fact[i-1]*i%MOD);
    inv[end-1] = power(fact[end-1], MOD-2);
    for (int i = end-1; i > 0; i--)
        inv[i-1] = (int)((long long)inv[i]*i%MOD);

    auto composite = sieve(start+1, end-start-1);
    long long total = 0;
    for (int p = start+1; p < end; p++) {
        if (composite[p-start-1]) continue;
        ++total;
        for (int j = 1; j*j <= p; ++j) {
            int i = p-ceilRoot((long long)p*j*j);
            total += (long long)fact[i+j]*inv[i]%MOD*inv[j]%MOD;
        }
    }
    return total%MOD;
}

int main() {
    std::cout << solve(10000000, 10010000) << '\n';
}
