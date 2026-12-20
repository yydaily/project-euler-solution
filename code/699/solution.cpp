#include <iostream>
#include <vector>
#include <unordered_set>

std::unordered_set<long long> seen;
long long visit(long long n, long long sigma, long long power3, long long limit);
long long extend(long long p, long long n, long long sigma, long long power3, long long limit) {
    if (n%p == 0) return 0;
    long long bound = limit/n, total = 0, power = p, factor = p+1;
    while (power <= bound) {
        total += visit(n*power, sigma*factor, power3, limit);
        if (power > bound/p) break;
        power *= p;
        factor += power;
    }
    return total;
}

long long visit(long long n, long long sigma, long long power3, long long limit) {
    if (!seen.insert(n).second || sigma%power3 == 0) return 0;
    long long total = sigma%(n/power3) == 0 ? n : 0;
    long long bound = limit/n;
    if (bound < 5) return total;

    // Only new primes dividing the current divisor sum need to be tried.
    long long x = sigma;
    while (x%2 == 0) x /= 2;
    while (x%3 == 0) x /= 3;
    for (long long p = 5; p <= bound && p*p <= x; p += 2) {
        if (x%p != 0) continue;
        total += extend(p, n, sigma, power3, limit);
        while (x%p == 0) x /= p;
    }
    if (x >= 5 && x <= bound) total += extend(x, n, sigma, power3, limit);
    return total;
}

long long solve(long long limit) {
    seen.clear();
    long long ans = 0;
    for (long long three = 3; three <= limit; three *= 3) {
        for (long long two = 1; two*three <= limit; two *= 2) {
            long long sigma = (2*two-1)*((3*three-1)/2);
            ans += visit(two*three, sigma, three, limit);
        }
    }
    return ans;
}

int main() {
    std::cout << solve(100000000000000LL) << '\n';
}
