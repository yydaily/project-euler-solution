#include <algorithm>
#include <iostream>
#include <string>
#include <vector>

constexpr long long limit = 1000000000000LL;

std::vector<int> sieve(int maximum) {
    std::vector<bool> composite(maximum + 1);
    std::vector<int> primes;
    for (int p = 2; p <= maximum; ++p) {
        if (composite[p]) continue;
        primes.push_back(p);
        if (p <= maximum / p) {
            for (int k = p * p; k <= maximum; k += p) composite[k] = true;
        }
    }
    return primes;
}

bool isPrime(long long n, const std::vector<int>& primes) {
    for (long long p : primes) {
        if (p * p > n) break;
        if (n % p == 0) return false;
    }
    return n > 1;
}

bool primeProof(long long n, const std::vector<int>& primes) {
    for (long long place = 1; place <= n; place *= 10) {
        int digit = n / place % 10;
        for (int replacement = 0; replacement < 10; ++replacement) {
            if (replacement == digit) continue;
            if (isPrime(n + (replacement - digit) * place, primes)) return false;
        }
        // Other positions cannot remove the factor 2 or 5.
        if (n % 2 == 0 || n % 5 == 0) break;
    }
    return true;
}

int main() {
    // A digit change still leaves the number below 10^12.
    auto primes = sieve(1000000);
    std::vector<long long> candidates;
    for (long long q : primes) {
        long long cube = q * q * q;
        if (4 * cube >= limit) break;
        long long maxSquare = (limit - 1) / cube;
        for (long long p : primes) {
            if (p * p > maxSquare) break;
            if (p == q) continue;
            long long n = p * p * cube;
            if (std::to_string(n).find("200") != std::string::npos) candidates.push_back(n);
        }
    }
    std::sort(candidates.begin(), candidates.end());
    int count = 0;
    for (long long n : candidates) {
        if (primeProof(n, primes) && ++count == 200) {
            std::cout << n << '\n';
            return 0;
        }
    }
    return 1;  // The search bound must contain at least 200 matches.
}
