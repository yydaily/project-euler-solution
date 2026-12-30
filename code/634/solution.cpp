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

long long cubeRoot(long long n) {
    long long x = (long long)std::cbrt(n);
    while (x+1 <= n/(x+1)/(x+1)) ++x;
    while (x > 0 && x > n/x/x) --x;
    return x;
}

long long pairs(long long n) {
    // At least one coordinate is at most the fifth root of n.
    long long total = 0, i = 2;
    for (; cube(i) <= n/i/i; ++i)
        total += root(n/cube(i)) + cubeRoot(n/i/i) - 2;
    return total - (i-2)*(i-2);
}

long long solve(long long n) {
    long long total = 0;
    int limit = (int)cubeRoot(root(n));
    std::vector<int> mu(limit+1, 1);

    std::vector<bool> composite(limit+1);
    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        --total; // Exclude squares of prime cubes.
        for (int i = p; i <= limit; i += p) {
            composite[i] = true;
            mu[i] = -mu[i];
        }
        if (p <= limit/p)
            for (int i = p*p; i <= limit; i += p*p) mu[i] = 0;
    }
    for (int k = 1; k <= limit; ++k) {
        if (mu[k] == 0) continue;
        // Combine the t=1 contribution with the cube-multiple count.
        long long c = cube(k);
        total += mu[k]*(pairs(n/c/c) - (k > 1 ? 1 : 0));
    }
    return total;
}

int main() {
    std::cout << solve(9000000000000000000LL) << '\n';
}
