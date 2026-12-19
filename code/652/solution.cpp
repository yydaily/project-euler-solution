#include <iostream>
#include <vector>
#include <iomanip>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


long long root(long long n, int k) {
    long long lo = 1, hi = n+1;
    while (hi-lo > 1) {
        long long mid = (lo+hi)/2, v = 1;
        int j = 0;
        for (; j < k && v <= n/mid; ++j) v *= mid;
        if (j == k) lo = mid;
        else hi = mid;
    }
    return lo;
}

long long solve(long long n) {
    const int mod = 1000000000;
    int m = 0;
    for (long long x = n; x >= 2; x /= 2) ++m;
    std::vector<long long> count(m+1);
    for (int i = m; i >= 1; --i) {
        count[i] = root(n, i)-1;
        for (int j = 2*i; j <= m; j += i) count[i] -= count[j];
    }
    long long total = 0;
    for (int i = 1; i <= m; ++i) {
        for (int j = 1; j <= m; ++j) {
            if (gcd(i, j) != 1) continue;
            long long pairs = (count[i]%mod)*(count[j]%mod);
            total += (pairs-count[i > j ? i : j]+1)%mod;
        }
    }
    return (total%mod+mod)%mod;
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve(1000000000000000000LL) << '\n';
}
