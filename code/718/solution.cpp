#include <iostream>
#include <vector>
#include <algorithm>

long long inverse(long long x, long long m) {
    long long a = m, b = x, u = 0, v = 1;
    while (b != 0) {
        long long q = a / b, r = a % b, w = u - q * v;
        a = b;
        b = r;
        u = v;
        v = w;
    }
    return (u % m + m) % m;
}

long long solve(int p) {
    const long long mod = 1000000007;
    long long a = 1, b = 1, c = 1;
    for (int j = 0; j < p; ++j) {
        a *= 17;
        b *= 19;
        c *= 23;
    }
    long long step = b*inverse(c, a)%a, jump = c*inverse(b, a)%a;
    std::vector<long long> starts{0};
    for (long long k = 1; ; ++k) {
        long long i = k*jump%a;
        if (i*b < k*c) break;
        starts.push_back(i);
    }
    std::sort(starts.begin(), starts.end());
    starts.push_back(a);

    // Sum 12*a*G over arithmetic runs of first reachable values.
    long long total = a*(a-1)%mod*(a+1)%mod;
    for (int j = 0; j+1 < int(starts.size()); ++j) {
        long long left = starts[j], m = starts[j+1]-left;
        long long first = a+b+c+left*step%a*c;
        long long u = m*(m-1)%mod*b%mod;
        total = (total + 6*m%mod*(first%mod)%mod*((first-a)%mod)
                 + 3*u%mod*((2*first-a)%mod) + u*(2*m-1)%mod*b)%mod;
    }
    return total*inverse(12*a, mod)%mod;
}

int main() {
    std::cout << solve(6) << '\n';
}
