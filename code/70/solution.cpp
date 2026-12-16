#include <iostream>
#include <vector>

bool sameDigits(int a, int b) {
    int counts[10]{};
    for (; a; a /= 10)
        ++counts[a % 10];
    for (; b; b /= 10)
        --counts[b % 10];
    for (int count : counts)
        if (count != 0)
            return false;
    return true;
}

int main() {
    constexpr int limit = 9999999;
    constexpr int cutoff = 215; // 215^3 <= limit < 216^3.
    constexpr int maxPrime = limit / (cutoff + 1);
    std::vector<bool> composite(maxPrime + 1);
    std::vector<int> primes;
    for (int p = 2; p <= maxPrime; ++p) {
        if (composite[p])
            continue;
        if (p > cutoff)
            primes.push_back(p);
        for (int j = p * p; j <= maxPrime; j += p)
            composite[j] = true;
    }

    // A factor <= 215 forces n/phi(n) >= 215/214. Require a strict improvement.
    long long best = cutoff, bestPhi = cutoff - 1;
    for (auto it = primes.rbegin(); it != primes.rend(); ++it) {
        int p = *it;
        if (p * p > limit)
            continue;
        if (p * bestPhi >= (p - 1) * best)
            break;
        for (int q : primes) {
            if (q <= p)
                continue;
            int n = p * q;
            if (n > limit)
                break;
            int phi = (p - 1) * (q - 1);
            if (n * bestPhi >= best * phi || (n - phi) % 9 != 0)
                continue;
            if (sameDigits(n, phi)) {
                best = n;
                bestPhi = phi;
            }
        }
    }
    if (best == cutoff)
        return 1;
    std::cout << best << '\n';
}
