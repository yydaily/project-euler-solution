#include <iostream>
#include <vector>
#include <cmath>

long long root(long long n) {
    long long x = (long long)std::sqrt(n);
    while (x+1 <= n/(x+1)) ++x;
    while (x > 0 && x > n/x) --x;
    return x;
}

long long cube(long long n) {
    return n*n*n;
}

long long solve(long long n) {
    long long bound = root(n), total = 0;
    int limit = 0;
    while (cube(limit+1) <= n/4) ++limit;
    std::vector<int> mu(limit+1, 1);

    std::vector<bool> composite(limit+1);
    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        if (cube(p) <= bound) --total; // Exclude squares of prime cubes.
        for (int i = p; i <= limit; i += p) {
            composite[i] = true;
            mu[i] = -mu[i];
        }
        if (p <= limit/p)
            for (int i = p*p; i <= limit; i += p*p) mu[i] = 0;
    }
    for (int d = 2; d <= limit; ++d) {
        if (mu[d] == 0) continue;
        long long c = cube(d);
        total += root(n/c)-1;
        total -= mu[d]*(bound/c);
    }
    return total;
}

int main() {
    std::cout << solve(9000000000000000000LL) << '\n';
}
