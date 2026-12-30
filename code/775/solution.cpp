#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>
#include <cmath>

long long layer(long long t) {
    long long k = (long long)std::sqrt((double)t);
    long long r = t-k*k;
    return k*(8*k*k+3*k+1)/3 + 2*((2*k+1)*r + (r > k ? r-k : 0));
}

long long solve(long long n) {
    const long long mod = 1000000007;
    long long side = 0, high = n+1;
    while (high-side > 1) {
        long long mid = (side+high)/2;
        if (mid <= n/mid/mid) side = mid;
        else high = mid;
    }
    // Sum of minimum areas for all volumes through side^3.
    long long sum = (108*side+15)%mod;
    sum = (sum*side+40)%mod;
    sum = (sum*side+15)%mod;
    sum = (sum*side+2)%mod;
    sum = sum*side%mod*233333335%mod;
    long long total = 3*(n%mod)%mod*((n+1)%mod)%mod - sum;
    long long volume = side*side*side, area = 6*side*side;
    for (int phase = 0; phase < 3 && volume < n; ++phase) {
        long long face = (side + phase/2)*(side + (phase+1)/2);
        long long t = std::min(n-volume, face);
        total = (total - (area%mod)*(t%mod) - layer(t)) % mod;
        volume += t;
        area += 4*side + 2*phase;
    }
    return (total + mod) % mod;
}

int main() {
    std::cout << solve(10000000000000000LL) << '\n';
}
