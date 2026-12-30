#include <iostream>
#include <vector>
#include <cmath>

long long cubeRoot(long long n) {
    long long x = (long long)std::cbrt(n);
    while ((x+1)*(x+1)*(x+1) <= n) ++x;
    while (x*x*x > n) --x;
    return x;
}

long long cubeSum(long long n) {
    // Count a^3*t <= n by fixing each coordinate up to the fourth root.
    long long total = 0, i = 1;
    for (; i*i*i*i <= n; ++i)
        total += n/(i*i*i) + cubeRoot(n/i);
    return total - (i-1)*(i-1);
}

long long visit(const std::vector<int>& primes, int start, long long bound) {
    long long total = cubeSum(bound);
    for (int i = start; i < int(primes.size()); ++i) {
        long long p = primes[i], fourth = p*p*p*p;
        if (fourth > bound) break;
        long long q = bound/fourth;
        total += visit(primes, i+1, q);
        if (q >= p) total += visit(primes, i+1, q/p);
    }
    return total;
}

long long solve(long long n) {
    int limit = 1;
    while ((long long)(limit+1)*(limit+1)*(limit+1)*(limit+1) <= n) ++limit;
    std::vector<bool> composite(limit+1);
    std::vector<int> primes;

    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        primes.push_back(p);
        if (p <= limit/p)
            for (int j = p*p; j <= limit; j += p) composite[j] = true;
    }
    return visit(primes, 0, n);
}

int main() {
    std::cout << solve(1000000000000000000LL) << '\n';
}
