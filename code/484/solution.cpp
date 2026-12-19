#include <iostream>
#include <vector>
#include <cmath>

long long subtotal(long long n, const std::vector<int>& primes, int start) {
    long long total = n; // empty product
    for (int i = start; i < (int)primes.size(); i++) {
        long long p = primes[i], power = p*p;
        if (power > n) break;
        long long previous = 1;
        for (int e = 2; ; e++) {
            long long rest = n/power;
            long long current = e%p == 0 ? power : power/p;
            if (current > previous)
                total += (current-previous)*subtotal(rest, primes, i+1);
            if (rest < p) break;
            power *= p;
            previous = current;
        }
    }
    return total;
}

long long solve(long long n) {
    int limit = (int)std::sqrt(n);
    std::vector<bool> composite(limit+1);
    std::vector<int> primes;

    for (int p = 2; p <= limit; p++) {
        if (composite[p]) continue;
        primes.push_back(p);
        if (p <= limit/p)
            for (int j = p*p; j <= limit; j += p) composite[j] = true;
    }
    return subtotal(n, primes, 0)-1;
}

int main() {
    std::cout << solve(5000000000000000LL) << '\n';
}
