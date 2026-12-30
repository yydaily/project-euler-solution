#include <iostream>
#include <vector>
#include <cmath>

long long subtotal(long long n, const std::vector<int>& primes, int start) {
    long long total = n; // empty product
    for (int i = start; i < (int)primes.size(); i++) {
        long long p = primes[i], power = p*p;
        if (power > n) break;
        // If even p cubed is too large, only p squared can contribute.
        long long rest = n/power;
        if (rest < p) {
            total += (p == 2 ? 3 : p-1)*rest;
            continue;
        }
        long long previous = 1;
        for (int e = 2; ; e++) {
            long long current = e%p == 0 ? power : power/p;
            if (current > previous)
                total += (current-previous)*(rest < p*p ? rest : subtotal(rest, primes, i+1));
            if (rest < p) break;
            power *= p;
            rest = n/power;
            previous = current;
        }
    }
    return total;
}

long long solve(long long n) {
    int limit = (int)std::sqrt(n);
    std::vector<bool> composite((limit+1)/2);
    std::vector<int> primes;

    if (limit >= 2) primes.push_back(2);
    for (int p = 3; p <= limit; p += 2) {
        if (composite[p/2]) continue;
        primes.push_back(p);
        if (p <= limit/p)
            for (int j = p*p; j <= limit; j += 2*p) composite[j/2] = true;
    }
    return subtotal(n, primes, 0)-1;
}

int main() {
    std::cout << solve(5000000000000000LL) << '\n';
}
