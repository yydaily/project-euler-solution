#include <iostream>
#include <vector>

long long visit(const std::vector<int>& primes, int start, long long bound) {
    long long total = bound;
    for (int i = start; i < int(primes.size()); ++i) {
        long long p = primes[i], cube = p*p*p;
        if (cube > bound) break;
        for (long long q = bound/cube; q > 0; q /= p)
            total += visit(primes, i+1, q);
    }
    return total;
}

long long solve(long long n) {
    int limit = 1;
    while ((long long)(limit+1)*(limit+1)*(limit+1) <= n) ++limit;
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
